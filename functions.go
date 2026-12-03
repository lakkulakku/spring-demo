package main

import (
	"errors"
	"math"
	"math/big"
)

type function struct {
	minArgs, maxArgs int
	apply            func([]number, bool) (number, error)
}

var functions = map[string]function{
	"abs":  {1, 1, absolute},
	"sqrt": unary(math.Sqrt),
	"exp":  unary(math.Exp),
	"ln": unary(func(value float64) float64 {
		if value <= 0 {
			return math.NaN()
		}
		return math.Log(value)
	}),
	"log":  {1, 2, logarithm},
	"fact": {1, 1, count("fact")},
	"comb": {2, 2, count("comb")},
	"perm": {2, 2, count("perm")},
	"sin":  angleFunction(math.Sin, false),
	"cos":  angleFunction(math.Cos, false),
	"tan":  angleFunction(math.Tan, true),
	"asin": inverseAngleFunction(math.Asin),
	"acos": inverseAngleFunction(math.Acos),
	"atan": inverseAngleFunction(math.Atan),
}

func absolute(args []number, _ bool) (number, error) {
	value := args[0]
	if value.integer != nil {
		return integerNumber(new(big.Int).Abs(value.integer))
	}
	return realNumber(math.Abs(value.real))
}

func unary(operation func(float64) float64) function {
	return function{1, 1, func(args []number, _ bool) (number, error) {
		value := args[0].float()
		if math.IsInf(value, 0) {
			return number{}, errRange
		}
		return realNumber(operation(value))
	}}
}

func angleFunction(operation func(float64) float64, tangent bool) function {
	return function{1, 1, func(args []number, degrees bool) (number, error) {
		value := args[0].float()
		if math.IsInf(value, 0) {
			return number{}, errRange
		}
		period := 2 * math.Pi
		if degrees {
			period = 360
		}
		angle := math.Remainder(value, period)
		if tangent && math.Abs(angle) == period/4 {
			return number{}, errors.New("이 각도에서 탄젠트는 정의되지 않습니다.")
		}
		if degrees {
			angle *= math.Pi / 180
		}
		return realNumber(operation(angle))
	}}
}

func inverseAngleFunction(operation func(float64) float64) function {
	return function{1, 1, func(args []number, degrees bool) (number, error) {
		value := args[0].float()
		if math.IsInf(value, 0) {
			return number{}, errRange
		}
		angle := operation(value)
		if degrees {
			angle *= 180 / math.Pi
		}
		return realNumber(angle)
	}}
}

func logarithm(args []number, _ bool) (number, error) {
	value, base := args[0].float(), 10.0
	if len(args) == 2 {
		base = args[1].float()
	}
	if math.IsInf(value, 0) || math.IsInf(base, 0) {
		return number{}, errRange
	}
	if value <= 0 || base <= 0 || base == 1 {
		return number{}, errors.New("로그의 값과 밑은 양수여야 하며, 밑은 1일 수 없습니다.")
	}
	if base == 10 {
		return realNumber(math.Log10(value))
	}
	return realNumber(math.Log(value) / math.Log(base))
}

func count(name string) func([]number, bool) (number, error) {
	return func(args []number, _ bool) (number, error) {
		var values [2]int64
		for i, arg := range args {
			value := arg.float()
			if value < 0 || value > 1000 || value != math.Trunc(value) {
				return number{}, errors.New("0부터 1000까지의 정수를 입력해 주세요.")
			}
			values[i] = int64(value)
		}
		n, r := values[0], values[1]
		if r > n {
			return number{}, errors.New("조합과 순열에서 r은 n 이하여야 합니다.")
		}
		result := new(big.Int)
		switch name {
		case "fact":
			result.MulRange(1, n)
		case "comb":
			result.Binomial(n, r)
		case "perm":
			result.MulRange(n-r+1, n)
		}
		return integerNumber(result)
	}
}
