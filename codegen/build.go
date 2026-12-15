package codegen

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// BuildConfig varies how the Go toolchain is invoked.
//
// The defaults are the contract `domain build` publishes and the one
// bench/README.md measures against: -trimpath, stripped, CGO off. They are not
// negotiable for an ordinary build, because a binary built differently is not
// comparable with the numbers this repo publishes.
//
// It exists for `domain expansion: mahoraga`, which is in the business of
// asking whether *this* program wants something else — a profile-guided
// rebuild, a newer instruction set — and can answer only by building it both
// ways and measuring. Anything it turns on is recorded in the recipe, so a
// binary never ends up faster for reasons nobody wrote down.
type BuildConfig struct {
	// Flags are appended to `go build` after the defaults, so a caller can add
	// -pgo or -gcflags without restating them.
	Flags []string

	// Env entries ("GOAMD64=v3") are appended to the environment, after
	// CGO_ENABLED=0, so a caller may also override that if it means to.
	Env []string
}

// BuildBinary compiles generated Go source into a static binary at outPath by
// writing a throwaway module and shelling out to the Go toolchain.
func BuildBinary(goSrc, outPath string) error {
	return BuildBinaryWith(goSrc, outPath, BuildConfig{})
}

// BuildBinaryWith is BuildBinary with extra toolchain flags and environment.
func BuildBinaryWith(goSrc, outPath string, cfg BuildConfig) error {
	goTool, err := exec.LookPath("go")
	if err != nil {
		return fmt.Errorf("the Go toolchain is required to build binaries: %w", err)
	}
	absOut, err := filepath.Abs(outPath)
	if err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "domain-build-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()

	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(goSrc), 0o644); err != nil {
		return err
	}
	// An emitted program depends only on the standard library, so it is
	// built as a bare module with no go.sum and nothing to fetch.
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(bareGoMod), 0o644); err != nil {
		return err
	}

	cmd := exec.Command(goTool, buildArgs(absOut, cfg)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), buildEnv(cfg)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go build failed: %w\n%s", err, out)
	}
	return nil
}

// modulePath is what an emitted program calls itself. It is not published
// anywhere and nothing imports it; it exists because a module needs a name.
const modulePath = "domainprog"

// bareGoMod is the module file every emitted program is built with, unchanged
// since the backend's first commit. Every byte of it is load bearing: see
// TestBuildInputsAreUnchanged.
const bareGoMod = "module " + modulePath + "\n\ngo 1.22\n"

// buildArgs and buildEnv are the toolchain invocation, split out so that the
// promise they carry can be tested rather than merely intended: a program is
// built with the same arguments and the same environment this backend has
// always used. See TestBuildInputsAreUnchanged.

func buildArgs(absOut string, cfg BuildConfig) []string {
	args := []string{"build", "-trimpath", "-ldflags", "-s -w"}
	args = append(args, cfg.Flags...)
	return append(args, "-o", absOut, ".")
}

func buildEnv(cfg BuildConfig) []string {
	return append([]string{"CGO_ENABLED=0"}, cfg.Env...)
}
