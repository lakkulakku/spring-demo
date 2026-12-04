import math
import random
import unittest

from scientific import (
    CalculationError, DOMAIN_ERROR, MAX_BITS, RANGE_ERROR, SYNTAX_ERROR,
    ZERO_ERROR, bounded_float, display, evaluate,
)


CALCULATIONS = (
    ('operator precedence', '2 + 3*4', True, '14'),
    ('grouped expression', '2 * (3 + 4)^2', True, '98'),
    ('right associative power', '2^3^2', True, '512'),
    ('alternate power operator', '2**3**2', True, '512'),
    ('power before unary minus', '-2^2', True, '-4'),
    ('negative exponent', '2^-3', True, '0.125'),
    ('negative divisor remainder', '7 % -4', True, '-1'),
    ('decimal remainder', '-7.5 % 4', True, '0.5'),
    ('integer subtraction', '9 - 4', True, '5'),
    ('decimal subtraction', '2.5 - 1', True, '1.5'),
    ('unary plus', '+2.5', True, '2.5'),
    ('remainder signed zero', '4.0 % -2', True, '-0'),
    ('decimal absolute value', 'abs(-1.25)', True, '1.25'),
    ('left associative subtraction', '20 - 5 - 3', True, '12'),
    ('left associative division', '16 / 4 / 2', True, '2'),
    ('multiplication and remainder at equal precedence', '14 % 5 * 3', True, '12'),
    ('parenthesized negative base', '(-2)^2', True, '4'),
    ('negative consecutive signs', '5--3', True, '8'),
    ('positive decimal without leading zero', '.5 + .25', True, '0.75'),
    ('uppercase scientific notation', '2E+3 - 5e2', True, '1500'),
    ('whitespace around expression', '\t 2 +\n 3 ', True, '5'),
    ('zero exponent', '42^0', True, '1'),
    ('choose all', 'comb(1000, 1000)', True, '1'),
    ('choose none', 'comb(1000, 0)', True, '1'),
    ('degree wraparound', 'sin(390)', True, '0.5'),
    ('log base below one', 'log(0.125, 0.5)', True, '3'),
    ('nested calls', 'sqrt(abs(-16)) + log(perm(5, 2), 20)', True, '5'),
    ('division', '7 / 2', True, '3.5'),
    ('scientific notation', '4.7e-3 * 2200', True, '10.34'),
    ('integer beyond float precision', '2^53 + 1', True, '9007199254740993'),
    ('square root and base ten log', 'sqrt(144) + log(1000)', True, '15'),
    ('custom log base', 'log(8, 2)', True, '3'),
    ('natural log and exponential', 'ln(e) + exp(0)', True, '2'),
    ('absolute value', 'abs(-15)', True, '15'),
    ('degrees sine', 'sin(30)', True, '0.5'),
    ('degrees cosine', 'cos(60)', True, '0.5'),
    ('degrees tangent', 'tan(45)', True, '1'),
    ('radians sine', 'sin(pi/6)', False, '0.5'),
    ('degrees inverse sine', 'asin(0.5)', True, '30'),
    ('degrees inverse cosine', 'acos(0)', True, '90'),
    ('radians inverse tangent', 'atan(1) * 4 / pi', False, '1'),
    ('tau', 'tau / pi', True, '2'),
    ('large factorial', 'fact(30)', True, '265252859812191058636308480000000'),
    ('zero factorial', 'fact(0)', True, '1'),
    ('combinations', 'comb(10, 3)', True, '120'),
    ('permutations', 'perm(5, 2)', True, '20'),
    ('empty permutation', 'perm(0, 0)', True, '1'),
)

