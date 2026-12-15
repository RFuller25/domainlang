package codegen

import (
	"domain/builtins"
	"domain/ir"
)

// Emitters for the grid-neighbourhood builtins in builtins/grid.go. They walk
// the same deltas, in the same order, as dmNeighbors and ir.GridValue.Neighbors.

const declNeighborVals = `func dmNeighborVals[T any](g dmGrid[T], r, c int64, diag bool) []T {
	deltas := [8][2]int64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {-1, 1}, {1, -1}, {1, 1}}
	n := 4
	if diag {
		n = 8
	}
	out := []T{}
	for _, d := range deltas[:n] {
		nr, nc := r+d[0], c+d[1]
		if nr >= 0 && nr < int64(g.rows) && nc >= 0 && nc < int64(g.cols) {
			out = append(out, g.cells[nr*int64(g.cols)+nc])
		}
	}
	return out
}`

const declCountNeighbors = `func dmCountNeighbors[T comparable](g dmGrid[T], r, c int64, diag bool, v T) int64 {
	deltas := [8][2]int64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {-1, 1}, {1, -1}, {1, 1}}
	n := 4
	if diag {
		n = 8
	}
	var k int64
	for _, d := range deltas[:n] {
		nr, nc := r+d[0], c+d[1]
		if nr >= 0 && nr < int64(g.rows) && nc >= 0 && nc < int64(g.cols) && g.cells[nr*int64(g.cols)+nc] == v {
			k++
		}
	}
	return k
}`

const declSparseNeighborVals = `func dmSparseNeighborVals[T any](g dmSparse[T], r, c int64, diag bool) []T {
	deltas := [8][2]int64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {-1, 1}, {1, -1}, {1, 1}}
	n := 4
	if diag {
		n = 8
	}
	out := make([]T, n)
	for i, d := range deltas[:n] {
		out[i] = g.at(r+d[0], c+d[1])
	}
	return out
}`

const declSparseCountNeighbors = `func dmSparseCountNeighbors[T comparable](g dmSparse[T], r, c int64, diag bool, v T) int64 {
	deltas := [8][2]int64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {-1, 1}, {1, -1}, {1, 1}}
	n := 4
	if diag {
		n = 8
	}
	var k int64
	for _, d := range deltas[:n] {
		if g.at(r+d[0], c+d[1]) == v {
			k++
		}
	}
	return k
}`

func init() {
	for name, diag := range map[string]string{"neighborvals4": "false", "neighborvals8": "true"} {
		builtins.SetEmit(name, func(e builtins.Emitter, a []string, types []*ir.Type) (string, *ir.Type, error) {
			if types[0].Kind == ir.KSparse {
				e.Helper("dmSparse", declSparse, "slices")
				e.Helper("dmSparseNeighborVals", declSparseNeighborVals)
				return "dmSparseNeighborVals(" + a[0] + ", " + a[1] + ", " + a[2] + ", " + diag + ")", ir.List(types[0].Elem), nil
			}
			e.Helper("dmGrid", declGrid)
			e.Helper("dmNeighborVals", declNeighborVals)
			return "dmNeighborVals(" + a[0] + ", " + a[1] + ", " + a[2] + ", " + diag + ")", ir.List(types[0].Elem), nil
		})
	}
	for name, diag := range map[string]string{"countneighbors4": "false", "countneighbors8": "true"} {
		builtins.SetEmit(name, func(e builtins.Emitter, a []string, types []*ir.Type) (string, *ir.Type, error) {
			if types[0].Kind == ir.KSparse {
				e.Helper("dmSparse", declSparse, "slices")
				e.Helper("dmSparseCountNeighbors", declSparseCountNeighbors)
				return "dmSparseCountNeighbors(" + a[0] + ", " + a[1] + ", " + a[2] + ", " + diag + ", " + a[3] + ")", ir.Int(), nil
			}
			e.Helper("dmGrid", declGrid)
			e.Helper("dmCountNeighbors", declCountNeighbors)
			return "dmCountNeighbors(" + a[0] + ", " + a[1] + ", " + a[2] + ", " + diag + ", " + a[3] + ")", ir.Int(), nil
		})
	}
}
