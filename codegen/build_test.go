package codegen

import (
	"strings"
	"testing"
)

// The build inputs, pinned.
//
// Everything this repository publishes about compiled programs — the
// reproducibility claim in docs/compiler.md, the numbers in bench/, "depends
// only on the standard library" in the README — is a statement about these
// inputs. So they are asserted here literally, byte for byte, rather than
// described.
func TestBuildInputsAreUnchanged(t *testing.T) {
	if want := "module domainprog\n\ngo 1.22\n"; bareGoMod != want {
		t.Errorf("go.mod changed.\n got %q\nwant %q\n"+
			"Every published claim about compiled programs is a claim about this file.", bareGoMod, want)
	}
	args := buildArgs("/tmp/out", BuildConfig{})
	want := []string{"build", "-trimpath", "-ldflags", "-s -w", "-o", "/tmp/out", "."}
	if strings.Join(args, "\x00") != strings.Join(want, "\x00") {
		t.Errorf("build arguments changed.\n got %v\nwant %v", args, want)
	}
	env := buildEnv(BuildConfig{})
	if len(env) != 1 || env[0] != "CGO_ENABLED=0" {
		t.Errorf("build environment changed.\n got %v\nwant [CGO_ENABLED=0]", env)
	}
}
