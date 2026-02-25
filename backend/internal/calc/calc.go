package calc

import (
	"errors"
	"math"
	"strings"

	"github.com/felix/calculator/backend/internal/models"
)

var (
	ErrDivisionByZero = errors.New("division by zero")
	ErrNegativeSqrt   = errors.New("square root of negative number")
	ErrUnsupportedOp  = errors.New("unsupported operation")
)

func Execute(req models.CalcRequest) (float64, error) {
	op := strings.TrimSpace(req.Op)
	a := deref(req.A)
	b := deref(req.B)

	switch op {
	case "add":
		return Add(a, b), nil
	case "sub":
		return Sub(a, b), nil
	case "mul":
		return Mul(a, b), nil
	case "div":
		return Div(a, b)
	case "pow":
		return Pow(a, b), nil
	case "sqrt":
		return Sqrt(a)
	case "pct":
		return Pct(a, b), nil
	default:
		return 0, ErrUnsupportedOp
	}
}

func Add(a, b float64) float64 {
	return a + b
}

func Sub(a, b float64) float64 {
	return a - b
}

func Mul(a, b float64) float64 {
	return a * b
}

func Div(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a / b, nil
}

func Pow(a, b float64) float64 {
	return math.Pow(a, b)
}

func Sqrt(a float64) (float64, error) {
	if a < 0 {
		return 0, ErrNegativeSqrt
	}
	return math.Sqrt(a), nil
}

func Pct(a, b float64) float64 {
	return (a * b) / 100
}

func deref(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}
