package main

import (
	"bytes"
	"testing"

	"domain/ir"
)

// The bar is on by default for run and for build, and --no-progress turns it
// off for each.
func TestProgressFlagDefaults(t *testing.T) {
	_, run, err := parseRunArgs([]string{"p.domain"})
	if err != nil || !run.Progress {
		t.Errorf("run: Progress = %v (err %v), want on by default", run.Progress, err)
	}
	_, run, err = parseRunArgs([]string{"p.domain", "--no-progress"})
	if err != nil || run.Progress {
		t.Errorf("run --no-progress: Progress = %v (err %v)", run.Progress, err)
	}
	_, build, err := parseBuildArgs([]string{"p.domain"})
	if err != nil || build.NoProgress {
		t.Errorf("build: NoProgress = %v (err %v), want the bar on by default", build.NoProgress, err)
	}
	_, build, err = parseBuildArgs([]string{"p.domain", "--no-progress"})
	if err != nil || !build.NoProgress {
		t.Errorf("build --no-progress: NoProgress = %v (err %v)", build.NoProgress, err)
	}
}

// Only a terminal gets a bar: a run whose stderr is anything else is left
// exactly as it was, Context and all.
func TestNoBarWithoutATerminal(t *testing.T) {
	var out, errb bytes.Buffer
	ctx := &ir.Context{Stdout: &out, Stderr: &errb}
	if rp := startRunProgress(&ir.Pipeline{}, ctx, &errb, nil); rp != nil {
		t.Fatal("a progress display started on a buffer")
	}
	if ctx.Progress != nil || ctx.Stdout != &out || ctx.Stderr != &errb {
		t.Error("the Context was changed without a display to show for it")
	}
	(*runProgress)(nil).finish() // safe on the nil a run without a bar holds
}

func TestDomainProgressEnvTurnsItOff(t *testing.T) {
	for v, off := range map[string]bool{"0": true, "off": true, "FALSE": true, "no": true, "1": false, "": false} {
		t.Setenv(progressEnv, v)
		if got := progressDisabledByEnv(); got != off {
			t.Errorf("DOMAIN_PROGRESS=%q: disabled = %v, want %v", v, got, off)
		}
	}
}
