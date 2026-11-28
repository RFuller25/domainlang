// Command domain is the CLI for the Domain language.
//
//	domain <file.domain>                 # interpret (bare file, no other args)
//	domain run <file.domain> [flags]     # interpret, explicitly (flags allowed)
//	domain build <file.domain> [flags]   # compile, explicitly
//	domain check <file.domain>           # typecheck only, run nothing
//	domain doc <name>                    # look up a primitive or a builtin
//
// A bare program file interprets it: lex -> parse -> lower/typecheck ->
// optimize -> interpret, printing the program's Reveal output to stdout.
// `domain build` hands the optimized IR to codegen instead and produces a
// standalone optimized binary. Flags belong to a subcommand: `domain run
// prog.domain --explain` interprets with them, and a bare file takes none.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"domain/codegen"
	// The Game Dev host registers itself; see game/host.go for why a
	// blank import is what asks for it.
	_ "domain/game"
	"domain/interp"
	"domain/ir"
	"domain/mahoraga"
	"domain/optimizer"
	"domain/runner"
)

// Options controls a single run.
type Options struct {
	Explain bool
	// Opinions prints the compiler's performance warnings — costs it found
	// and could not remove itself — on stderr before running. The CLI turns
	// it on; --quiet turns it off. Callers that build Options themselves
	// (the tests, the REPL) leave it off and see nothing new.
	Opinions bool
	Optimize bool
	Release  bool // skip Binding Vows (debug-on / release-off)
	Stats    bool // report per-stage counts and timings on stderr
	Verbose  bool // with Stats: list nested (loop/channel/part) steps too
	// Record, for a Game Dev program played on a real terminal, is where the
	// session is written out as a replay script — one line per key, tick,
	// reply and frame, in the order they happened, so a session played once
	// becomes a golden test rather than something retyped by hand. It does
	// nothing for a program that replays instead of playing: nothing fires
	// the events a script exists to capture.
	Record string
	// Trace prints one line per top-level frame — a Part body's own run, for
	// a Game Dev program — to stderr as it happens: what ran, and what it
	// produced. See cmd/domain/gametrace.go.
	Trace bool
	// Watch runs the program again whenever it or a file it reads changes.
	// See cmd/domain/run_watch.go.
	Watch bool
	// Progress draws a bar for a loop that runs long, on stderr when it is a
	// terminal (cmd/domain/run_progress.go). The CLI turns it on;
	// --no-progress or DOMAIN_PROGRESS=0 turns it off. Callers that build
	// Options themselves leave it off.
	Progress bool
}

// BuildOptions controls a single build.
type BuildOptions struct {
	Explain  bool
	Opinions bool // as Options.Opinions
	Optimize bool
	Release  bool   // compile Binding Vows out of the binary
	Out      string // binary output path; "" derives it from the source name
	EmitGo   string // also write the generated Go source here ("-" for stdout)
	Run      bool   // build, run with the current stdin, then clean up
	// NoProgress compiles the binary without its progress bar for long
	// loops (codegen.Options.NoProgress). The bar is on by default.
	NoProgress bool

	// Recipe rebuilds with the configuration `domain expansion: mahoraga`
	// recorded — its pass schedule and toolchain flags — rather than the
	// defaults. It is what makes a tuning durable: the recipe lives beside the
	// program, in a diff, and this is how it gets applied.
	Recipe string
}

// exitError carries a child process's exit code out of Build --run. The child
// already wrote its own error to stderr, so main exits with the code without
// printing a second message.
type exitError struct{ code int }

