package main

import (
	"errors"
	"strings"
	"testing"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		radians    bool
		want       string
	}{
		{name: "operator precedence", expression: "2 + 3*4", want: "14"},
		{name: "grouped expression", expression: "2 * (3 + 4)^2", want: "98"},
		{name: "right associative power", expression: "2^3^2", want: "512"},
		{name: "alternate power operator", expression: "2**3**2", want: "512"},
		{name: "power before unary minus", expression: "-2^2", want: "-4"},
		{name: "negative exponent", expression: "2^-3", want: "0.125"},
		{name: "negative divisor remainder", expression: "7 % -4", want: "-1"},
		{name: "decimal remainder", expression: "-7.5 % 4", want: "0.5"},
		{name: "integer subtraction", expression: "9 - 4", want: "5"},
		{name: "decimal subtraction", expression: "2.5 - 1", want: "1.5"},
		{name: "unary plus", expression: "+2.5", want: "2.5"},
		{name: "remainder signed zero", expression: "4.0 % -2", want: "-0"},
		{name: "decimal absolute value", expression: "abs(-1.25)", want: "1.25"},
		{name: "left associative subtraction", expression: "20 - 5 - 3", want: "12"},
		{name: "left associative division", expression: "16 / 4 / 2", want: "2"},
		{name: "multiplication and remainder at equal precedence", expression: "14 % 5 * 3", want: "12"},
		{name: "parenthesized negative base", expression: "(-2)^2", want: "4"},
		{name: "negative consecutive signs", expression: "5--3", want: "8"},
		{name: "positive decimal without leading zero", expression: ".5 + .25", want: "0.75"},
		{name: "uppercase scientific notation", expression: "2E+3 - 5e2", want: "1500"},
		{name: "whitespace around expression", expression: "\t 2 +\n 3 ", want: "5"},
		{name: "zero exponent", expression: "42^0", want: "1"},
		{name: "choose all", expression: "comb(1000, 1000)", want: "1"},
		{name: "choose none", expression: "comb(1000, 0)", want: "1"},
		{name: "degree wraparound", expression: "sin(390)", want: "0.5"},
		{name: "log base below one", expression: "log(0.125, 0.5)", want: "3"},
		{name: "nested calls", expression: "sqrt(abs(-16)) + log(perm(5, 2), 20)", want: "5"},
		{name: "division", expression: "7 / 2", want: "3.5"},
		{name: "scientific notation", expression: "4.7e-3 * 2200", want: "10.34"},
		{name: "integer beyond float precision", expression: "2^53 + 1", want: "9007199254740993"},
		{name: "square root and base ten log", expression: "sqrt(144) + log(1000)", want: "15"},
		{name: "custom log base", expression: "log(8, 2)", want: "3"},
		{name: "natural log and exponential", expression: "ln(e) + exp(0)", want: "2"},
		{name: "absolute value", expression: "abs(-15)", want: "15"},
		{name: "degrees sine", expression: "sin(30)", want: "0.5"},
		{name: "degrees cosine", expression: "cos(60)", want: "0.5"},
		{name: "degrees tangent", expression: "tan(45)", want: "1"},
		{name: "radians sine", expression: "sin(pi/6)", radians: true, want: "0.5"},
		{name: "degrees inverse sine", expression: "asin(0.5)", want: "30"},
		{name: "degrees inverse cosine", expression: "acos(0)", want: "90"},
		{name: "radians inverse tangent", expression: "atan(1) * 4 / pi", radians: true, want: "1"},
		{name: "tau", expression: "tau / pi", want: "2"},
		{name: "large factorial", expression: "fact(30)", want: "265252859812191058636308480000000"},
		{name: "zero factorial", expression: "fact(0)", want: "1"},
		{name: "combinations", expression: "comb(10, 3)", want: "120"},
		{name: "permutations", expression: "perm(5, 2)", want: "20"},
		{name: "empty permutation", expression: "perm(0, 0)", want: "1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := evaluate(tc.expression, !tc.radians, nil)
			if err != nil {
				t.Fatalf("evaluate(%q): %v", tc.expression, err)
			}
			if got := result.String(); got != tc.want {
				t.Errorf("evaluate(%q) = %s, want %s", tc.expression, got, tc.want)
			}
		})
	}
}

