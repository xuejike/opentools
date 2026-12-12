// Package calc 提供计算器引擎的函数实现。
package calc

import (
	"math"
	"math/big"
)

// 三角函数

func (e *Engine) sinFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	// 转换为弧度
	if e.config.AngleUnit == "deg" {
		f = f * math.Pi / 180
	} else if e.config.AngleUnit == "grad" {
		f = f * math.Pi / 200
	}
	return new(big.Rat).SetFloat64(math.Sin(f)), nil
}

func (e *Engine) cosFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	if e.config.AngleUnit == "deg" {
		f = f * math.Pi / 180
	} else if e.config.AngleUnit == "grad" {
		f = f * math.Pi / 200
	}
	return new(big.Rat).SetFloat64(math.Cos(f)), nil
}

func (e *Engine) tanFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	if e.config.AngleUnit == "deg" {
		f = f * math.Pi / 180
	} else if e.config.AngleUnit == "grad" {
		f = f * math.Pi / 200
	}
	return new(big.Rat).SetFloat64(math.Tan(f)), nil
}

func (e *Engine) asinFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	result := math.Asin(f)
	if e.config.AngleUnit == "deg" {
		result = result * 180 / math.Pi
	} else if e.config.AngleUnit == "grad" {
		result = result * 200 / math.Pi
	}
	return new(big.Rat).SetFloat64(result), nil
}

func (e *Engine) acosFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	result := math.Acos(f)
	if e.config.AngleUnit == "deg" {
		result = result * 180 / math.Pi
	} else if e.config.AngleUnit == "grad" {
		result = result * 200 / math.Pi
	}
	return new(big.Rat).SetFloat64(result), nil
}

func (e *Engine) atanFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	result := math.Atan(f)
	if e.config.AngleUnit == "deg" {
		result = result * 180 / math.Pi
	} else if e.config.AngleUnit == "grad" {
		result = result * 200 / math.Pi
	}
	return new(big.Rat).SetFloat64(result), nil
}

// 幂函数和对数

func (e *Engine) sqrtFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	if f < 0 {
		return new(big.Rat), nil // 返回 0 或错误
	}
	return new(big.Rat).SetFloat64(math.Sqrt(f)), nil
}

func (e *Engine) cbrtFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	return new(big.Rat).SetFloat64(math.Cbrt(f)), nil
}

func (e *Engine) logFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	if f <= 0 {
		return new(big.Rat), nil
	}
	return new(big.Rat).SetFloat64(math.Log10(f)), nil
}

func (e *Engine) lnFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	if f <= 0 {
		return new(big.Rat), nil
	}
	return new(big.Rat).SetFloat64(math.Log(f)), nil
}

func (e *Engine) expFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	return new(big.Rat).SetFloat64(math.Exp(f)), nil
}

// 取整函数

func (e *Engine) absFunc(args []*big.Rat) (*big.Rat, error) {
	return new(big.Rat).Abs(args[0]), nil
}

func (e *Engine) ceilFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	return new(big.Rat).SetFloat64(math.Ceil(f)), nil
}

func (e *Engine) floorFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	return new(big.Rat).SetFloat64(math.Floor(f)), nil
}

func (e *Engine) roundFunc(args []*big.Rat) (*big.Rat, error) {
	f, _ := args[0].Float64()
	return new(big.Rat).SetFloat64(math.Round(f)), nil
}

// 聚合函数

func (e *Engine) minFunc(args []*big.Rat) (*big.Rat, error) {
	if len(args) == 0 {
		return new(big.Rat), nil
	}
	result := new(big.Rat).Set(args[0])
	for _, arg := range args[1:] {
		if arg.Cmp(result) < 0 {
			result.Set(arg)
		}
	}
	return result, nil
}

func (e *Engine) maxFunc(args []*big.Rat) (*big.Rat, error) {
	if len(args) == 0 {
		return new(big.Rat), nil
	}
	result := new(big.Rat).Set(args[0])
	for _, arg := range args[1:] {
		if arg.Cmp(result) > 0 {
			result.Set(arg)
		}
	}
	return result, nil
}

func (e *Engine) sumFunc(args []*big.Rat) (*big.Rat, error) {
	result := new(big.Rat)
	for _, arg := range args {
		result.Add(result, arg)
	}
	return result, nil
}

func (e *Engine) avgFunc(args []*big.Rat) (*big.Rat, error) {
	if len(args) == 0 {
		return new(big.Rat), nil
	}
	sum, _ := e.sumFunc(args)
	return new(big.Rat).Quo(sum, new(big.Rat).SetInt64(int64(len(args)))), nil
}

// 其他函数

func (e *Engine) powFunc(args []*big.Rat) (*big.Rat, error) {
	base, _ := args[0].Float64()
	exp, _ := args[1].Float64()
	return new(big.Rat).SetFloat64(math.Pow(base, exp)), nil
}

func (e *Engine) modFunc(args []*big.Rat) (*big.Rat, error) {
	if args[1].Sign() == 0 {
		return nil, ErrDivideByZero
	}
	a, _ := args[0].Float64()
	b, _ := args[1].Float64()
	return new(big.Rat).SetFloat64(math.Mod(a, b)), nil
}
