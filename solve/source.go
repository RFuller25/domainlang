// Package solve holds the numerical expansions — Solve Linear System,
// Extrapolate and Polygon Area — written once for both backends.
//
// The interpreter calls the exported functions below. The code generator
// cannot import this package into a compiled program (a compiled program is
// one standalone file), so it splices in the text of the same files instead:
// Decls returns a file's declarations and the standard-library imports they
// need. One implementation, two backends, nothing to keep in step by hand.
package solve

import (
	"embed"
	"regexp"
	"strings"
)

//go:embed linear.go extrapolate.go area.go graph.go ranges.go compress.go nested.go
var files embed.FS

var importBlock = regexp.MustCompile(`(?s)import \((.*?)\)\n`)
var quoted = regexp.MustCompile(`"([^"]+)"`)

// Decls returns the top-level declarations of one of this package's spliced
// files (with its package clause and imports removed) and the import paths
// they need.
func Decls(file string) (src string, imports []string) {
	b, err := files.ReadFile(file)
	if err != nil {
		panic("solve: no spliced file " + file)
	}
	s := string(b)
	if m := importBlock.FindStringSubmatchIndex(s); m != nil {
		for _, q := range quoted.FindAllStringSubmatch(s[m[2]:m[3]], -1) {
			imports = append(imports, q[1])
		}
		s = s[m[1]:]
	}
	s = strings.TrimSpace(s)
	return s, imports
}

// Linear system modes, as the expansion's Mode: names them.
const (
	ModeInteger  = "Integer"
	ModeFloat    = "Float"
	ModeSmallest = "Smallest"
	ModeXor      = "Xor"
)

// LinearInt, LinearFloat and LinearSmallest are the three modes of Solve
// Linear System; see linear.go.
func LinearInt(rows [][]int64) ([]int64, error)       { return dmLinSolveInt(rows) }
func LinearFloat(rows [][]int64) ([]float64, error)   { return dmLinSolveFloat(rows) }
func LinearXor(rows [][]int64) ([]int64, error)       { return dmLinSolveXor(rows) }
func LinearSmallest(rows [][]int64) ([]int64, error)  { return dmLinSolveSmallest(rows) }
func Extrapolate(xs []int64, at int64) (int64, error) { return dmExtrapolate(xs, at) }
func PolygonArea(pts [][2]int64) (float64, error)     { return dmPolygonArea(pts) }
func PolygonInterior(pts [][2]int64) (int64, error)   { return dmPolygonInterior(pts) }
func PolygonCells(pts [][2]int64) (int64, error)      { return dmPolygonCells(pts) }

// MinCut, LargestClique and LongestPath are the graph expansions; see
// graph.go. adj[u] lists (v, weight) per arc u→v.
func MinCut(adj [][][2]int64) (int64, []bool, error)  { return dmMinCut(adj) }
func LargestClique(adj [][][2]int64) []int            { return dmLargestClique(adj) }
func LongestPath(adj [][][2]int64, s, t int) int64    { return dmLongestPath(adj, s, t) }
func CutEdges(adj [][][2]int64, side []bool) [][2]int { return dmCutEdges(adj, side) }
func GridAdj(rows, cols int, mask []bool, slope []int8) [][][2]int64 {
	return dmGridAdj(rows, cols, mask, slope)
}
func SlopeOf(s string) int8 { return dmSlopeOf(s) }

func MapRanges(ranges [][2]int64, rules [][]int64) ([][2]int64, error) {
	return dmMapRanges(ranges, rules)
}
func Compress(cols [][]int64, gaps bool) [][]int64 { return dmCompress(cols, gaps) }

// ComponentGroups, GroupSizes and GridLinks back Connected Components'
// Answer: Sizes and Groups; see graph.go.
func ComponentGroups(adj [][][2]int64, keep []bool) [][]int { return dmComponentGroups(adj, keep) }
func GroupSizes(groups [][]int) []int64                     { return dmGroupSizes(groups) }
func GridLinks(rows, cols int, mask []bool, diag bool) [][][2]int64 {
	return dmGridLinks(rows, cols, mask, diag)
}

// NestedFlat, NestedCmp and NestedSort read nested lists written as text; see
// nested.go.
func NestedFlat(s string) ([][2]int64, error)  { return dmNestedFlat(s) }
func NestedCmp(a, b string) (int64, error)     { return dmNestedCmp(a, b) }
func NestedSort(xs []string) ([]string, error) { return dmNestedSort(xs) }
