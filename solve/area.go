package solve

// Compiled into Domain and spliced into compiled programs — see linear.go.

import (
	"errors"
)

// dmPolygon measures the closed polygon through pts, in order (the last point
// joins back to the first). It returns twice the enclosed area — the shoelace
// formula, which is Green's theorem summed edge by edge, and is always an
// integer on integer points — and the number of lattice points on the
// boundary, gcd(|Δr|, |Δc|) per edge.
func dmPolygon(pts [][2]int64) (twiceArea, boundary int64, err error) {
	if len(pts) < 3 {
		return 0, 0, errors.New("a polygon needs at least three corners")
	}
	for i, p := range pts {
		q := pts[(i+1)%len(pts)]
		twiceArea += p[0]*q[1] - q[0]*p[1]
		dr, dc := q[0]-p[0], q[1]-p[1]
		if dr < 0 {
			dr = -dr
		}
		if dc < 0 {
			dc = -dc
		}
		for dc != 0 {
			dr, dc = dc, dr%dc
		}
		boundary += dr
	}
	if twiceArea < 0 {
		twiceArea = -twiceArea
	}
	return twiceArea, boundary, nil
}

// dmPolygonArea is the enclosed area, which on integer corners is a whole or
// a half number.
func dmPolygonArea(pts [][2]int64) (float64, error) {
	a2, _, err := dmPolygon(pts)
	return float64(a2) / 2, err
}

// dmPolygonInterior counts the lattice points strictly inside — Pick's
// theorem, A = I + B/2 - 1, solved for I.
func dmPolygonInterior(pts [][2]int64) (int64, error) {
	a2, b, err := dmPolygon(pts)
	return (a2-b)/2 + 1, err
}

// dmPolygonCells counts the lattice points inside or on the boundary: the
// cells a trench and everything it encloses cover, when the corners are the
// centres of grid cells.
func dmPolygonCells(pts [][2]int64) (int64, error) {
	a2, b, err := dmPolygon(pts)
	return (a2-b)/2 + 1 + b, err
}
