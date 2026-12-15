package solve

// Compiled into Domain and spliced into compiled programs — see linear.go.

import (
	"errors"
	"math/big"
)

// dmDifferences returns the leading entry of each row of the finite
// difference table of xs: xs[0], Δxs[0], Δ²xs[0], … down to the first row that
// is all zero (left out), or to a single entry. These are the coefficients of
// xs's Newton forward-difference polynomial.
func dmDifferences(xs []int64) []*big.Int {
	row := make([]*big.Int, len(xs))
	for i, x := range xs {
		row[i] = big.NewInt(x)
	}
	var lead []*big.Int
	for len(row) > 0 {
		zero := true
		for _, v := range row {
			if v.Sign() != 0 {
				zero = false
				break
			}
		}
		if zero {
			break
		}
		lead = append(lead, row[0])
		next := make([]*big.Int, len(row)-1)
		for i := range next {
			next[i] = new(big.Int).Sub(row[i+1], row[i])
		}
		row = next
	}
	return lead
}

// dmExtrapolate is the term at position at (0-based, any integer: past the
// end extrapolates forward, below zero backward) of the lowest-degree
// polynomial through xs, which the finite differences find exactly:
//
//	f(at) = Σₖ Δᵏf(0) · C(at, k)
//
// with C the binomial coefficient generalised to any integer at. A sequence of
// n terms always has such a polynomial, of degree at most n-1; a puzzle whose
// differences reach zero sooner gets the lower degree it was built from.
func dmExtrapolate(xs []int64, at int64) (int64, error) {
	if len(xs) == 0 {
		return 0, errors.New("cannot extrapolate an empty sequence")
	}
	lead := dmDifferences(xs)
	total := new(big.Int)
	binom := big.NewInt(1) // C(at, 0)
	a := big.NewInt(at)
	for k, d := range lead {
		if k > 0 {
			// C(at, k) = C(at, k-1) · (at - k + 1) / k, exact at every step.
			binom.Mul(binom, new(big.Int).Sub(a, big.NewInt(int64(k-1))))
			binom.Quo(binom, big.NewInt(int64(k)))
		}
		total.Add(total, new(big.Int).Mul(d, binom))
	}
	if !total.IsInt64() {
		return 0, errors.New("the extrapolated value does not fit in a 64-bit integer")
	}
	return total.Int64(), nil
}