func (e *exitError) Error() string { return fmt.Sprintf("exit code %d", e.code) }

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "run":
		path, opts, err := parseRunArgs(os.Args[2:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "domain: %v\n", err)
			os.Exit(2)
		}
		if opts.Watch {
			os.Exit(RunWatch(path, withoutWatchFlag(os.Args[2:], path), os.Stdin, os.Stdout, os.Stderr))
		}
		err = Execute(path, opts, os.Stdin, os.Stdout, os.Stderr)
		// The interpreter half of the allocation-measurement protocol. It
		// covers the whole process — front end included — which is the right
		// scope, because the wall time a measured run reports covers it too.
		// A no-op unless DOMAIN_ALLOC_REPORT is set, which only the
		// measurement commands ever do.
		runner.WriteReport()
		if err != nil {
			fmt.Fprintf(os.Stderr, "domain: %v\n", err)
			os.Exit(1)
		}
	case "build":
		path, opts, err := parseBuildArgs(os.Args[2:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "domain: %v\n", err)
			os.Exit(2)
		}
		if err := Build(path, opts, os.Stdin, os.Stdout, os.Stderr); err != nil {
			exitBuildErr(err)
		}
	case "check":
		path, err := parseCheckArgs(os.Args[2:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "domain: %v\n", err)
			os.Exit(2)
		}
		if err := Check(path, os.Stdout, os.Stderr); err != nil {
			fmt.Fprintf(os.Stderr, "domain: %v\n", err)
			os.Exit(1)
		}
	case "fmt":
		paths, opts, err := parseFmtArgs(os.Args[2:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "domain: %v\n", err)
			os.Exit(2)
		}
		os.Exit(Fmt(paths, opts, os.Stdin, os.Stdout, os.Stderr))
	case "tidy":
		paths, opts, err := parseTidyArgs(os.Args[2:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "domain: %v\n", err)
			os.Exit(2)
		}
		os.Exit(Tidy(paths, opts, os.Stdin, os.Stdout, os.Stderr))
	case "doc":
		query, opts, err := parseDocArgs(os.Args[2:])
		if err != nil {
			fmt.Fprintf(os.Stderr, "domain: %v\n", err)
			os.Exit(2)
		}
		os.Exit(Doc(query, opts, os.Stdout, os.Stderr))
	case "repl":
		os.Exit(Repl(os.Stdin, os.Stdout))
	case "lsp":
		os.Exit(Lsp(os.Stdin, os.Stdout, os.Stderr))
	case "-h", "--help", "help":
		usage(os.Stdout)
	default:
		// `domain expansion: <command>` — the diagnostics/lint/fix/optimize
		// family — is detected before the run/build fallback.
		if cmd, rest, ok := expansionInvocation(os.Args[1:]); ok {
			os.Exit(Expansion(cmd, rest, os.Stdin, os.Stdout, os.Stderr))
		}
		// No subcommand: a bare program file interprets it, and that is the
		// only thing a subcommand-less invocation means. Anything more has to
		// say what it wants — `run` to pass flags, `build` to compile — so an
		// extra argument can never silently change which backend runs.
		args := os.Args[1:]
		if strings.HasPrefix(args[0], "-") {
			fmt.Fprintf(os.Stderr, "domain: unknown flag %q\n", args[0])
			usage(os.Stderr)
			os.Exit(2)
		}
		if !isImplicitRun(args) {
			fmt.Fprintf(os.Stderr, "domain: unexpected argument after %q — "+
				"use `domain run %s [flags]` to interpret with flags, or `domain build %s [flags]` to compile\n",
				args[0], args[0], args[0])
			os.Exit(2)
		}
		err := Execute(args[0], Options{Optimize: true, Opinions: true, Progress: true}, os.Stdin, os.Stdout, os.Stderr)
		runner.WriteReport()
		if err != nil {
			fmt.Fprintf(os.Stderr, "domain: %v\n", err)
			os.Exit(1)
		}
	}
}

// exitBuildErr maps a Build failure to a process exit. A child exit from
// --run propagates its code silently (the program already reported itself on
// stderr); everything else gets the usual "domain: ..." line and code 1.
func exitBuildErr(err error) {
	var xe *exitError
	if errors.As(err, &xe) {
		os.Exit(xe.code)
	}
	fmt.Fprintf(os.Stderr, "domain: %v\n", err)
	os.Exit(1)
}

// isImplicitRun reports whether a subcommand-less invocation is the one form
// that exists: exactly one argument, and it is a program path rather than a
// flag. Anything more is a usage error that names `run` and `build`.
func isImplicitRun(args []string) bool {
	return len(args) == 1 && !strings.HasPrefix(args[0], "-")
}

