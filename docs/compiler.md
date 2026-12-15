# The Go compiler backend

`domain build prog.domain -o prog` turns a Domain program into a standalone
native binary. The binary prints exactly what `domain run` prints for the same
input; it is simply faster.

**What you need to know to use it:**

- Building needs the Go toolchain installed. Running the binary needs nothing.
- A compiled binary looks for a `Cursed Energy:` file relative to the
  directory you run it from; the interpreter looks relative to the program
  file. See [the two differences](#documented-semantic-deltas).
- `domain build prog.domain --emit-go -` shows the Go that was generated.

The rest of this page describes how the compiler works, for readers who want
to know what their program becomes.

## How it works

`domain build` takes the program **after optimization** — the same pipeline
the interpreter runs — and hands it to the `codegen` package, which emits one
fully typed Go `main.go` and runs `go build -trimpath -ldflags "-s -w"` on it
(CGO disabled).

**How self-contained the result is depends on the program's
[Innate Domain](scopes.md).** An `Advent of Code` program — which is every
program written without a scope line — compiles to a
static binary under 2 MB, standard library only, needing nothing at
runtime and nothing at build time but the Go toolchain.

A `Game Dev` program is the exception. It paints a
terminal, and the terminal half of this repository is Bubble Tea, so its
binary is around 7.5 MB and its **build** needs the modules — not the network:
`domain build` writes a `go.mod` and the repository's own `go.sum` beside the
generated source, and the versions come from a file generated from this
repository's go.mod (`codegen/deps_data.go`, drift-tested). An emitted
program can therefore never ask for a version the compiler that emitted it
was not built against. At *run* time the binary is still self-contained.

`--emit-go` says so in the file: a game's generated source carries the module
requirements as a header comment, since `domain build` writes the module into
a throwaway directory the caller never sees.

The [progress bar for long loops](cli.md#progress-bars-for-long-loops) does not
change any of this. `domain build` compiles it into every binary with a loop
unless given `--no-progress`, and it is drawn with the standard library alone,
so an `Advent of Code` binary is still built from a bare `go.mod`. Its cost in
the binary is one comparison of two locals per lap. Every so often the loop
checks whether the bar wants a reading, about every two milliseconds at its
measured rate, and a binary whose stderr is not a terminal never draws anything.
The codegen API leaves the bar off (`codegen.Options.Progress`), so the golden
sources and the bench builds are what they were.

A [foreign block](ref-expansions.md#foreign-block--t---text-or-a-declared-in---out) is the other
qualification, and it is about run time rather than build time. Its source is
embedded as a string constant and run as a subprocess exactly as the
interpreter runs it, so a binary containing one needs that language's runtime
— `python3`, the Go toolchain, `rask`, `crust`, `weave` — on the machine it
runs on.

Everything else about a binary is the same whatever its scope, including the
guarantee of identical output: the compiled program's stdout matches the interpreter's byte
for byte, in both optimizer modes. For a game that means its **frames**: a
replayed game writes a deterministic sequence of them to stdout, and
`codegen/game_test.go` diffs those against the interpreter's for six anchor
programs chosen to reach the render tree, the clock, the seeded stream, the
event table, both JSON directions and the asynchronous exchange.

Because algorithm selection already happened in the optimizer, a compiled
program contains the quickselect and the hash-set scan, not the requested
quicksort or pair loop — the thesis survives compilation intact.

## What the generated code looks like

- **Unboxed values everywhere.** `Int`→`int64`, `Text`→`string`,
  `List<T>`→`[]T`, Records→generated structs (`type R1 struct { a, b int64 }`),
  Tuples→positional structs, `Grid<T>`→a generic `dmGrid[T]`
  (row-major cells + dims), Maps/Sets→**insertion-ordered** generics
  `dmMap[K,V]` / `dmSet[T]` (a Go map paired with an order slice) so rendered
  output matches the interpreter byte-for-byte, `Sparse<T>`→a generic
  `dmSparse[T]` (set-cells map + default + bounds, iterated in the
  interpreter's sorted row-major order). No `[]any`, no interfaces.
- **Lambdas are inlined.** A `Using:` lambda compiles to a plain Go
  expression inside the loop that consumes it — Day 4's predicate becomes a
  bare `if (r.a <= r.c && r.b >= r.d) || ...`. No closures, no per-element
  evaluator walks. Division routes through a guarded helper so `/ 0` stays a
  clean error instead of a Go panic.
- **Pipeline bodies become functions.** A `Using:` written as an
  [indented pipeline](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive)
  is emitted once as a top-level `func dmBlockN(...)`, and the expression that
  stands in for the lambda body is a call to it:

  ```go
  func dmBlock7(bv8 []int64) bool {
      var v9 int64
      for _, x10 := range bv8 { v9 += x10 }
      return v9 > 15
  }
  ```

  A body is statements, and the emitters that compile a lambda want an
  *expression* — most build it before opening the loop it goes inside, so
  emitting the statements there would land them in the wrong scope. A function
  gives every one of those sites something it already handles. Enclosing `For`
  loop variables are locals of `main`, so they are passed in as extra
  parameters rather than referenced freely. The cost is a call per invocation,
  which Go largely inlines back.

  The bindings in scope travel the same way, by value — except the ones the
  body [writes to with `:=`](expressions.md#updating-a-local--), which travel
  as a `*T` instead. That pointer is the Go analogue of the interpreter's one
  shared binding stack: a write inside the body reaches the caller's variable,
  so the next element and the next lap see it in both backends. Only the
  written bindings pay for it (an address taken is an escape). A body nested
  inside another passes the same pointer straight down.
- **Updates are sequenced explicitly.** Go orders the *function calls* in an
  expression left to right but says nothing about when a bare variable is read
  relative to them, while Domain's expression layer is strictly left to right.
  So when an operand or argument contains a `:=`, each sibling is wrapped in
  `func() T { return … }()` — a call, and therefore ordered — which is what
  makes `n + (n := x) + n` mean the same thing in both backends. Nothing is
  wrapped in a program that never writes.
- **Elementwise chains compile to one loop.** A source (a list in hand, a
  `Split` by a literal separator, or a `Range`), any run of stages — `Map Each`,
  `Filter`, `Convert To Integers` / `Floats`, `Split Each` by a literal,
  `Convert Each List to Integers`, `Match Pattern` over lines — and a sink
  (`Sum`, `Count`, `Count Matching`, `Sum By`, `Product By`, `Max`, `Min`,
  `Product`, `Any`, `All`, `Fold`, `Count By`, `Group By`, the optimizer's
  `CountDistinct` and `Group Reduce`, a literal `Join`, or the surviving
  elements) become a single loop in which each element passes through every
  stage before the next is read — no stage's output list is built. A `Range` at
  the head is then a counting loop and never a list at all, and `Any`/`All`
  leave the loop at the element that decides them (which skips stage
  evaluations, so they are sinks only when no stage in the run can fail). A
  `Fold` is a sink when its lambda is pure and its seed is a literal or a
  measured lambda that does not read the list (in the fused loop there is no
  list to read) and cannot fail (it runs before the first element rather than
  after the last stage):

  ```go
  var b3 strings.Builder
  b3.Grow(len(v1))
  for { … line5 := … ; b3.WriteString(strings.ToUpper(line5)); b3.WriteString("!") … }
  ```

  Running stages element by element instead of list by list is only
  invisible when nothing can tell the difference, so a chain is fused only
  while every lambda in it is pure (no `:=`, no global something writes, no
  randomness) and at most one stage can fail. With two fallible stages, stage
  two could fail on element one before stage one fails on element five, and
  the binary would report a different error than the interpreter; with one,
  the first failure is the same element's either way. A `Join` builds its
  answer in memory rather than writing to stdout as it goes, for the same
  reason: a failing stage must stop the program before anything is printed,
  as it does unfused. Named multi-stage shapes that need more than this (a
  parse fused into a keyed extremum, say) keep their own lowerings, which are
  tried first.
- **Match Pattern compiles to scanners.** A template whose holes are all
  ints (with literal separators a greedy scan provably cannot mis-split)
  becomes a hand-rolled string scanner — no regexp at runtime. Word/text
  holes fall back to one precompiled package-level regexp with the
  interpreter's exact lowering.
- **Combinations unroll.** `All Pairs` / `Combinations k` emit k nested
  loops at generation time, with the predicate inlined.
- **Loops thread one variable.** `Simple Domain` bodies are emitted once
  inside a Go loop; Fixed Point convergence uses generated structural
  equality functions (`dmEqN`), the same machinery that backs composite `=`
  in lambdas.
- **Imports vanish.** `Inherited Technique` libraries are loaded and their
  Shikigami inlined before codegen runs, so an imported operation gets every
  optimizer rewrite a local one would and the emitted program contains no
  trace of the library. Libraries are needed at **build** time only; the
  binary stays self-contained.
- **Part labels are compile-time constants.** A `Part` block's body is
  emitted inline and its label is baked straight into the print
  (`fmt.Println(dmLabel("1", …))`), so a compiled binary carries no label
  variable and no runtime branch for it. The interpreter *must* carry the
  label on `ir.Context`, because the `Emit` node inside a Part body is
  reached through the Part's own `Eval` closure and there is no node to
  rewrite — this is one of the few places where the compiler can specialize
  something the interpreter has to keep dynamic. The one runtime decision
  that remains in both backends is whether the rendered value is multi-line
  (`dmLabel` mirrors `ir.LabelledOutput` exactly), since `Text` and every
  composite can contain a newline.
- **Expression builtins** lower to direct Go (`length` → `int64(len(x))`)
  or tiny generic `dm*` helpers emitted on demand.
- **Release mode** (`--release`) simply never emits vow nodes — zero
  assertion cost in the binary, including vows nested in Channel or loop
  bodies.

Inspect the output for any program with `domain build prog.domain
--emit-go -`; it is gofmt-formatted and deterministic (identical source for
identical input programs).

## Correctness: the interpreter is the oracle

The compiler's test suite front-ends every anchor program in `testdata/`
(including the full Day 5 crate simulation and Day 8 visibility solves)
plus a battery of inline edge programs — 40+ programs covering every
primitive, both Match Pattern paths, collection rendering, loops, channels,
tuples, composite equality, the builtins, conditionals, and release mode —
and for each one, in **both** optimizer modes: runs the interpreter,
compiles and runs the binary, and requires **byte-identical stdout**.

On top of the fixed programs, **differential property testing**
(`TestDifferentialRandomPipelines`) generates seeded random pipelines over
the compiled surface — Map/Filter/Sort/Top-K/Unique/Reverse chains over
random integer lists, and Transpose/Map Cells/Dijkstra chains over random
digit grids — and holds interpreter/binary stdout equal for every one, in
both optimizer modes. Seeds are fixed, so failures reproduce and CI is
deterministic.

Emission is also checked to be deterministic, a golden snapshot of the
Day 1 anchor's generated source catches accidental codegen churn in review
(re-bless with `go test ./codegen -run TestEmittedSourceGolden -update`),
and a synthetic unknown primitive proves that a primitive with no codegen
case is refused with a clear error.

## Performance

Measured on synthetic large inputs (identical answers throughout):

- ~2× vs the interpreter on split-heavy work (AoC 2022 Day 1 shape, 200k
  groups).
- ~7× on Match Pattern-heavy work (AoC 2022 Day 4 shape, 1M lines:
  1.47s → 0.22s) — the regexp+evaluator per line becomes an inlined scanner
  and comparison.

These are `go test -bench` guards (`codegen/bench_test.go`):
`BenchmarkSplitHeavy*` and `BenchmarkMatchPattern*` run interpreter vs
compiled binary over the same generated large inputs — the compiled numbers
include process startup, which is what a user actually pays. Run them with
`go test ./codegen -bench . -run XXX`.

Beating the interpreter is the easy half. The other half — **is the emitted
Go as fast as Go you would have written?** — is
[`bench/`](../bench/README.md): forty-four Domain programs, each with a
hand-written Go counterpart answering the same question about the same
input, built with the same flags and required to print the same bytes.
All of them are required to be inside 2× of the hand-written program, and
most are faster than it. `bench/README.md` carries the table and the
methodology.

```sh
go test ./bench                                          # the two must agree
DOMAIN_BENCH=1 go test ./bench -run TestSpeedRatio -v    # the 2× gate
```

## Globals compile to package-level variables

A [`Cursed Object`](language.md#cursed-object--globals) slot becomes a
package-level Go variable of the concrete type its declaration fixed:

```go
var dmGlobal0 int64
```

Package level rather than a local in `main` is required, not stylistic. A
`Using:` written as an indented pipeline compiles to a top-level function —
which is the same structural fact that makes a `From:` channel impossible
there, since a channel's local is not in scope in a function of its own. A
package-level variable is in scope in every function this backend emits, so a
global works in exactly the place a channel cannot, and a write from inside a
compiled body needs no pointer threading.

A `Part` saves the globals declared above it into locals on entry and restores
them on exit, which is the compiled half of the isolation the interpreter gets
from snapshotting its slot array.

One honest note on speed. Tuples already lower to Go structs of concrete
fields, which the Go compiler keeps in registers across a loop; a package-level
variable is globally visible and so must be a real load and store. So in
*compiled* code a global is not free: on a 500 000-lap generator loop, writing
the state as a global measures about **15% slower** than threading it through a
tuple, repeatably across runs.

Interpreted, the same pair goes the other way and by much more — roughly
**2.8× faster** with globals — because that is where the tuple really is
allocated every lap. `domain run` is the default and `domain build` is the
opt-in, so that is the trade the feature makes.

## Documented semantic deltas

Success output is byte-identical to the interpreter; two deliberate
differences remain:

1. **Input path resolution.** Interpreting resolves a relative
   `Cursed Energy:` target against the program file's directory; a compiled
   binary resolves it against the **working directory**, like every other
   command-line tool (it does not know where the source lived). Both fall back
   to stdin when the file is missing. `domain build --run`
   inherits the caller's working directory, so its resolution matches a
   plain `./binary` invocation.
2. **Error wording.** Runtime failures abort with exit 1 and a
   `domain: ...` message in both backends, but the exact message text can
   differ: the interpreter's errors carry the source position of the stage
   that failed and name the primitive, and a compiled binary — which does not
   have the source — carries neither. The *diagnosis* is the same one: an int
   capture too large for int64 reports `captured "…" is not a valid integer`
   from both backends, in every `Match Pattern` mode, and only the `3:1:` in
   front and the `(in Match Pattern)` behind it are the interpreter's.

## Limits

- **Every program the interpreter runs, the compiler compiles.** The oracle
  testing [above](#correctness-the-interpreter-is-the-oracle) enforces it: a
  program the two disagree about fails the suite, whether the compiler refuses
  it or the binary prints something else.
- `While` / `Iterate Until Fixed Point` / `Unfold` stop after **1,000,000,000**
  iterations in a compiled binary, exactly as in the interpreter. In a binary
  the ceiling is a build-time constant.
- A primitive with no codegen case fails `domain build` with a positioned
  error naming it and pointing back at `domain run`.

## The AoC toolbox compiles

The full AoC toolbox surface is compiled:

- **Primitives:** Extract Integers, Split Fields, Convert To Set,
  Find Cells, Merge Ranges, Permutations, Subsets, BFS, Dijkstra,
  Flood Fill, Connected Components — the `Using:` predicates inline into
  mask/filter loops as usual, and the traversals are self-contained `dm*`
  helpers (slice queue/stack, a hand-rolled binary min-heap, union-find)
  mirroring `prims/search.go`, including the bad-start and negative-cost
  failure wording. The Permutations/Subsets bounds are read from the same
  vars as the interpreter (`prims.MaxPermutationInput` / `MaxSubsetInput`),
  both zero by default — so neither backend refuses a large input.
- **Expression builtins:** all of them compile (the toolbox group included). Points lower to the interned
  `(Int, Int)` tuple struct; `padd`/`manhattan`/`rotl`/`rotr`/`dirs4`/
  `neighbors4`/`neighbors8`/`neighborvals4`/`neighborvals8`/`countneighbors4`/
  `countneighbors8`/`solve2x2` become concrete `dm*` helpers over that
  struct; the sparse group (`sparse`/`put`/`has`/`cells`/bounds and total
  `at`, and the neighbour builtins over a `Sparse`) compiles against
  `dmSparse[T]`.
- **The solver expansions** — `Solve Linear System`, `Extrapolate`,
  `Polygon Area`, `Minimum Cut`, `Largest Clique`, `Longest Path`,
  `Compress Coordinates` — and the `mapranges` builtin are not reimplemented
  for the compiler. Their algorithms live once, in package `solve`, as plain
  Go with every top-level name prefixed `dm`; the interpreter calls them, and
  the code generator embeds the same files (`solve.Decls`) into the generated
  program with their imports. The emitter only converts values in and out,
  so the two backends cannot drift.

`TestCompiledToolboxMatchesInterpreter` pins interpreter/binary parity
over the toolbox programs (including the shapes of examples 11–15),
`TestCompiledSparseMatchesInterpreter` over the sparse programs, and
`TestCompiledChallengesMatchInterpreter` over all 13 challenge programs —
each in both optimizer modes.
