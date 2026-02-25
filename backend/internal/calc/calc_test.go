package calc

import (
	"errors"
	"math"
	"testing"

	"github.com/felix/calculator/backend/internal/models"
)

func TestExecute_Add(t *testing.T) {
	a := 3.0
	b := 4.0
	result, err := Execute(models.CalcRequest{Op: "add", A: &a, B: &b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 7 {
		t.Fatalf("expected 7, got %v", result)
	}
}

func TestExecute_Sub(t *testing.T) {
	a := 10.0
	b := 3.0
	result, err := Execute(models.CalcRequest{Op: "sub", A: &a, B: &b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 7 {
		t.Fatalf("expected 7, got %v", result)
	}
}

func TestExecute_Mul(t *testing.T) {
	a := 2.5
	b := 4.0
	result, err := Execute(models.CalcRequest{Op: "mul", A: &a, B: &b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 10 {
		t.Fatalf("expected 10, got %v", result)
	}
}

func TestExecute_Div(t *testing.T) {
	a := 8.0
	b := 2.0
	result, err := Execute(models.CalcRequest{Op: "div", A: &a, B: &b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 4 {
		t.Fatalf("expected 4, got %v", result)
	}
}

func TestExecute_DivByZero(t *testing.T) {
	a := 8.0
	b := 0.0
	_, err := Execute(models.CalcRequest{Op: "div", A: &a, B: &b})
	if !errors.Is(err, ErrDivisionByZero) {
		t.Fatalf("expected ErrDivisionByZero, got %v", err)
	}
}

func TestExecute_Pow(t *testing.T) {
	a := 2.0
	b := 3.0
	result, err := Execute(models.CalcRequest{Op: "pow", A: &a, B: &b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 8 {
		t.Fatalf("expected 8, got %v", result)
	}
}

func TestExecute_Sqrt(t *testing.T) {
	a := 9.0
	result, err := Execute(models.CalcRequest{Op: "sqrt", A: &a})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != 3 {
		t.Fatalf("expected 3, got %v", result)
	}
}

func TestExecute_NegativeSqrt(t *testing.T) {
	a := -9.0
	_, err := Execute(models.CalcRequest{Op: "sqrt", A: &a})
	if !errors.Is(err, ErrNegativeSqrt) {
		t.Fatalf("expected ErrNegativeSqrt, got %v", err)
	}
}

func TestExecute_Pct(t *testing.T) {
	a := 25.0
	b := 200.0
	result, err := Execute(models.CalcRequest{Op: "pct", A: &a, B: &b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(result-50) > 1e-9 {
		t.Fatalf("expected 50, got %v", result)
	}
}

func TestExecute_UnsupportedOp(t *testing.T) {
	a := 1.0
	b := 2.0
	_, err := Execute(models.CalcRequest{Op: "noop", A: &a, B: &b})
	if !errors.Is(err, ErrUnsupportedOp) {
		t.Fatalf("expected ErrUnsupportedOp, got %v", err)
	}
}