func usage(w io.Writer) {
	fmt.Fprint(w, domainBanner(isColorTerminal(w)))
	fmt.Fprint(w, `Domain — describe what, let the compiler choose how.

Usage:
  domain <file.domain>                interpret the program (bare file, no other args)
  domain run <file.domain> [flags]    interpret, explicitly (accepts the shared flags)
  domain build <file.domain> [flags]  compile to a standalone binary
  domain check <file.domain>          typecheck only: report the first error, run nothing
  domain fmt <file.domain>... [-w]    canonical whitespace (-w in place, --check for CI)
  domain tidy <file.domain>... [-w]   the editor's save-time rewrites, checked (-w in place, --check for CI)
  domain doc <name>                   look up a primitive or a builtin: signature, summary, example
  domain repl                         interactive pipeline builder (replay-on-each-line)
  domain lsp                          language server over stdio (diagnostics, hover, defs, fixes)
  domain help | -h | --help           show this help

Expansion commands (the diagnostics engine):
  domain expansion: lint <file>             errors with fix suggestions, style warnings, performance hints (read-only)
  domain expansion: fix <file>              apply unambiguous fixes in place (original kept as .bak)
  domain expansion: optimize <file>         optimization report; rewrites the source where possible (.bak)
  domain expansion: visualize <file>        step through a run and watch the data change shape
  domain expansion: explain <file>          what each line does, in plain English, and what the optimizer made of it
  domain expansion: oracle <file>           check that both backends agree, optimized and not; says which half is wrong
  domain expansion: bench <file>            time and measure interpret/compile x naive/optimized
  domain expansion: mahoraga <f> <in> <exp>    adapt one program to one input; writes a binary and a recipe
  domain expansion: year of fortune <year>     scaffold d/i/o/a/.domain files for every AoC day of a year (--dir PATH)
  domain expansion: development [file]      write a program in a terminal editor that knows the language
  domain expansion: documentation [-p PORT] serve the browsable docs website locally (default port 4444)
  domain expansion: vscode [--dir PATH]     install the VS Code extension carried inside this binary

Shared flags (run and build):
  --explain      print the algorithm substitutions the optimizer made
  --quiet        hide the compiler's performance warnings (costs it found
                 and could not remove itself; printed to stderr by default)
  --no-optimize  use the naive pipeline (skip the optimizer)
  --release      shed Binding Vows: run skips them, build compiles them out
  --no-progress  no progress bar for long loops: run draws none, build leaves
                 it out of the binary (DOMAIN_PROGRESS=0 turns it off for all)

Run flags:
  --stats          per-stage counts and timings on stderr (interpreter only)
  --verbose        with --stats, also list nested loop/channel/part steps
  --record PATH    playing a Game Dev program, write the session as a replay
                    script — one line per key, tick, reply and frame, in the
                    order they happened. Does nothing for a program that
                    replays instead of playing.
  --watch, -w      run again whenever the program or a file it reads changes;
                    a run still going when a change lands is stopped. Piped
                    input is replayed to every run. Not combinable with --record.
  --trace          one line per Part body run, to stderr, as a Game Dev
                    program replays: what ran and what it produced. Not
                    combinable with --stats (one tracer per run).

Build flags:
  -o <binary>    where to write the compiled binary (default: source name without .domain)
  --emit-go <f>  also write the generated Go source ("-" for stdout)
  --recipe <f>   rebuild with a mahoraga recipe's pass schedule and build flags
  --run          run the binary immediately with the current stdin; without -o
                 it is built to a temp path and cleaned up afterwards

Mahoraga flags (domain expansion: mahoraga <file.domain> <input> <expected>):
  --runs <n>     measurement runs for the baseline and every confirmation
                 (default 10); raise it on a noisy machine
  --screen-runs <n>  cheaper first measurement per candidate (default 3)
  --min-effect <f>   the improvement worth recording, as a fraction (default 0.02)
  --turns <n>    stop after n of the eight turns of the wheel
  --tier general|guarded|pinned   how far an adaptation may commit (default pinned)
  --seed <n>     make the search reproducible
  --timeout <d>  per-run deadline for each measured run, e.g. 30s (default 60s)
  -o <binary>    the adapted binary (default <stem>-adapted)
  --recipe <f>   the recipe (default <stem>.mahoraga.json)
  --replay <f>   rebuild from a recipe instead of searching, re-verifying the output
  --verify <f> [input]   check a recipe's contract against an input, without building
  -q, --quiet    the verdict only, with no per-candidate progress
  --plain        one line per candidate, unstyled (no wheel)
  --json         write the recipe to stdout instead of a report

Examples:
  domain day1.domain < input.txt      interpret day1.domain
  domain build day1.domain -o day1    compile to ./day1
  domain run day1.domain --explain    interpret, showing optimizer rewrites
  domain expansion: mahoraga day1.domain input.txt want.txt --runs 20 --quiet
`)
}

