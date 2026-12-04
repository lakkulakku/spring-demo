import runpy
import sys
import unittest
from io import StringIO
from pathlib import Path
from unittest.mock import patch

from calculator import main, run


SESSIONS = (
    (
        'help and angle modes',
        'help\nrad\nsin(pi/6)\ndeg\nasin(0.5)\nq\n',
        (
            '수식 예시',
            '각도 단위 = 라디안\n',
            '[RAD] 수식: 결과: 0.5\n',
            '각도 단위 = 도\n',
            '[DEG] 수식: 결과: 30\n',
        ),
        2,
    ),
    (
        'decimal arithmetic prompts',
        '+\n0.1\n0.2\n/\n1\n3\nq\n',
        (
            '첫 번째 숫자:',
            '두 번째 숫자:',
            '결과: 0.3\n',
            '결과: 0.3333333333333333333333333333\n',
        ),
        2,
    ),
    (
        'previous successful answer survives errors',
        '+\n0.1\n0.2\n/\n3\n-0\nans * 2\nsqrt(-1)\nans + 1\nq\n',
        (
            '결과: 0.3\n',
            '0으로 나눌 수 없습니다.',
            '결과: 0.6\n',
            '함수의 정의역을 벗어났습니다.',
            '결과: 1.6\n',
        ),
        3,
    ),
    (
        'invalid decimal recovers',
        '+\nNaN\n2^5\nq\n',
        (
            '유효한 숫자를 입력해 주세요.',
            '결과: 32\n',
        ),
        1,
    ),
    (
        'blank input and integer answer retain precision',
        '\n2^53 + 1\nans - 2^53\nq\n',
        (
            '결과: 9007199254740993\n',
            '결과: 1\n',
        ),
        2,
    ),
    (
        'decimal subtraction and multiplication',
        '-\n2e-1\n0.05\n*\n-1.25\n8\nq\n',
        (
            '결과: 0.15\n',
            '결과: -10\n',
        ),
        2,
    ),
    (
        'invalid second operand and exponent overflow',
        '+\n1\n+-2\n+\n1e1001\n7\nq\n',
        (
            '두 번째 숫자:',
            '유효한 숫자를 입력해 주세요.',
            '계산 가능한 숫자 범위를 벗어났습니다.',
            '결과: 7\n',
        ),
        1,
    ),
    (
        'case-insensitive terminal commands',
        ' RAD \nCOS(0)\ncos(0)\n DEG \ncos(60)\n Q \n1 + 1\n',
        (
            '각도 단위 = 라디안',
            '지원하지 않는 함수',
            '결과: 1\n',
            '각도 단위 = 도',
            '결과: 0.5\n',
        ),
        2,
    ),
    (
        'compound syntax failure retains the earlier answer',
        '12\n(1+)\nans / 4\nq\n',
        (
            '결과: 12\n',
            '수식의 문법이나 괄호를 확인해 주세요.',
            '결과: 3\n',
        ),
        2,
    ),
    (
        'signed decimal exponent',
        '+\n +1e-3 \n -2e-3 \nq\n',
        (
            '결과: -0.001\n',
        ),
        1,
    ),
    (
        'quit stops reading',
        'q\n2^5\n',
        (
            '[DEG] 수식:',
        ),
        0,
    ),
    (
        'EOF during decimal calculation',
        '*\n2\n',
        (
            '첫 번째 숫자:',
            '두 번째 숫자:',
        ),
        0,
    ),
    (
        'EOF before first operand',
        '+\n',
        (
            '첫 번째 숫자:',
        ),
        0,
    ),
    (
        'EOF at prompt',
        '',
        (
            '[DEG] 수식:',
        ),
        0,
    ),

)


class TerminalTests(unittest.TestCase):
    def test_sessions(self):
        for name, inputs, fragments, count in SESSIONS:
            with self.subTest(name=name):
                output = StringIO()
                run(StringIO(inputs), output)
                result = output.getvalue()
                self.assertEqual(result.count("결과:"), count)
                for fragment in fragments:
                    _, found, result = result.partition(fragment)
                    self.assertEqual(found, fragment)

    def test_scientific_notation_display(self):
        output = StringIO()
        run(StringIO("+\n1e-20\n0\n+\n1e99\n0\nq\n"), output)
        self.assertIn("결과: 1e-20", output.getvalue())
        self.assertIn("결과: 1e+99", output.getvalue())

    def test_main_entry_point(self):
        path = str(Path(__file__).with_name("calculator.py"))
        output = StringIO()
        with patch.object(sys, "argv", [path]), patch.object(sys, "stdin", StringIO("2^5\nq\n")):
            with patch.object(sys, "stdout", output), self.assertRaises(SystemExit) as exit_result:
                runpy.run_path(path, run_name="__main__")
        self.assertEqual(exit_result.exception.code, 0)
        self.assertIn("결과: 32", output.getvalue())

    def test_main_reports_read_failure(self):
        class BrokenInput:
            def readline(self):
                raise OSError("read failed")

        errors = StringIO()
        self.assertEqual(main([], BrokenInput(), StringIO(), errors), 1)
        self.assertIn("입력을 읽을 수 없습니다: read failed", errors.getvalue())

    def test_main_reports_gui_start_failure(self):
        for args in (["-gui", "127.0.0.1:-1"], ["-gui", "invalid"]):
            with self.subTest(args=args):
                errors = StringIO()
                self.assertEqual(main(args, StringIO(), StringIO(), errors), 1)
                self.assertIn("GUI를 시작할 수 없습니다", errors.getvalue())

    def test_decimal_zero_remains_reusable(self):
        output = StringIO()
        run(StringIO("-\n0.1\n0.1\nans\nq\n"), output)
        self.assertEqual(output.getvalue().count("결과: 0\n"), 2)

    def test_gui_shuts_down_on_interrupt(self):
        output, errors = StringIO(), StringIO()
        with patch("gui.ThreadingHTTPServer.serve_forever", side_effect=KeyboardInterrupt):
            status = main(["-gui", "127.0.0.1:0"], StringIO(), output, errors)
        self.assertEqual(status, 0)
        self.assertRegex(output.getvalue(), r"공학 계산기 GUI: http://127\.0\.0\.1:[1-9]\d*")
        self.assertEqual(errors.getvalue(), "")