ERRORS = (
    ('empty expression', '', SYNTAX_ERROR),
    ('whitespace-only expression', '  \n\t', SYNTAX_ERROR),
    ('implicit multiplication', '2(pi)', SYNTAX_ERROR),
    ('truncated exponent', '1e+', SYNTAX_ERROR),
    ('unexpected comma', 'sqrt(1,)', SYNTAX_ERROR),
    ('excess arguments', 'log(2, 2, 2)', '인수 개수'),
    ('zero logarithm base', 'log(4, 0)', '밑은 양수'),
    ('negative factorial', 'fact(-1)', '0부터 1000까지'),
    ('invalid permutation', 'perm(1, 2)', 'r은 n 이하여야 합니다'),
    ('fractional power of a negative base', '(-4)^0.5', DOMAIN_ERROR),
    ('negative real zero division', '1.0 / -0.0', ZERO_ERROR),
    ('missing parenthesis', '2*(3+4', SYNTAX_ERROR),
    ('trailing token', '2 3', SYNTAX_ERROR),
    ('unsupported syntax', 'pi.real', SYNTAX_ERROR),
    ('unknown function', 'unknown(2)', '지원하지 않는 함수'),
    ('missing argument', 'sin()', '인수 개수'),
    ('division by zero', '1 / 0', ZERO_ERROR),
    ('remainder by zero', '4 % 0.0', ZERO_ERROR),
    ('zero to a negative power', '0^-1', ZERO_ERROR),
    ('square root domain', 'sqrt(-1)', DOMAIN_ERROR),
    ('inverse trig domain', 'asin(2)', DOMAIN_ERROR),
    ('undefined tangent', 'tan(90)', '탄젠트는 정의되지 않습니다'),
    ('invalid logarithm base', 'log(2, 1)', '밑은 1일 수 없습니다'),
    ('fractional factorial', 'fact(2.5)', '0부터 1000까지'),
    ('factorial limit', 'fact(1001)', '0부터 1000까지'),
    ('invalid combination', 'comb(2, 3)', 'r은 n 이하여야 합니다'),
    ('integer overflow guard', '2^(2^20)', RANGE_ERROR),
    ('float overflow', 'exp(1000)', RANGE_ERROR),
    ('graph variable outside graph', 'x + 1', '그래프 모드'),
    ('previous answer unavailable', 'ans', '아직 이전 계산 결과가 없습니다'),
    ('invalid operand', '[2]', SYNTAX_ERROR),
    ('unknown constant', 'unknown + 2', '알 수 없는 이름'),
    ('invalid function argument', 'sin(,)', SYNTAX_ERROR),
    ('unclosed call', 'sin(30', SYNTAX_ERROR),
    ('invalid group contents', '(*2)', SYNTAX_ERROR),
    ('literal overflow', '1e400', RANGE_ERROR),
    ('integer result overflow', '2^11999 + 2^11999', RANGE_ERROR),
    ('integer too large for mixed arithmetic', 'fact(200) + 0.5', RANGE_ERROR),
    ('natural log domain', 'ln(0)', DOMAIN_ERROR),
    ('integer too large for square root', 'sqrt(fact(200))', RANGE_ERROR),
    ('integer too large for angle', 'sin(fact(200))', RANGE_ERROR),
    ('integer too large for inverse angle', 'atan(fact(200))', RANGE_ERROR),
    ('integer too large for logarithm', 'log(2, fact(200))', RANGE_ERROR),
    ('input length limit', '1' * 1001, '1000바이트 이내'),
)


class ScientificTests(unittest.TestCase):
    def test_calculations(self):
        for name, expression, degrees, expected in CALCULATIONS:
            with self.subTest(name=name):
                self.assertEqual(display(evaluate(expression, degrees)), expected)

    def test_errors(self):
        for name, expression, message in ERRORS:
            with self.subTest(name=name), self.assertRaisesRegex(CalculationError, message):
                evaluate(expression)

    def test_generated_expressions(self):
        seeds = (
            "2^3^2", "--.5e2", "1/0", "sqrt(-1)", "sin(pi/6)", "perm(20, 5)",
            "ans+1", "x+1", "log(1,)", "(*2)", "1\x00", "ÿ", "(" * 1001,
            "(" * 499 + "1" + ")" * 499,
        )
        generator = random.Random(63500)
        alphabet = "1234567890edx .()+-*/%^"
        generated = ("".join(generator.choices(alphabet, k=i % 60)) for i in range(500))
        for expression in (*seeds, *generated):
            with self.subTest(expression=expression):
                try:
                    value = evaluate(expression, degrees=False)
                except CalculationError:
                    continue
                if isinstance(value, int):
                    self.assertLessEqual(value.bit_length(), MAX_BITS)
                else:
                    self.assertTrue(math.isfinite(value))

    def test_operate_rejects_unsupported_input(self):
        with self.assertRaisesRegex(CalculationError, SYNTAX_ERROR):
            evaluate("4 // 2")

    def test_nonfinite_result_rejected(self):
        with self.assertRaisesRegex(CalculationError, DOMAIN_ERROR):
            bounded_float(float("nan"))