func parseRunArgs(args []string) (string, Options, error) {
	opts := Options{Optimize: true, Opinions: true, Progress: true}
	var path string
	f := newFlagSet("", onePath(&path, "unexpected extra argument %q"))
	f.bool("--no-progress", &opts.Progress, false)
	f.bool("--quiet", &opts.Opinions, false)
	f.bool("--explain", &opts.Explain, true)
	f.bool("--no-optimize", &opts.Optimize, false)
	f.bool("--release", &opts.Release, true)
	f.bool("--stats", &opts.Stats, true)
	f.bool("--verbose", &opts.Verbose, true)
	f.bool("--trace", &opts.Trace, true)
	f.bool("-w --watch", &opts.Watch, true)
	f.str("--record", "%s requires a path", &opts.Record)
	if err := f.parse(args); err != nil {
		return "", opts, err
	}
	if path == "" {
		return "", opts, fmt.Errorf("missing <file.domain>")
	}
	if opts.Watch && opts.Record != "" {
		return "", opts, fmt.Errorf("--watch and --record cannot be combined: " +
			"a recording is one played session, and --watch runs the program again and again")
	}
	return path, opts, nil
}

// withoutWatchFlag is a run's arguments as each watched run should receive
// them: the flags only, with --watch itself and the program path removed.
func withoutWatchFlag(args []string, path string) []string {
	var out []string
	for _, a := range args {
		if a == "--watch" || a == "-w" || a == path {
			continue
		}
		out = append(out, a)
	}
	return out
}

// parseCheckArgs accepts exactly one program path; check has no flags — it
// always runs the full static front end and nothing else.
func parseCheckArgs(args []string) (string, error) {
	var path string
	if err := newFlagSet("check takes no flags (got %q)", onePath(&path, "unexpected extra argument %q")).parse(args); err != nil {
		return "", err
	}
	if path == "" {
		return "", fmt.Errorf("missing <file.domain>")
	}
	return path, nil
}

// Check runs the static front end only — read, lex, parse, resolve (which is
// where Domain typechecks) — and reports the first positioned error without
// executing anything. Success prints "<path>: ok".
func Check(path string, stdout, stderr io.Writer) error {
	if _, err := loadPipeline(path, false, false, stderr); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%s: ok\n", path)
	return nil
}

func parseBuildArgs(args []string) (string, BuildOptions, error) {
	opts := BuildOptions{Optimize: true, Opinions: true}
	var path string
	f := newFlagSet("", onePath(&path, "unexpected extra argument %q"))
	f.bool("--quiet", &opts.Opinions, false)
	f.bool("--explain", &opts.Explain, true)
	f.bool("--no-optimize", &opts.Optimize, false)
	f.bool("--release", &opts.Release, true)
	f.bool("--run", &opts.Run, true)
	f.bool("--no-progress", &opts.NoProgress, true)
	f.str("-o --output", "%s requires a path", &opts.Out)
	f.str("--emit-go", "%s requires a path", &opts.EmitGo)
	f.str("--recipe", "%s requires a path", &opts.Recipe)
	if err := f.parse(args); err != nil {
		return "", opts, err
	}
	if path == "" {
		return "", opts, fmt.Errorf("missing <file.domain>")
	}
	return path, opts, nil
}

