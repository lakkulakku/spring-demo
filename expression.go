package main

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

const maxBits = 12000

var (
	errRange     = errors.New("계산 가능한 숫자 범위를 벗어났습니다.")
	errDomain    = errors.New("함수의 정의역을 벗어났습니다.")
	errZero      = errors.New("0으로 나눌 수 없습니다.")
	errSyntax    = errors.New("수식의 문법이나 괄호를 확인해 주세요.")
	numberPrefix = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?`)
	namePrefix   = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9]*`)
)

type number struct {
	integer *big.Int
	real    float64
}

func realNumber(value float64) (number, error) {
	if math.IsInf(value, 0) {
		return number{}, errRange
	}
	if math.IsNaN(value) {
		return number{}, errDomain
	}
	return number{real: value}, nil
}

func integerNumber(value *big.Int) (number, error) {
	if value.BitLen() > maxBits {
		return number{}, errRange
	}
	return number{integer: value}, nil
}

func (n number) float() float64 {
	if n.integer != nil {
		value, _ := new(big.Float).SetInt(n.integer).Float64()
		return value
	}
	return n.real
}

func (n number) String() string {
	if n.integer != nil {
		return n.integer.String()
	}
	return strconv.FormatFloat(n.real, 'g', 15, 64)
}

func operate(op string, left, right number) (number, error) {
	if left.integer != nil && right.integer != nil {
		a, b := left.integer, right.integer
		result := new(big.Int)
		switch op {
		case "+":
			return integerNumber(result.Add(a, b))
		case "-":
			return integerNumber(result.Sub(a, b))
		case "*":
			return integerNumber(result.Mul(a, b))
		case "/", "%":
			if b.Sign() == 0 {
				return number{}, errZero
			}
			if op == "/" {
				value, _ := new(big.Rat).SetFrac(a, b).Float64()
				return realNumber(value)
			}
			result.Mod(a, b)
			if b.Sign() < 0 && result.Sign() != 0 {
				result.Add(result, b)
			}
			return integerNumber(result)
		case "^", "**":
			if b.Sign() >= 0 {
				if a.BitLen() > 1 && (!b.IsInt64() || b.Int64() > int64((maxBits-1)/(a.BitLen()-1))) {
					return number{}, errRange
				}
				return integerNumber(result.Exp(a, b, nil))
			}
		}
	}
	a, b := left.float(), right.float()
	if math.IsInf(a, 0) || math.IsInf(b, 0) {
		return number{}, errRange
	}
	switch op {
	case "+":
		return realNumber(a + b)
	case "-":
		return realNumber(a - b)
	case "*":
		return realNumber(a * b)
	case "/", "%":
		if b == 0 {
			return number{}, errZero
		}
		if op == "/" {
			return realNumber(a / b)
		}
		remainder := math.Mod(a, b)
		if remainder == 0 {
			remainder = math.Copysign(0, b)
		} else if math.Signbit(remainder) != math.Signbit(b) {
			remainder += b
		}
		return realNumber(remainder)
	case "^", "**":
		if a == 0 && b < 0 {
			return number{}, errZero
		}
		return realNumber(math.Pow(a, b))
	}
	return number{}, errSyntax
}

type parser struct {
	rest    string
	token   string
	kind    byte
	degrees bool
	answer  *number
	x       *float64
}

func evaluate(expression string, degrees bool, answer *number) (number, error) {
	return evaluateExpression(expression, degrees, answer, nil)
}

func evaluateExpression(expression string, degrees bool, answer *number, x *float64) (number, error) {
	if len(expression) > 1000 {
		return number{}, errors.New("수식은 1000바이트 이내로 입력해 주세요.")
	}
	p := parser{rest: expression, degrees: degrees, answer: answer, x: x}
	p.next()
	result, err := p.expression(1)
	if err == nil && p.token != "" {
		err = errSyntax
	}
	return result, err
}

func (p *parser) next() {
	p.rest = strings.TrimSpace(p.rest)
	if p.rest == "" {
		p.kind, p.token = 0, ""
		return
	}
	switch {
	case strings.HasPrefix(p.rest, "**"):
		p.kind, p.token = '*', "**"
	case numberPrefix.MatchString(p.rest):
		p.kind, p.token = '0', numberPrefix.FindString(p.rest)
	case namePrefix.MatchString(p.rest):
		p.kind, p.token = 'a', namePrefix.FindString(p.rest)
	default:
		p.kind, p.token = p.rest[0], p.rest[:1]
	}
	p.rest = p.rest[len(p.token):]
}

func precedence(op string) int {
	switch op {
	case "+", "-":
		return 1
	case "*", "/", "%":
		return 2
	case "^", "**":
		return 4
	default:
		return 0
	}
}

func (p *parser) expression(minimum int) (number, error) {
	left, err := p.operand()
	for err == nil {
		op := p.token
		level := precedence(op)
		if level < minimum {
			break
		}
		p.next()
		rightMinimum := level + 1
		if level == 4 {
			rightMinimum = level
		}
		right, rightErr := p.expression(rightMinimum)
		if rightErr != nil {
			return number{}, rightErr
		}
		left, err = operate(op, left, right)
	}
	return left, err
}

func (p *parser) operand() (number, error) {
	token, kind := p.token, p.kind
	p.next()
	switch kind {
	case '+', '-':
		value, err := p.expression(3)
		if err != nil || kind == '+' {
			return value, err
		}
		if value.integer != nil {
			return integerNumber(new(big.Int).Neg(value.integer))
		}
		return realNumber(-value.real)
	case '(':
		value, err := p.expression(1)
		if err != nil {
			return number{}, err
		}
		if p.token != ")" {
			return number{}, errSyntax
		}
		p.next()
		return value, nil
	case '0':
		if !strings.ContainsAny(token, ".eE") {
			// The lexer has already matched this token as decimal digits.
			value, _ := new(big.Int).SetString(token, 10)
			return integerNumber(value)
		}
		value, err := strconv.ParseFloat(token, 64)
		if err != nil {
			return number{}, errRange
		}
		return realNumber(value)
	case 'a':
		if p.token == "(" {
			return p.call(token)
		}
		switch token {
		case "pi":
			return realNumber(math.Pi)
		case "e":
			return realNumber(math.E)
		case "tau":
			return realNumber(2 * math.Pi)
		case "x":
			if p.x == nil {
				return number{}, errors.New("x는 그래프 모드에서 사용할 수 있습니다.")
			}
			return realNumber(*p.x)
		case "ans":
			if p.answer == nil {
				return number{}, errors.New("아직 이전 계산 결과가 없습니다.")
			}
			if p.answer.integer != nil {
				return *p.answer, nil
			}
			return realNumber(p.answer.real)
		default:
			return number{}, fmt.Errorf("알 수 없는 이름 %q입니다.", token)
		}
	}
	return number{}, errSyntax
}

func (p *parser) call(name string) (number, error) {
	function, ok := functions[name]
	if !ok {
		return number{}, fmt.Errorf("지원하지 않는 함수 %q입니다.", name)
	}
	p.next()
	var args []number
	if p.token != ")" {
		for {
			arg, err := p.expression(1)
			if err != nil {
				return number{}, err
			}
			args = append(args, arg)
			if p.token != "," {
				break
			}
			p.next()
		}
	}
	if p.token != ")" {
		return number{}, errSyntax
	}
	p.next()
	if len(args) < function.minArgs || len(args) > function.maxArgs {
		return number{}, fmt.Errorf("%s 함수의 인수 개수를 확인해 주세요.", name)
	}
	return function.apply(args, p.degrees)
}
