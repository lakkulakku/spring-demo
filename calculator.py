"""터미널에서 사용하는 사칙연산 계산기."""

from decimal import Decimal, DecimalException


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


def main():
    print("사칙연산 계산기")
    while True:
        try:
            operator = input("연산자 (+, -, *, /) 또는 종료(q): ").strip()
            if operator.lower() == "q":
                break
            if operator not in {"+", "-", "*", "/"}:
                print("+, -, *, / 중 하나를 입력해 주세요.")
                continue

            try:
                left = read_number("첫 번째 숫자: ")
                right = read_number("두 번째 숫자: ")
            except (ValueError, DecimalException):
                print("유효한 숫자를 입력해 주세요.")
                continue

            if operator == "/" and right.is_zero():
                print("0으로 나눌 수 없습니다.")
                continue

            try:
                result = calculate(left, operator, right)
            except DecimalException:
                print("계산 가능한 숫자 범위를 벗어났습니다.")
                continue
            print(f"결과: {result}")
        except (EOFError, KeyboardInterrupt):
            print()
            break


if __name__ == "__main__":
    main()