// loadPipeline is the shared front end: read, lex, parse, resolve, optimize.
// Rewrite explanations go to stderr when explain is set.
func loadPipeline(path string, optimize, explain bool, stderr io.Writer) (*ir.Pipeline, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	pipe, err := runner.Resolve(path, src)
	if err != nil {
		return nil, err
	}
	rewrites := optimizer.Optimize(pipe, optimize)
	if explain {
		if len(rewrites) == 0 {
			fmt.Fprintln(stderr, "[explain] no optimizations applied.")
		}
		for _, r := range rewrites {
			fmt.Fprintf(stderr, "[explain] %s\n", r.Message)
		}
	}
	return pipe, nil
}

// Execute runs a Domain program end to end. It is the single code path shared
// by the CLI and the end-to-end tests.
func Execute(path string, opts Options, stdin io.Reader, stdout, stderr io.Writer) error {
	pipe, err := loadPipeline(path, opts.Optimize, opts.Explain, stderr)
	if err != nil {
		return err
	}
	if opts.Opinions && opts.Optimize {
		printOpinions(path, stderr)
	}

	ctx := &ir.Context{
		Stdin:   stdin,
		Stdout:  stdout,
		Stderr:  os.Stderr,
		BaseDir: filepath.Dir(path),
		Release: opts.Release,
	}
	// --record writes one replay-script line per call — a Game Dev host's
	// only use of ctx.Record. Buffered and flushed on every write rather than
	// closed once at the end, so a session that panics or is killed still
	// leaves however much it recorded on disk instead of an empty file.
	if opts.Record != "" {
		f, err := os.Create(opts.Record)
		if err != nil {
			return fmt.Errorf("--record: %w", err)
		}
		defer f.Close()
		w := bufio.NewWriter(f)
		defer w.Flush()
		ctx.Record = func(line string) {
			fmt.Fprintln(w, line)
			w.Flush()
		}
	}
	// --stats installs the aggregating tracer. Without it ctx.Trace stays nil
	// and every evaluation site is one nil check away from what it always was.
	var stats *interp.Stats
	if opts.Stats {
		stats = interp.NewStats()
		ctx.Trace = stats
	}
	// --trace installs the other Tracer this run can carry — see
	// cmd/domain/gametrace.go. There is only one ctx.Trace, so the two are
	// mutually exclusive rather than one silently overwriting the other.
	if opts.Trace {
		if opts.Stats {
			return fmt.Errorf("--trace and --stats cannot be combined: " +
				"--stats measures every stage, --trace watches a game's Parts, and a run carries one tracer")
		}
		ctx.Trace = &gameTracer{w: stderr}
	}
	// The progress bar for long loops. --stats prints its table afterwards
	// and --trace prints as it goes, so a bar would only get in their way.
	var bar *runProgress
	if opts.Progress && !opts.Stats && !opts.Trace {
		bar = startRunProgress(pipe, ctx, stderr, func() {
			// Ctrl+C while the bar is up: Bubble Tea has put the terminal
			// back, and the run ends the way it would have without a bar.
			os.Exit(130)
		})
	}
	_, runErr := interp.RunScoped(pipe, ctx)
	bar.finish()
	// Report even on failure: the stage that failed is usually the interesting
	// one, and the table shows how far the program got.
	if stats != nil {
		stats.Report(stderr, opts.Verbose)
	}
	return runErr
}

