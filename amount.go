package algokit

import "fmt"

// MicroAlgosPerAlgo is the number of microAlgos in one Algo.
const MicroAlgosPerAlgo = 1_000_000

// AlgoAmount represents an amount in either Algos or microAlgos.
type AlgoAmount struct {
	microAlgos uint64
}

// Algos creates an AlgoAmount from a value in Algos.
func Algos(amount float64) AlgoAmount {
	return AlgoAmount{microAlgos: uint64(amount * MicroAlgosPerAlgo)}
}

// MicroAlgos creates an AlgoAmount from a value in microAlgos.
func MicroAlgos(amount uint64) AlgoAmount {
	return AlgoAmount{microAlgos: amount}
}

// MicroAlgosValue returns the amount in microAlgos.
func (a AlgoAmount) MicroAlgos() uint64 {
	return a.microAlgos
}

// AlgosValue returns the amount in Algos.
func (a AlgoAmount) Algos() float64 {
	return float64(a.microAlgos) / MicroAlgosPerAlgo
}

// String returns a human-readable representation of the amount.
func (a AlgoAmount) String() string {
	if a.microAlgos%MicroAlgosPerAlgo == 0 {
		return fmt.Sprintf("%d ALGO", a.microAlgos/MicroAlgosPerAlgo)
	}
	return fmt.Sprintf("%.6f ALGO", a.Algos())
}

// IsZero returns true if the amount is zero.
func (a AlgoAmount) IsZero() bool {
	return a.microAlgos == 0
}

// Add returns the sum of two AlgoAmounts.
func (a AlgoAmount) Add(other AlgoAmount) AlgoAmount {
	return AlgoAmount{microAlgos: a.microAlgos + other.microAlgos}
}

// Sub returns the difference of two AlgoAmounts.
func (a AlgoAmount) Sub(other AlgoAmount) AlgoAmount {
	if a.microAlgos < other.microAlgos {
		return AlgoAmount{}
	}
	return AlgoAmount{microAlgos: a.microAlgos - other.microAlgos}
}
