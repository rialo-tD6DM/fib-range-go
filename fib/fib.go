package fib

import (
	"errors"
	"math/big"
)

var (
	ErrNegativeStart    = errors.New("start index must be non-negative")
	ErrNonPositiveCount = errors.New("count must be positive")
)

// Range returns count Fibonacci numbers beginning at start.
func Range(start, count int) ([]*big.Int, error) {
	if start < 0 {
		return nil, ErrNegativeStart
	}
	if count <= 0 {
		return nil, ErrNonPositiveCount
	}

	a := big.NewInt(0)
	b := big.NewInt(1)
	for i := 0; i < start; i++ {
		next := new(big.Int).Add(a, b)
		a, b = b, next
	}

	out := make([]*big.Int, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, new(big.Int).Set(a))
		next := new(big.Int).Add(a, b)
		a, b = b, next
	}
	return out, nil
}

// At returns the Fibonacci number at index n.
func At(n int) (*big.Int, error) {
	values, err := Range(n, 1)
	if err != nil {
		return nil, err
	}
	return values[0], nil
}