// Build compiles a Domain program to a standalone optimized Go binary. The
// generated source can additionally be written out with --emit-go (to stdout
// when the path is "-"). With Run set the binary is executed immediately with
// the given stdin/stdout/stderr — and when no -o was given it is built to a
// temp path and cleaned up afterwards, so `domain build --run prog.domain <
// input` is a one-shot compile-and-run. A nonzero child exit comes back as an
// *exitError carrying the child's code.
func Build(path string, opts BuildOptions, stdin io.Reader, stdout, stderr io.Writer) error {
	build := codegen.BuildConfig{}
	var tuning codegen.Tuning
	pipe, err := loadPipeline(path, opts.Optimize, opts.Explain, stderr)
	if err != nil {
		return err
	}
	if opts.Opinions && opts.Optimize {
		printOpinions(path, stderr)
	}
	if opts.Recipe != "" {
		if pipe, build, tuning, err = applyRecipe(path, opts, stderr); err != nil {
			return err
		}
	}

	// A recipe is a binary mahoraga measured, and it measured one without a
	// progress bar: rebuilding it with one would be building something else.
	progress := !opts.NoProgress && opts.Recipe == ""
	goSrc, err := codegen.EmitProgram(pipe, codegen.Options{Release: opts.Release, Tuning: tuning, Progress: progress})
	if err != nil {
		return err
	}

	if opts.EmitGo != "" {
		// What is written out says what it needs to build. `domain build`
		// writes the module into a throwaway directory nobody sees, so the
		// emitted source has to carry it or it is a file that will not build.
		emitted, err := codegen.WithModuleHeader(goSrc)
		if err != nil {
			return err
		}
		if opts.EmitGo == "-" {
			fmt.Fprint(stdout, emitted)
		} else if err := os.WriteFile(opts.EmitGo, []byte(emitted), 0o644); err != nil {
			return err
		}
	}

	out := opts.Out
	if out == "" {
		if opts.Run {
			dir, err := os.MkdirTemp("", "domain-run-")
			if err != nil {
				return err
			}
			defer func() { _ = os.RemoveAll(dir) }()
			out = filepath.Join(dir, defaultBinaryName(path))
		} else {
			out = defaultBinaryName(path)
		}
	}
	if err := codegen.BuildBinaryWith(goSrc, out, build); err != nil {
		return err
	}
	if !opts.Run {
		return nil
	}

	cmd := exec.Command(out)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return &exitError{code: ee.ExitCode()}
		}
		return err
	}
	return nil
}

// applyRecipe rebuilds with a mahoraga recipe's pass schedule and toolchain
// flags.
//
// It refuses a recipe carrying anything but general-tier adaptations. Those
// hold for any input; a guarded or pinned one was verified against a
// particular input, and `domain build` has no input to verify against — it
// takes a program and nothing else. Applying such a recipe here would produce
// a binary bound to a contract nobody checked, which is exactly the failure the
// design exists to prevent. `domain expansion: mahoraga --replay` is the path
// that has the input and does the checking.
//
// A guarded adaptation is refused here as well as a pinned one, and that is
// not the same claim `Verify` makes. Verify asks "is this binary still
// correct", where a guarded adaptation's fallback answers yes. This asks "may
// I build a tuning nobody has checked against any input at all" — and a
// capacity measured from an input this command cannot see is a number with no
// provenance, whatever its fallback.
func applyRecipe(path string, opts BuildOptions, stderr io.Writer) (*ir.Pipeline, codegen.BuildConfig, codegen.Tuning, error) {
	r, err := mahoraga.ReadRecipe(opts.Recipe)
	if err != nil {
		return nil, codegen.BuildConfig{}, codegen.Tuning{}, err
	}
	for _, a := range r.Kept() {
		if a.Tier != "general" {
			return nil, codegen.BuildConfig{}, codegen.Tuning{}, fmt.Errorf(
				"%s carries a %s-tier adaptation (turn %d, %q) that was verified against a "+
					"particular input, and `domain build` has none to check it against.\n"+
					"Use: domain expansion: mahoraga --replay %s",
				opts.Recipe, a.Tier, a.Turn, a.ID, opts.Recipe)
		}
	}
	c := r.Candidate()
	pipe, err := runner.LoadPipelineSchedule(path, c.Schedule)
	if err != nil {
		return nil, codegen.BuildConfig{}, codegen.Tuning{}, err
	}
	if opts.Explain {
		fmt.Fprintf(stderr, "[recipe] %s: %d adaptation(s) from %s\n",
			opts.Recipe, len(r.Kept()), r.AdaptedAt.Format("2006-01-02"))
		for _, a := range r.Kept() {
			fmt.Fprintf(stderr, "[recipe] turn %d: %s (%.1f%% faster when measured)\n",
				a.Turn, a.ID, a.EffectPct)
		}
	}
	return pipe, c.Build, c.Tuning, nil
}

// defaultBinaryName derives the output binary path from the program path:
// testdata/day1.domain -> day1 (in the current directory). A source without
// the .domain extension gets a .bin suffix so the build can never overwrite
// the program itself.
func defaultBinaryName(path string) string {
	base := filepath.Base(path)
	if name := strings.TrimSuffix(base, ".domain"); name != base && name != "" {
		return name
	}
	return base + ".bin"
}
