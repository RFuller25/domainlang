package codegen

import (
	"fmt"
	"strings"

	"domain/builtins"
	"domain/ir"
)

// Emitters for builtins/space.go.

const declVecDist = `func dmVecDist(x, y []int64, sq bool) int64 {
	if len(x) != len(y) {
		dmFail("the points have %d and %d coordinates", len(x), len(y))
	}
	var s int64
	for i := range x {
		d := x[i] - y[i]
		if sq {
			s += d * d
		} else if d < 0 {
			s -= d
		} else {
			s += d
		}
	}
	return s
}`

const declMD5 = `func dmMD5(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}`

func init() {
	for name, sq := range map[string]bool{"sqdist": true, "taxicab": false} {
		builtins.SetEmit(name, func(e builtins.Emitter, a []string, types []*ir.Type) (string, *ir.Type, error) {
			e.Helper("dmFail", declFail, "fmt", "os")
			e.Helper("dmVecDist", declVecDist)
			_, size := builtins.IntVector(types[0])
			if size == 0 {
				return fmt.Sprintf("dmVecDist(%s, %s, %t)", a[0], a[1], sq), ir.Int(), nil
			}
			// A tuple's fields become a slice, each side evaluated once.
			fields := func(v string) string {
				fs := make([]string, size)
				for i := range fs {
					fs[i] = fmt.Sprintf("%s.f%d", v, i)
				}
				return "[]int64{" + strings.Join(fs, ", ") + "}"
			}
			return fmt.Sprintf("func() int64 { x, y := %s, %s; return dmVecDist(%s, %s, %t) }()",
				a[0], a[1], fields("x"), fields("y"), sq), ir.Int(), nil
		})
	}
	builtins.SetEmit("md5", func(e builtins.Emitter, a []string, _ []*ir.Type) (string, *ir.Type, error) {
		e.Helper("dmMD5", declMD5, "crypto/md5", "encoding/hex")
		return "dmMD5(" + a[0] + ")", ir.Text(), nil
	})
}
