package algokit

import (
	"testing"
)

func TestAlgos(t *testing.T) {
	amount := Algos(1.5)
	if amount.MicroAlgos() != 1_500_000 {
		t.Errorf("expected 1500000, got %d", amount.MicroAlgos())
	}
	if amount.Algos() != 1.5 {
		t.Errorf("expected 1.5, got %f", amount.Algos())
	}
}

func TestMicroAlgos(t *testing.T) {
	amount := MicroAlgos(500_000)
	if amount.MicroAlgos() != 500_000 {
		t.Errorf("expected 500000, got %d", amount.MicroAlgos())
	}
	if amount.Algos() != 0.5 {
		t.Errorf("expected 0.5, got %f", amount.Algos())
	}
}

func TestAlgoAmountString(t *testing.T) {
	whole := Algos(5)
	if whole.String() != "5 ALGO" {
		t.Errorf("expected '5 ALGO', got '%s'", whole.String())
	}
}

func TestAlgoAmountArithmetic(t *testing.T) {
	a := Algos(1)
	b := Algos(2)

	sum := a.Add(b)
	if sum.MicroAlgos() != 3_000_000 {
		t.Errorf("expected 3000000, got %d", sum.MicroAlgos())
	}

	diff := b.Sub(a)
	if diff.MicroAlgos() != 1_000_000 {
		t.Errorf("expected 1000000, got %d", diff.MicroAlgos())
	}

	// Underflow protection
	result := a.Sub(b)
	if result.MicroAlgos() != 0 {
		t.Errorf("expected 0 (underflow protection), got %d", result.MicroAlgos())
	}
}

func TestAlgoAmountIsZero(t *testing.T) {
	zero := MicroAlgos(0)
	if !zero.IsZero() {
		t.Error("expected IsZero to be true")
	}

	nonZero := Algos(1)
	if nonZero.IsZero() {
		t.Error("expected IsZero to be false")
	}
}