func TestEvaluateErrors(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       error
		message    string
	}{
		{name: "empty expression", expression: "", want: errSyntax},
		{name: "whitespace-only expression", expression: "  \n\t", want: errSyntax},
		{name: "implicit multiplication", expression: "2(pi)", want: errSyntax},
		{name: "truncated exponent", expression: "1e+", want: errSyntax},
		{name: "unexpected comma", expression: "sqrt(1,)", want: errSyntax},
		{name: "excess arguments", expression: "log(2, 2, 2)", message: "인수 개수"},
		{name: "zero logarithm base", expression: "log(4, 0)", message: "밑은 양수"},
		{name: "negative factorial", expression: "fact(-1)", message: "0부터 1000까지"},
		{name: "invalid permutation", expression: "perm(1, 2)", message: "r은 n 이하여야 합니다"},
		{name: "fractional power of a negative base", expression: "(-4)^0.5", want: errDomain},
		{name: "negative real zero division", expression: "1.0 / -0.0", want: errZero},
		{name: "missing parenthesis", expression: "2*(3+4", want: errSyntax},
		{name: "trailing token", expression: "2 3", want: errSyntax},
		{name: "unsupported syntax", expression: "pi.real", want: errSyntax},
		{name: "unknown function", expression: "unknown(2)", message: "지원하지 않는 함수"},
		{name: "missing argument", expression: "sin()", message: "인수 개수"},
		{name: "division by zero", expression: "1 / 0", want: errZero},
		{name: "remainder by zero", expression: "4 % 0.0", want: errZero},
		{name: "zero to a negative power", expression: "0^-1", want: errZero},
		{name: "square root domain", expression: "sqrt(-1)", want: errDomain},
		{name: "inverse trig domain", expression: "asin(2)", want: errDomain},
		{name: "undefined tangent", expression: "tan(90)", message: "탄젠트는 정의되지 않습니다"},
		{name: "invalid logarithm base", expression: "log(2, 1)", message: "밑은 1일 수 없습니다"},
		{name: "fractional factorial", expression: "fact(2.5)", message: "0부터 1000까지"},
		{name: "factorial limit", expression: "fact(1001)", message: "0부터 1000까지"},
		{name: "invalid combination", expression: "comb(2, 3)", message: "r은 n 이하여야 합니다"},
		{name: "integer overflow guard", expression: "2^(2^20)", want: errRange},
		{name: "float overflow", expression: "exp(1000)", want: errRange},
		{name: "graph variable outside graph", expression: "x + 1", message: "그래프 모드"},
		{name: "previous answer unavailable", expression: "ans", message: "아직 이전 계산 결과가 없습니다"},
		{name: "invalid operand", expression: "[2]", want: errSyntax},
		{name: "unknown constant", expression: "unknown + 2", message: "알 수 없는 이름"},
		{name: "invalid function argument", expression: "sin(,)", want: errSyntax},
		{name: "unclosed call", expression: "sin(30", want: errSyntax},
		{name: "invalid group contents", expression: "(*2)", want: errSyntax},
		{name: "literal overflow", expression: "1e400", want: errRange},
		{name: "integer result overflow", expression: "2^11999 + 2^11999", want: errRange},
		{name: "integer too large for mixed arithmetic", expression: "fact(200) + 0.5", want: errRange},
		{name: "natural log domain", expression: "ln(0)", want: errDomain},
		{name: "integer too large for square root", expression: "sqrt(fact(200))", want: errRange},
		{name: "integer too large for angle", expression: "sin(fact(200))", want: errRange},
		{name: "integer too large for inverse angle", expression: "atan(fact(200))", want: errRange},
		{name: "integer too large for logarithm", expression: "log(2, fact(200))", want: errRange},
		{name: "input length limit", expression: strings.Repeat("1", 1001), message: "1000바이트 이내"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := evaluate(tc.expression, true, nil)
			if err == nil {
				t.Fatalf("evaluate(%q) succeeded, want an error", tc.expression)
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Errorf("evaluate(%q) error = %v, want %v", tc.expression, err, tc.want)
			}
			if tc.message != "" && !strings.Contains(err.Error(), tc.message) {
				t.Errorf("evaluate(%q) error = %q, want message containing %q", tc.expression, err, tc.message)
			}
		})
	}
}

func TestOperateRejectsUnsupportedOperator(t *testing.T) {
	if _, err := operate("//", number{real: 4}, number{real: 2}); !errors.Is(err, errSyntax) {
		t.Fatalf("operate with unsupported operator: %v, want %v", err, errSyntax)
	}
}
