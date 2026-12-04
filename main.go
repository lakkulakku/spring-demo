package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
)

const help = `수식 예시    2*(3+4), 2^10, 4.7e-3, sin(30), log(8, 2), comb(10, 3)
연산자       +  -  *  /  %  ^ (또는 **)
함수         sin cos tan asin acos atan sqrt abs exp ln log fact comb perm
상수         pi, e, tau
명령         deg (도), rad (라디안), ans (이전 결과), help (도움말), q (종료)
기본 계산    +, -, *, / 중 하나만 입력하면 숫자 두 개를 차례로 받습니다.`

func decimal(input string) (*big.Rat, error) {
	unsigned := strings.TrimPrefix(strings.TrimPrefix(input, "+"), "-")
	if unsigned == "" || len(input) > 1000 || numberPrefix.FindString(unsigned) != unsigned {
		return nil, errors.New("유효한 숫자를 입력해 주세요.")
	}
	if i := strings.IndexAny(input, "eE"); i >= 0 {
		exponent, err := strconv.Atoi(input[i+1:])
		if err != nil || exponent < -1000 || exponent > 1000 {
			return nil, errRange
		}
	}
	result, ok := new(big.Rat).SetString(input)
	if !ok {
		return nil, errors.New("유효한 숫자를 입력해 주세요.")
	}
	return result, nil
}

func basicCalculation(input *bufio.Scanner, output io.Writer, op string) (*big.Rat, error) {
	fmt.Fprint(output, "첫 번째 숫자: ")
	if !input.Scan() {
		return nil, io.EOF
	}
	left, err := decimal(strings.TrimSpace(input.Text()))
	if err != nil {
		return nil, err
	}
	fmt.Fprint(output, "두 번째 숫자: ")
	if !input.Scan() {
		return nil, io.EOF
	}
	right, err := decimal(strings.TrimSpace(input.Text()))
	if err != nil {
		return nil, err
	}

	switch op {
	case "+":
		return left.Add(left, right), nil
	case "-":
		return left.Sub(left, right), nil
	case "*":
		return left.Mul(left, right), nil
	case "/":
		if right.Sign() == 0 {
			return nil, errZero
		}
		return left.Quo(left, right), nil
	}
	return nil, errSyntax
}

func run(reader io.Reader, output io.Writer) error {
	input := bufio.NewScanner(reader)
	mode := "deg"
	var answer *number
	fmt.Fprintln(output, "공학 계산기 | help: 사용법, q: 종료")
	for {
		fmt.Fprintf(output, "[%s] 수식: ", strings.ToUpper(mode))
		if !input.Scan() {
			fmt.Fprintln(output)
			return input.Err()
		}
		expression := strings.TrimSpace(input.Text())
		switch strings.ToLower(expression) {
		case "q":
			return nil
		case "":
			continue
		case "help":
			fmt.Fprintln(output, help)
		case "deg", "rad":
			mode = strings.ToLower(expression)
			unit := "도"
			if mode == "rad" {
				unit = "라디안"
			}
			fmt.Fprintln(output, "각도 단위 =", unit)
		case "+", "-", "*", "/":
			result, err := basicCalculation(input, output, expression)
			if errors.Is(err, io.EOF) {
				fmt.Fprintln(output)
				return input.Err()
			}
			if err != nil {
				fmt.Fprintln(output, err)
				continue
			}
			approximate, _ := result.Float64()
			answer = &number{real: approximate}
			formatted := new(big.Float).SetPrec(256).SetRat(result).Text('g', 28)
			fmt.Fprintln(output, "결과:", formatted)
		default:
			result, err := evaluate(expression, mode == "deg", answer)
			if err != nil {
				fmt.Fprintln(output, err)
				continue
			}
			answer = &result
			fmt.Fprintln(output, "결과:", result)
		}
	}
}

func main() {
	runCommand(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Exit)
}

func runCommand(args []string, input io.Reader, output, errorOutput io.Writer, exit func(int)) {
	if len(args) > 0 && args[0] == "-gui" {
		address := "127.0.0.1:3000"
		if len(args) > 1 {
			address = args[1]
		}
		if err := serveGUI(address, output); err != nil {
			fmt.Fprintln(errorOutput, "GUI를 시작할 수 없습니다:", err)
			exit(1)
		}
		return
	}
	if err := run(input, output); err != nil {
		fmt.Fprintln(errorOutput, "입력을 읽을 수 없습니다:", err)
		exit(1)
	}
}
