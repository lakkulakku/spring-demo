"""수식 평가에 사용하는 숫자, 연산자와 공학 함수."""

import math
import operator
import re

MAX_BITS = 12000
MAX_INPUT = 1000
NUMBER = re.compile(r"(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?")
NAME = re.compile(r"[a-zA-Z_][a-zA-Z_0-9]*")
PRECEDENCE = {"+": 1, "-": 1, "*": 2, "/": 2, "%": 2, "^": 4, "**": 4}
OPERATORS = {
    "+": operator.add, "-": operator.sub, "*": operator.mul,
    "/": operator.truediv, "%": operator.mod,
}
CONSTANTS = {"pi": math.pi, "e": math.e, "tau": math.tau}
TRIG = {"sin": math.sin, "cos": math.cos, "tan": math.tan}
INVERSE_TRIG = {"asin": math.asin, "acos": math.acos, "atan": math.atan}
UNARY = {"sqrt": math.sqrt, "exp": math.exp, "ln": math.log}
COUNTS = {"fact": math.factorial, "comb": math.comb, "perm": math.perm}
ARITIES = {
    **dict.fromkeys((*TRIG, *INVERSE_TRIG, *UNARY, "abs", "fact"), (1,)),
    "log": (1, 2), "comb": (2,), "perm": (2,),
}
RANGE_ERROR = "계산 가능한 숫자 범위를 벗어났습니다."
DOMAIN_ERROR = "함수의 정의역을 벗어났습니다."
ZERO_ERROR = "0으로 나눌 수 없습니다."
SYNTAX_ERROR = "수식의 문법이나 괄호를 확인해 주세요."


class CalculationError(ValueError):
    """계산기에서 사용자에게 표시하는 오류."""


def display(value):
    return str(value) if isinstance(value, int) else format(value, ".15g")


def checked(value):
    if isinstance(value, int):
        if value.bit_length() > MAX_BITS:
            raise CalculationError(RANGE_ERROR)
    elif math.isinf(value):
        raise CalculationError(RANGE_ERROR)
    elif math.isnan(value):
        raise CalculationError(DOMAIN_ERROR)
    return value


def bounded_float(value):
    try:
        return checked(float(value))
    except OverflowError:
        raise CalculationError(RANGE_ERROR) from None


def power(base, exponent):
    if isinstance(base, int) and isinstance(exponent, int) and exponent >= 0:
        if (base.bit_length() - 1) * exponent >= MAX_BITS:
            raise CalculationError(RANGE_ERROR)
        return base ** exponent
    if base == 0 and exponent < 0:
        raise CalculationError(ZERO_ERROR)
    return math.pow(bounded_float(base), bounded_float(exponent))


def operate(symbol, left, right):
    if symbol in {"^", "**"}:
        return power(left, right)
    if isinstance(left, float) or isinstance(right, float):
        left, right = bounded_float(left), bounded_float(right)
    return OPERATORS[symbol](left, right)


def count(name, args):
    if any(not 0 <= value <= 1000 or int(value) != value for value in args):
        raise CalculationError("0부터 1000까지의 정수를 입력해 주세요.")
    if len(args) == 2 and args[1] > args[0]:
        raise CalculationError("조합과 순열에서 r은 n 이하여야 합니다.")
    return COUNTS[name](*(int(value) for value in args))


def call(name, args, degrees):
    if name == "abs":
        return abs(args[0])
    if name in COUNTS:
        return count(name, args)
    value = bounded_float(args[0])
    if name in TRIG:
        period = 360 if degrees else math.tau
        angle = math.remainder(value, period)
        if name == "tan" and abs(angle) == period / 4:
            raise CalculationError("이 각도에서 탄젠트는 정의되지 않습니다.")
        return TRIG[name](math.radians(angle) if degrees else angle)
    if name in INVERSE_TRIG:
        angle = INVERSE_TRIG[name](value)
        return math.degrees(angle) if degrees else angle
    if name == "log":
        base = bounded_float(args[1]) if len(args) == 2 else 10
        if value <= 0 or base <= 0 or base == 1:
            raise CalculationError("로그의 값과 밑은 양수여야 하며, 밑은 1일 수 없습니다.")
        return math.log10(value) if base == 10 else math.log(value, base)
    return UNARY[name](value)


class Parser:
    def __init__(self, source, degrees, answer, x):
        self.rest = source
        self.degrees = degrees
        self.answer = answer
        self.x = x
        self.advance()

    def advance(self):
        self.rest = self.rest.lstrip()
        if match := NUMBER.match(self.rest):
            self.token, self.kind = match[0], "number"
        elif match := NAME.match(self.rest):
            self.token, self.kind = match[0], "name"
        else:
            self.token = "**" if self.rest.startswith("**") else self.rest[:1]
            self.kind = self.token
        self.rest = self.rest[len(self.token):]

    def expression(self, minimum=1):
        left = self.operand()
        while (level := PRECEDENCE.get(self.token, 0)) >= minimum:
            symbol = self.token
            self.advance()
            right = self.expression(level if level == 4 else level + 1)
            left = checked(operate(symbol, left, right))
        return left

    def operand(self):
        token, kind = self.token, self.kind
        self.advance()
        if token in {"+", "-"}:
            value = self.expression(3)
            return value if token == "+" else -value
        if token == "(":
            value = self.expression()
            self.close_group()
            return value
        if kind == "number":
            return checked(float(token) if any(mark in token for mark in ".eE") else int(token))
        if kind == "name":
            if self.token == "(":
                return self.function(token)
            if token in CONSTANTS:
                return CONSTANTS[token]
            if token == "x":
                if self.x is None:
                    raise CalculationError("x는 그래프 모드에서 사용할 수 있습니다.")
                return self.x
            if token == "ans":
                if self.answer is None:
                    raise CalculationError("아직 이전 계산 결과가 없습니다.")
                return checked(self.answer)
            raise CalculationError(f'알 수 없는 이름 "{token}"입니다.')
        raise CalculationError(SYNTAX_ERROR)

    def close_group(self):
        if self.token != ")":
            raise CalculationError(SYNTAX_ERROR)
        self.advance()

    def function(self, name):
        if name not in ARITIES:
            raise CalculationError(f'지원하지 않는 함수 "{name}"입니다.')
        self.advance()
        args = []
        if self.token != ")":
            args.append(self.expression())
            while self.token == ",":
                self.advance()
                args.append(self.expression())
        self.close_group()
        if len(args) not in ARITIES[name]:
            raise CalculationError(f"{name} 함수의 인수 개수를 확인해 주세요.")
        return checked(call(name, args, self.degrees))


def evaluate(expression, degrees=True, answer=None, x=None):
    if len(expression.encode("utf-8", errors="surrogatepass")) > MAX_INPUT:
        raise CalculationError("수식은 1000바이트 이내로 입력해 주세요.")
    try:
        parser = Parser(expression, degrees, answer, x)
        result = parser.expression()
        if parser.token:
            raise CalculationError(SYNTAX_ERROR)
        return result
    except CalculationError:
        raise
    except ZeroDivisionError:
        raise CalculationError(ZERO_ERROR) from None
    except OverflowError:
        raise CalculationError(RANGE_ERROR) from None
    except RecursionError:
        raise CalculationError(SYNTAX_ERROR) from None
    except ValueError:
        raise CalculationError(DOMAIN_ERROR) from None
