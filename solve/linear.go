package solve

// This file is compiled into Domain, where the interpreter calls it, and its
// text is spliced into every compiled program that uses Solve Linear System
// (see source.go), so the two backends run the same code. Keep it to the
// standard library, and keep every top-level name prefixed dm so it cannot
// collide with the code generator's own helpers.

import (
	"errors"
	"fmt"
	"math/big"
)

// dmLinRREF reduces the augmented system rows (each n coefficients, then the
// right-hand side) to reduced row echelon form over the rationals. It returns
// the reduced rows that are not all zero, the pivot column of each, and
// whether the system is consistent.
func dmLinRREF(rows [][]int64) ([][]*big.Rat, []int, bool, error) {
	if len(rows) == 0 {
		return nil, nil, false, errors.New("no equations to solve")
	}
	width := len(rows[0])
	if width < 2 {
		return nil, nil, false, errors.New("each equation needs at least one coefficient and a right-hand side")
	}
	m := make([][]*big.Rat, len(rows))
	for i, r := range rows {
		if len(r) != width {
			return nil, nil, false, fmt.Errorf("equation %d has %d numbers, but equation 0 has %d — "+
				"every equation lists one coefficient per unknown, then the right-hand side", i, len(r), width)
		}
		m[i] = make([]*big.Rat, width)
		for j, v := range r {
			m[i][j] = new(big.Rat).SetInt64(v)
		}
	}
	n := width - 1
	var pivots []int
	row := 0
	for col := 0; col < n && row < len(m); col++ {
		p := -1
		for i := row; i < len(m); i++ {
			if m[i][col].Sign() != 0 {
				p = i
				break
			}
		}
		if p < 0 {
			continue
		}
		m[row], m[p] = m[p], m[row]
		inv := new(big.Rat).Inv(m[row][col])
		for j := col; j < width; j++ {
			m[row][j].Mul(m[row][j], inv)
		}
		for i := range m {
			if i == row || m[i][col].Sign() == 0 {
				continue
			}
			f := new(big.Rat).Set(m[i][col])
			for j := col; j < width; j++ {
				m[i][j].Sub(m[i][j], new(big.Rat).Mul(f, m[row][j]))
			}
		}
		pivots = append(pivots, col)
		row++
	}
	// Rows from here down have no pivot: all their coefficients are zero, so a
	// non-zero right-hand side is 0 = b, a contradiction.
	for i := row; i < len(m); i++ {
		if m[i][n].Sign() != 0 {
			return nil, nil, false, nil
		}
	}
	return m[:row], pivots, true, nil
}

// dmLinUnique solves a system that must have exactly one solution, returning
// it as rationals, or nil when the system has none.
func dmLinUnique(rows [][]int64) ([]*big.Rat, error) {
	m, pivots, ok, err := dmLinRREF(rows)
	if err != nil || !ok {
		return nil, err
	}
	n := len(rows[0]) - 1
	if len(pivots) < n {
		return nil, fmt.Errorf("the system has infinitely many solutions (%d unknowns, %d independent equations); "+
			"Mode: Smallest picks the non-negative integer one with the smallest sum", n, len(pivots))
	}
	out := make([]*big.Rat, n)
	for i, col := range pivots {
		out[col] = m[i][n]
	}
	return out, nil
}

// dmLinSolveInt is the default mode: the unique solution, when it is made of
// integers. A system with no solution, or whose one solution is fractional,
// has no integer solution and gives an empty list — the "this machine has no
// prize" answer a puzzle wants to filter on rather than fail over.
func dmLinSolveInt(rows [][]int64) ([]int64, error) {
	sol, err := dmLinUnique(rows)
	if err != nil || sol == nil {
		return []int64{}, err
	}
	out := make([]int64, len(sol))
	for i, q := range sol {
		if !q.IsInt() || !q.Num().IsInt64() {
			return []int64{}, nil
		}
		out[i] = q.Num().Int64()
	}
	return out, nil
}

// dmLinSolveFloat is the unique solution as floating point, or an empty list
// when there is none.
func dmLinSolveFloat(rows [][]int64) ([]float64, error) {
	sol, err := dmLinUnique(rows)
	if err != nil || sol == nil {
		return []float64{}, err
	}
	out := make([]float64, len(sol))
	for i, q := range sol {
		out[i], _ = q.Float64()
	}
	return out, nil
}

