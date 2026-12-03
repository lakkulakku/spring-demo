"""터미널에서 사용하는 공학 계산기."""

from decimal import Decimal, DecimalException

from scientific import evaluate


HELP = """수식 예시    2*(3+4), 2^10, 4.7e-3, sin(30), log(8, 2), comb(10, 3)
연산자       +  -  *  /  %  ^ (또는 **)
함수         sin cos tan asin acos atan sqrt abs exp ln log fact comb perm
상수         pi, e, tau
명령         deg (도), rad (라디안), ans (이전 결과), help (도움말), q (종료)
기본 계산    +, -, *, / 중 하나만 입력하면 숫자 두 개를 차례로 받습니다."""


def read_number(prompt):
    value = Decimal(input(prompt).strip())
    if not value.is_finite():
        raise ValueError
    return value


def calculate(left, operator, right):
    if operator == "+":
        return left + right
    if operator == "-":
        return left - right
    if operator == "*":
        return left * right
    if operator == "/":
        return left / right
    raise ValueError


def read_basic_calculation(operator):
    try:
        left = read_number("첫 번째 숫자: ")
        right = read_number("두 번째 숫자: ")
    except (ValueError, DecimalException):
        raise ValueError("유효한 숫자를 입력해 주세요.") from None
    if operator == "/" and right.is_zero():
        raise ZeroDivisionError
    return calculate(left, operator, right)


def main():
    mode = "deg"
    answer = None
    print("공학 계산기 | help: 사용법, q: 종료")
    while True:
        try:
            expression = input(f"[{mode.upper()}] 수식: ").strip()
            command = expression.lower()
            if command == "q":
                break
            if not expression:
                continue
            if command == "help":
                print(HELP)
                continue
            if command in {"deg", "rad"}:
                mode = command
                unit = "도" if mode == "deg" else "라디안"
                print(f"각도 단위 = {unit}")
                continue

            if expression in {"+", "-", "*", "/"}:
                result = read_basic_calculation(expression)
            else:
                previous = float(answer) if isinstance(answer, Decimal) else answer
                result = evaluate(expression, degrees=mode == "deg", answer=previous)
            shown = format(result, ".15g") if isinstance(result, float) else str(result)
            answer = result
            print(f"결과: {shown}")
        except (EOFError, KeyboardInterrupt):
            print()
            break
        except ZeroDivisionError:
            print("0으로 나눌 수 없습니다.")
        except (SyntaxError, RecursionError):
            print("수식의 문법이나 괄호를 확인해 주세요.")
        except (OverflowError, DecimalException):
            print("계산 가능한 숫자 범위를 벗어났습니다.")
        except ValueError as error:
            message = str(error)
            print("함수의 정의역을 벗어났습니다." if message == "math domain error" else message)


if __name__ == "__main__":
    main()
