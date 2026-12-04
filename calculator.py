"""터미널과 브라우저에서 실행하는 공학 계산기."""

import sys
from decimal import Decimal, DecimalException, localcontext

from scientific import (
    CalculationError, MAX_INPUT, NUMBER, OPERATORS, RANGE_ERROR, ZERO_ERROR,
    display, evaluate,
)

HELP = """수식 예시    2*(3+4), 2^10, 4.7e-3, sin(30), log(8, 2), comb(10, 3)
연산자       +  -  *  /  %  ^ (또는 **)
함수         sin cos tan asin acos atan sqrt abs exp ln log fact comb perm
상수         pi, e, tau
명령         deg (도), rad (라디안), ans (이전 결과), help (도움말), q (종료)
기본 계산    +, -, *, / 중 하나만 입력하면 숫자 두 개를 차례로 받습니다."""
BASIC = {"+", "-", "*", "/"}
NUMBER_ERROR = "유효한 숫자를 입력해 주세요."


def read_input(reader, writer, prompt):
    print(prompt, end="", file=writer, flush=True)
    line = reader.readline()
    if not line:
        raise EOFError
    return line.strip()


def decimal_number(text):
    if len(text) > MAX_INPUT or not NUMBER.fullmatch(text.removeprefix("+").removeprefix("-")):
        raise CalculationError(NUMBER_ERROR)
    _, separator, exponent = text.lower().partition("e")
    if separator and abs(int(exponent)) > 1000:
        raise CalculationError(RANGE_ERROR)
    try:
        return Decimal(text)
    except DecimalException:
        raise CalculationError(NUMBER_ERROR) from None


def basic_calculation(reader, writer, symbol):
    left = decimal_number(read_input(reader, writer, "첫 번째 숫자: "))
    right = decimal_number(read_input(reader, writer, "두 번째 숫자: "))
    if symbol == "/" and not right:
        raise CalculationError(ZERO_ERROR)
    with localcontext() as context:
        context.prec = 28
        return OPERATORS[symbol](left, right)


def display_decimal(value):
    if not value:
        return "0"
    if -4 <= value.adjusted() < 28:
        rendered = format(value, "f")
        return rendered.rstrip("0").rstrip(".") if "." in rendered else rendered
    coefficient, exponent = format(value, "e").split("e")
    if "." in coefficient:
        coefficient = coefficient.rstrip("0").rstrip(".")
    return f"{coefficient}e{int(exponent):+03d}"


def run(reader, writer):
    mode = "deg"
    answer = None
    print("공학 계산기 | help: 사용법, q: 종료", file=writer)
    while True:
        try:
            expression = read_input(reader, writer, f"[{mode.upper()}] 수식: ")
            command = expression.lower()
            if command == "q":
                return
            if not command:
                continue
            if command == "help":
                print(HELP, file=writer)
            elif command in {"rad", "deg"}:
                mode = command
                print("각도 단위 =", "도" if mode == "deg" else "라디안", file=writer)
            elif expression in BASIC:
                result = basic_calculation(reader, writer, expression)
                answer = float(result) if result else 0.0
                print("결과:", display_decimal(result), file=writer)
            else:
                answer = evaluate(expression, mode == "deg", answer)
                print("결과:", display(answer), file=writer)
        except (EOFError, KeyboardInterrupt):
            print(file=writer)
            return
        except CalculationError as error:
            print(error, file=writer)


def main(args=None, stdin=None, stdout=None, stderr=None):
    args = sys.argv[1:] if args is None else args
    stdin = sys.stdin if stdin is None else stdin
    stdout = sys.stdout if stdout is None else stdout
    stderr = sys.stderr if stderr is None else stderr
    if args and args[0] == "-gui":
        from gui import serve

        try:
            serve(args[1] if len(args) > 1 else "127.0.0.1:3000", stdout)
        except (OSError, ValueError) as error:
            print("GUI를 시작할 수 없습니다:", error, file=stderr)
            return 1
    else:
        try:
            run(stdin, stdout)
        except OSError as error:
            print("입력을 읽을 수 없습니다:", error, file=stderr)
            return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
