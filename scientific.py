"""Evaluate a restricted set of real-valued calculator expressions."""

import ast
import math
import operator
from functools import partial

OPERATORS = {
    ast.Add: operator.add,
    ast.Sub: operator.sub,
    ast.Mult: operator.mul,
    ast.Div: operator.truediv,
    ast.Mod: operator.mod,
}
CONSTANTS = {"pi": math.pi, "e": math.e, "tau": math.tau}
MAX_BITS = 12000


def checked(value):
    if type(value) is int and value.bit_length() <= MAX_BITS:
        return value
    if type(value) is float and math.isfinite(value):
        return value
    if isinstance(value, complex):
        raise ValueError("실수 범위에서 계산할 수 없습니다.")
    raise OverflowError


def power(base, exponent):
    if type(base) is int and type(exponent) is int and abs(base) > 1:
        # Bound the result before allocating a potentially huge integer.
        if (base.bit_length() - 1) * exponent >= MAX_BITS:
            raise OverflowError
    return base ** exponent


def log(value, base=10):
    if value <= 0 or base <= 0 or base == 1:
        raise ValueError("로그의 값과 밑은 양수여야 하며, 밑은 1일 수 없습니다.")
    return math.log10(value) if base == 10 else math.log(value, base)


def count(function, *values):
    if any(not 0 <= value <= 1000 or int(value) != value for value in values):
        raise ValueError("0부터 1000까지의 정수를 입력해 주세요.")
    if len(values) == 2 and values[1] > values[0]:
        raise ValueError("조합과 순열에서 r은 n 이하여야 합니다.")
    return function(*(int(value) for value in values))


def trig(function, value, *, degrees):
    period = 360 if degrees else math.tau
    angle = math.remainder(value, period)
    if function is math.tan and abs(angle) == period / 4:
        raise ValueError("이 각도에서 탄젠트는 정의되지 않습니다.")
    return function(math.radians(angle) if degrees else angle)


def inverse_trig(function, value, *, degrees):
    angle = function(value)
    return math.degrees(angle) if degrees else angle


def evaluate(expression, *, degrees=True, answer=None):
    if len(expression) > 1000:
        raise ValueError("수식은 1000자 이내로 입력해 주세요.")
    functions = {
        "abs": (abs, (1,)),
        "sqrt": (math.sqrt, (1,)),
        "exp": (math.exp, (1,)),
        "ln": (math.log, (1,)),
        "log": (log, (1, 2)),
        "fact": (partial(count, math.factorial), (1,)),
        "comb": (partial(count, math.comb), (2,)),
        "perm": (partial(count, math.perm), (2,)),
        "sin": (partial(trig, math.sin, degrees=degrees), (1,)),
        "cos": (partial(trig, math.cos, degrees=degrees), (1,)),
        "tan": (partial(trig, math.tan, degrees=degrees), (1,)),
        "asin": (partial(inverse_trig, math.asin, degrees=degrees), (1,)),
        "acos": (partial(inverse_trig, math.acos, degrees=degrees), (1,)),
        "atan": (partial(inverse_trig, math.atan, degrees=degrees), (1,)),
    }

    def visit(node):
        if isinstance(node, ast.Constant) and type(node.value) in (int, float):
            return checked(node.value)
        if isinstance(node, ast.Name):
            if node.id in CONSTANTS:
                return CONSTANTS[node.id]
            if node.id == "ans":
                if answer is None:
                    raise ValueError("아직 이전 계산 결과가 없습니다.")
                return checked(answer)
        if isinstance(node, ast.UnaryOp) and isinstance(node.op, (ast.UAdd, ast.USub)):
            value = visit(node.operand)
            return -value if isinstance(node.op, ast.USub) else value
        if isinstance(node, ast.BinOp):
            operation = power if isinstance(node.op, ast.Pow) else OPERATORS.get(type(node.op))
            if operation is not None:
                return checked(operation(visit(node.left), visit(node.right)))
        if isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and not node.keywords:
            entry = functions.get(node.func.id)
            if entry is not None:
                function, arities = entry
                if len(node.args) not in arities:
                    raise ValueError(f"{node.func.id} 함수의 인수 개수를 확인해 주세요.")
                return checked(function(*(visit(arg) for arg in node.args)))
        raise ValueError("지원하지 않는 수식입니다. help로 사용법을 확인하세요.")

    tree = ast.parse(expression.replace("^", "**"), mode="eval")
    return visit(tree.body)