// dmLinSolveSmallest finds the non-negative integer solution with the smallest
// sum, or an empty list when there is none — "fewest presses" when each
// unknown counts how often a button is pushed.
//
// It reduces the system, which leaves each pivot unknown a function of the
// free ones, then searches the free unknowns. The search needs a ceiling for
// each free unknown, and takes it from the equations: in one whose
// coefficients are all non-negative, an unknown with coefficient a can be at
// most b / a. A free unknown no such equation limits is refused, since no
// finite search could rule out a smaller sum further out.
func dmLinSolveSmallest(rows [][]int64) ([]int64, error) {
	m, pivots, ok, err := dmLinRREF(rows)
	if err != nil {
		return nil, err
	}
	if !ok {
		return []int64{}, nil
	}
	n := len(rows[0]) - 1

	// Ceilings from the original equations.
	ceil := make([]int64, n)
	for j := range ceil {
		ceil[j] = -1
	}
	for _, r := range rows {
		nonNeg := r[n] >= 0
		for _, a := range r[:n] {
			if a < 0 {
				nonNeg = false
			}
		}
		if !nonNeg {
			continue
		}
		for j, a := range r[:n] {
			if a > 0 && (ceil[j] < 0 || r[n]/a < ceil[j]) {
				ceil[j] = r[n] / a
			}
		}
	}

	isPivot := make([]bool, n)
	for _, c := range pivots {
		isPivot[c] = true
	}
	var free []int
	for j := 0; j < n; j++ {
		if !isPivot[j] {
			free = append(free, j)
			if ceil[j] < 0 {
				return nil, fmt.Errorf("unknown %d is not limited by any equation whose coefficients are all non-negative, "+
					"so no search can be sure it found the smallest sum", j)
			}
		}
	}

	// Each reduced row, scaled to integers: d·x_pivot + Σ c_f·x_f = e.
	type intRow struct {
		d, e int64
		c    []int64 // one per free unknown, in free's order
	}
	irows := make([]intRow, len(m))
	for i, r := range m {
		lcm := big.NewInt(1)
		for _, q := range r {
			den := q.Denom()
			g := new(big.Int).GCD(nil, nil, lcm, den)
			lcm.Mul(lcm, new(big.Int).Quo(den, g))
		}
		scaled := func(q *big.Rat) (int64, error) {
			v := new(big.Int).Mul(q.Num(), new(big.Int).Quo(lcm, q.Denom()))
			if !v.IsInt64() {
				return 0, errors.New("the reduced system's coefficients are too large for 64-bit integers")
			}
			return v.Int64(), nil
		}
		var ir intRow
		if ir.d, err = scaled(r[pivots[i]]); err != nil {
			return nil, err
		}
		if ir.e, err = scaled(r[n]); err != nil {
			return nil, err
		}
		ir.c = make([]int64, len(free))
		for k, f := range free {
			if ir.c[k], err = scaled(r[f]); err != nil {
				return nil, err
			}
		}
		irows[i] = ir
	}

	best := int64(-1)
	var bestSol []int64
	vals := make([]int64, len(free))
	sol := make([]int64, n)
	var search func(k int, partial int64)
	search = func(k int, partial int64) {
		if best >= 0 && partial >= best {
			return
		}
		if k < len(free) {
			for v := int64(0); v <= ceil[free[k]]; v++ {
				vals[k] = v
				search(k+1, partial+v)
			}
			return
		}
		sum := partial
		for i, ir := range irows {
			num := ir.e
			for k, c := range ir.c {
				num -= c * vals[k]
			}
			if num%ir.d != 0 {
				return
			}
			x := num / ir.d
			if x < 0 {
				return
			}
			sol[pivots[i]] = x
			sum += x
		}
		if best >= 0 && sum >= best {
			return
		}
		for k, f := range free {
			sol[f] = vals[k]
		}
		best = sum
		bestSol = append(bestSol[:0], sol...)
	}
	search(0, 0)
	if best < 0 {
		return []int64{}, nil
	}
	return bestSol, nil
}

// dmLinSolveXor solves the system over GF(2) — every number taken mod 2, and
// addition is exclusive or — and returns the solution with the fewest ones,
// or an empty list when there is none: "which buttons, pressed once each,
// toggle exactly these lights", with the fewest presses. Pressing a button
// twice undoes it, which is why each unknown is 0 or 1.
//
// Elimination leaves each pivot unknown a function of the free ones, and the
// free ones are searched exhaustively for the lightest solution; more than 24
// of them is refused, since that search would not finish.
func dmLinSolveXor(rows [][]int64) ([]int64, error) {
	if len(rows) == 0 {
		return nil, errors.New("no equations to solve")
	}
	width := len(rows[0])
	if width < 2 {
		return nil, errors.New("each equation needs at least one coefficient and a right-hand side")
	}
	m := make([][]bool, len(rows))
	for i, r := range rows {
		if len(r) != width {
			return nil, fmt.Errorf("equation %d has %d numbers, but equation 0 has %d — "+
				"every equation lists one coefficient per unknown, then the right-hand side", i, len(r), width)
		}
		m[i] = make([]bool, width)
		for j, v := range r {
			m[i][j] = v%2 != 0
		}
	}
	n := width - 1
	var pivots []int
	row := 0
	for col := 0; col < n && row < len(m); col++ {
		p := -1
		for i := row; i < len(m); i++ {
			if m[i][col] {
				p = i
				break
			}
		}
		if p < 0 {
			continue
		}
		m[row], m[p] = m[p], m[row]
		for i := range m {
			if i != row && m[i][col] {
				for j := col; j < width; j++ {
					m[i][j] = m[i][j] != m[row][j]
				}
			}
		}
		pivots = append(pivots, col)
		row++
	}
	for i := row; i < len(m); i++ {
		if m[i][n] {
			return []int64{}, nil
		}
	}
	isPivot := make([]bool, n)
	for _, c := range pivots {
		isPivot[c] = true
	}
	var free []int
	for j := 0; j < n; j++ {
		if !isPivot[j] {
			free = append(free, j)
		}
	}
	if len(free) > 24 {
		return nil, fmt.Errorf("%d unknowns are left free, and searching 2^%d choices of them would not finish", len(free), len(free))
	}
	best := -1
	var bestSol []int64
	sol := make([]int64, n)
	for mask := 0; mask < 1<<len(free); mask++ {
		weight := 0
		for k, f := range free {
			sol[f] = int64(mask >> k & 1)
			weight += mask >> k & 1
		}
		for i, col := range pivots {
			x := m[i][n]
			for k, f := range free {
				if m[i][f] && mask>>k&1 == 1 {
					x = !x
				}
			}
			sol[col] = 0
			if x {
				sol[col] = 1
				weight++
			}
		}
		if best < 0 || weight < best {
			best = weight
			bestSol = append(bestSol[:0], sol...)
		}
	}
	return bestSol, nil
}
