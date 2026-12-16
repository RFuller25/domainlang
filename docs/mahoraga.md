# Mahoraga: adapting a program to one input

The [optimizer's](optimizer.md) passes all answer the same question: what
is true of *every* program that reaches them? That question is why the
optimizer's design is mostly safety rules — a rewrite that helps this input
but might be wrong on another isn't eligible, full stop.

```sh
domain expansion: mahoraga <file.domain> <input> <expected> [flags]
domain expansion: mahoraga --replay RECIPE [<input> [<expected>]] [flags]
domain expansion: mahoraga --verify RECIPE [<input>]
```

asks a different question: what is true of *this run*? It measures the real
input, tries a closed catalogue of adaptations against it, and keeps whatever
measurably wins — including things the optimizer is never allowed to
consider: switching off a pass that pessimises this one program, rebuilding
against a CPU profile of this one workload, or dropping a check whose outcome
this one input has already settled. What comes out is a binary tuned to one
problem, plus a JSON **recipe** recording every adaptation tried, what it
measured, and why the rejected ones were rejected.

The full reference — every flag, the eight-turn table, the current catalogue
entries, the wheel's keys — lives in
[cli.md](cli.md#domain-expansion-mahoraga). This page explains what the
command is for and why it can be trusted, and shows it at work. The
transcripts are from one run each with a binary built from this repository,
with `--plain` (the event stream a pipe or CI gets instead of the wheel);
every time and every verdict on a candidate will differ on another machine,
or on the same machine a minute later.

## The contract: verified while adapting, not while running

Aggression like this is only tolerable with a promise attached:

> Every assumption an adaptation rests on is verified against the real input
> **while mahoraga is searching**. The adapted binary carries no checks,
> because the checking already happened.

| Tier | Valid for | Runtime cost | Verified |
|---|---|---|---|
| **general** | any input | none | nothing to — a pass schedule or build flag can't change what a program computes |
| **guarded** | any input; a fast path for the observed shape | one inline check, paid only when it earns its keep | the fallback is exercised in testing |
| **pinned** | inputs meeting the recorded contract | **none** | at search time, against the real input — again at `--replay` |

Stated plainly: **a pinned binary is bound to its input contract, and running
it on input that violates the contract can produce a wrong answer with no
warning.** It is not a general-purpose program. The default tier is pinned —
the command is named for a technique whose whole character is adapting to
one opponent — and `--tier guarded` is for anyone who wants a binary that
still works on anything.

`--verify <recipe> <input>` re-checks a pinned recipe's contract against a
new input without building anything, and `--replay` refuses to build at all
if a recorded assumption no longer holds, naming the one that broke. Failing
at build time beats a binary that answers wrongly and says nothing.

## Why it can't just print the answer

Hand a search "here is the input, here is the expected output, go" and the
obvious failure mode is that every gradient points at `print(42)`. Two
mechanisms close that off structurally:

1. **The search space is a closed catalogue.** Mahoraga never mutates code
   freely — every candidate is one entry from `mahoraga/catalogue.go`, plus
   the pass-schedule and build-flag turns, and no entry replaces a
   computation with its literal result. Whole-program constant folding isn't
   rejected by a checker after the fact; there is no entry that could express
   it.
2. **The expected output never reaches anything that generates code.**
   `Oracle` (`mahoraga/mahoraga.go`) is handed the expected bytes once, at
   construction, and offers exactly one method: `Correct([]byte) bool`.
   Nothing downstream — not the catalogue, not the search state — holds a
   copy of the answer or a way to read it.

On top of those, every precondition is checked against the *real* input
before the adaptation resting on it is accepted. For the pinned tier that
check is the whole of what stands between a recipe and a wrong answer, which
is why a pinned binary must only be run on input that meets its contract.

## The eight turns, briefly

Turn 1 measures; turns 2–8 each adapt to what has been measured so far. A
turn that finds nothing turns anyway and says so, which is what lets the
report distinguish "found nothing" from "did not look."

| Turn | Asks | Tier |
|---|---|---|
| 1 — baseline & reconnaissance | ten timed runs for a mean and a noise floor, a CPU profile, a probe run reporting the program's own bindings and list growth, the Go the compiler emitted | — |
| 2 — idle for this input | did any `Filter`/`Filter Entries`/`Unique`/`Merge Ranges` change nothing, over the *whole* run? | pinned |
| 3 — how it's compiled | PGO from turn 1's profile, a larger inlining budget, this machine's instruction set | general |
| 4 — pass ablation | switch each of the 46 passes of the optimizer's cascade off, one at a time (`without PASS`) — does it hurt *this* program? | general |
| 5 — pass ordering | cap the cascade at 1, 2, 4 and 8 rounds, then try twelve seeded shuffles of the champion's passes (`shuffled order #1` to `#12`) | general |
| 6 — templated codegen edits | the catalogue's parameter edits: capacities, the collector | mostly guarded |
| 7 — guarded specialisation | the same edits committing harder, with a fallback compiled in | guarded |
| 8 — pinned specialisation | the fallback removed, the assumption promoted into the recipe's contract | pinned |

The full precondition/effect table for turns 6–8 is in
[cli.md](cli.md#domain-expansion-mahoraga). With `--tier general` or
`--tier guarded`, turns 2 and 8 are skipped (see
[Notes and oddities](#notes-and-oddities)).

After turn 8, the candidates that measured faster than the champion but could
not be told apart from it are raced again at full length, most promising
first. The report calls this turn 9, `second look`.

## The recipe

`<stem>.mahoraga.json` is the durable half of the result — reviewable in a
diff, replayable, and designed to be committed beside the program. A binary
that is 2× faster for unexplained reasons is a liability. It records, per
adaptation: which turn found it, its tier, what it measured, the effect size,
and — for every adaptation that was *tried and turned down* — the reason,
because a recipe that lists only wins hides how much was tried and found
inside the noise. `domain build --recipe <file>` replays a **general**-tier
recipe directly; a recipe carrying anything guarded or pinned needs
`mahoraga --replay`, because only that path re-reads the input and
re-verifies the contract before building.

## What it can adapt

Six entries, tried in order (cheap and safe first, greedily kept):

| Entry | Precondition | Tier |
|---|---|---|
| exact list capacity | the emitted split-and-parse loop guessed `len/2+1`, and the input's segments were counted | guarded |
| one scheduler thread | more than one core, and the baseline collected at all | general |
| collector off for one run | the baseline collected, and its heap fits under a limit | guarded |
| collector four times lazier | the baseline ran four or more collections (the answer for a program that allocates far more than it keeps, where switching off isn't an option) | guarded |
| no UTF-8 decoding / guarded ASCII fast path | every byte of the input is one rune, and the program decodes runes | pinned / guarded pair |

Two further adaptations — a **measured list capacity** for accumulators the
generator has no guess for at all, and a **pinned constant** for a `Consider`
binding a probe watched hold one value all run — are driven by a probe
build (turn 6/8, in `mahoraga/turns.go`) rather than by a static catalogue
entry, because what they need is something only running the program once can
answer.

One entry is the biggest by far: `GOMAXPROCS(1)`, worth 25–65% across the
benchmark suite below, and invisible to the general optimizer because it's a
fact about *this run* — how much this input allocates, on a program that is
always a straight line of loops on one goroutine while the collector's mark
workers coordinate over it anyway.

## How it measures

A tuner that always reports a win is not measuring. Three rules keep the
numbers honest:

- **Everything is raced interleaved.** Candidate, current best and baseline
  run one after another, every time, and the only figure reported is a ratio
  taken from inside a single race. Comparing against a figure measured minutes
  earlier would put all of the machine's drift on one side.
- **The slowest quarter of each sample is dropped.** Interference from other
  work only ever makes a run slower, so the slow tail is noise from outside
  the program.
- **A candidate is kept only when it can be told apart from the current
  best.** One that measured faster but within the noise is reported as
  undecided, not as a win.

The first run of every measurement is a warm-up and is discarded, and the
slowest quarter is dropped only when at least four samples remain. That is why
`--runs 3` reports `over 2 runs` and `--runs 6` `over 4 runs`. A candidate is
screened with `--screen-runs` runs and confirmed with `--runs` runs only if the
screen makes it look like winning; it must beat the champion by the noise
floor plus `--min-effect`. At the end the champion is measured again,
alternating with the baseline, and if that says it is not faster the baseline
binary is written instead.

## A first run

`prog.domain` sorts its input and reverses it; `in.txt` holds `3`, `1` and
`2`, and `want.txt` holds `[3, 2, 1]`. `--turns 1` stops after the baseline:

```sh
$ cat prog.domain
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Quicksort
Reverse Cursed Technique: Reverse
Reveal: stdout
$ domain expansion: mahoraga prog.domain in.txt want.txt --turns 1 --runs 3 --screen-runs 1 --seed 1 --plain
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  八握剣異戒神将魔虚羅・MAHORAGA
  the wheel turns; it adapts.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

turn 1 — baseline and reconnaissance
  baseline  3.42ms mean · 2.61ms min · ±0 over 2 runs

──────────────────────────────────────────────────────────────────
  BASELINE UNBEATEN — the compiler had already found everything
  I can find on this program and this input.

  baseline  1.64ms   ← nothing was adapted, so this is the binary
  the same build measured twice at the end came to 1.64ms and 2.41ms
  noise floor 0.0% · re-measured against the baseline after the search

  binary  prog-adapted
  recipe  prog.mahoraga.json
$ echo $?
0
```

The two files are written beside the program: the binary `prog-adapted` and
the recipe `prog.mahoraga.json`. A program this small is all process start-up,
and there is nothing to adapt.

## A longer search

`big.domain` sums a million numbers after sorting them (the optimizer already
drops the sort). All eight turns ran; turns 4 and 5 are cut here to their first
and last candidates, and the cuts are marked `…`:

```sh
$ cat big.domain
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Quicksort
Maximum Technique: Sum
Reveal: stdout
$ domain expansion: mahoraga big.domain big.txt bigwant.txt --runs 6 --screen-runs 2 --seed 7 --plain
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  八握剣異戒神将魔虚羅・MAHORAGA
  the wheel turns; it adapts.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

turn 1 — baseline and reconnaissance
  baseline  18.09ms mean · 17.18ms min · ±1.07ms over 4 runs

turn 2 — idle for this input

turn 3 — how the program is compiled
  [1/3] PGO from this run's profile
    · slower by 7.1%
  [2/3] aggressive inlining (-gcflags=all=-l=4)
    · -1.4% — below the 2.0% worth recording
  [3/3] GOAMD64=v3 (this machine's instruction set)
    · 0.4% — below the 2.0% worth recording

turn 4 — pass ablation
  [1/46] without simplifyLambdaBodies
    · slower by 7.6%
  [2/46] without normalizeListBuiltins
    · slower by 4.2%
  …
  [46/46] without elideConstEarlyExits
    · -1.8% — below the 2.0% worth recording

turn 5 — pass ordering
  [1/16] max rounds 1
    · slower by 7.2%
  [2/16] max rounds 2
    · -0.6% — below the 2.0% worth recording
  [3/16] max rounds 4
    · -1.6% — below the 2.0% worth recording
  [4/16] max rounds 8
    · 2.2%, but inside the measurement's own uncertainty
  …
  [16/16] shuffled order #12
    · -0.3% — below the 2.0% worth recording

turn 6 — templated codegen edits
  [1/2] one scheduler thread instead of 4
    · -0.2% — below the 2.0% worth recording
  [2/2] collector off for one run (1 collections in the baseline)
    ✓ adapted — 7.9% faster (18.00ms → 16.57ms, raced alternately), tier guarded

turn 7 — guarded specialisation

turn 8 — pinned specialisation

turn 9 — second look
  [1/2] without fuseCountByIf
    · slower by 4.8%
  [2/2] max rounds 8
    · slower by 2.8%

──────────────────────────────────────────────────────────────────
  BASELINE UNBEATEN — and the search thought otherwise.

  Candidates looked like wins during the search and did not survive
  the final re-measurement. A champion picked across dozens of
  measurements is partly picked for favourable noise, which is what
  that measurement exists to catch. The baseline binary was written.

  baseline   17.99ms  ← this is what was written
  overturned 17.78ms  when re-measured against it
  noise floor 2.9% · re-measured against the baseline after the search

  69 candidate(s) tried and rejected — see the recipe for each and why
  6 of 101 races ran while the machine was more than 10% away from
  where it started — the comparisons still hold, the box was just busy
  2 candidate(s) the screen could not settle were raced again at full
  length after the turns; anything kept from that is listed above

  binary  big-adapted
  recipe  big.mahoraga.json
```

The search kept one adaptation in turn 6, the collector switched off for the
one run, and the final re-measurement did not confirm it: the baseline was
written, and the recipe records the champion as `overturned_champion`. Every
candidate's verdict is one of these:

| Verdict | Meaning |
|---|---|
| `✓ adapted — N% faster (A → B, raced alternately), tier T` | kept; it is the new champion |
| `slower by N%` | rejected |
| `N% — below the M% worth recording` | the difference is under `--min-effect` |
| `N%, but inside the measurement's own uncertainty` | faster, but not distinguishable from the champion; a candidate for the second look |

A turn that has no candidate for this program prints only its heading, as
turns 2, 7 and 8 do here.

## The recipe, field by field

`--json` writes the recipe to stdout instead of the report; the recipe file is
written as well. The start of one, from a `--turns 1` run on `prog.domain`:

```sh
$ domain expansion: mahoraga prog.domain in.txt want.txt --turns 1 --runs 3 --screen-runs 1 --json -o pj --recipe pj.json
{
  "version": 1,
  "program": "prog.domain",
  "input": "in.txt",
  "expected": "want.txt",
  "adapted_at": "2026-12-16T04:56:34.02720172Z",
  "artifact": "pj",
  "input_fingerprint": {
    "bytes": 6,
    "lines": 3,
    "sha256": "4b259764fc01310c1ee10d979092d27e462b35750fa6df2be6156c50b0084794"
  },
  "baseline": {
    "mean_nanos": 1665914,
    "min_nanos": 1537375,
    "stddev_nanos": 0,
    "runs": 2
  },
  "champion": {
```

| Field | What it holds |
|---|---|
| `version`, `program`, `input`, `expected`, `adapted_at`, `artifact` | the recipe format's version, the three files (the expected output is recorded by path, never by content), when, and the binary written |
| `input_fingerprint` | the input's size in bytes, line count and SHA-256 |
| `baseline`, `champion`, `final_baseline` | measurements: `mean_nanos`, `min_nanos`, `stddev_nanos`, `runs`. `final_baseline` is the re-measurement after the search |
| `speedup`, `best_ratio` | baseline over champion; `best_ratio` is the champion's cost as a fraction of the baseline's, as the product of the ratios each accepted race measured |
| `noise_floor_pct` | the noise floor from the baseline's own spread |
| `adaptations` | every candidate tried: `turn`, `turn_name`, `id` (its label), `tier`, `effect_pct`, `kept`, `reason`, `measured` |
| `schedule`, `build`, `tuning` | what the kept adaptations change: the pass list and round cap, the `go build` flags and environment, the code generator's tuning values |
| `input_facts` | what reconnaissance measured: `bytes`, `segments`, `ascii`, `longest_line`, `heap_sys`, `total_alloc`, `num_gc` |
| `contract` | the assumptions pinned adaptations rest on |
| `tier` | the `--tier` the search ran with |
| `turns_not_implemented` | turns skipped for the tier (see [Notes and oddities](#notes-and-oddities)) |
| `reverted_to_baseline`, `overturned_champion` | set when the final re-measurement did not confirm the champion |
| `races`, `drifted_races`, `second_look`, `inconclusive` | how many races ran, how many while the machine was more than 10% away from where it started, how many candidates were raced again after the turns, and how many stayed undecided |

One entry of `adaptations`, from `big.mahoraga.json`:

```json
{
  "turn": 6,
  "turn_name": "templated codegen edits",
  "id": "collector off for one run (1 collections in the baseline)",
  "tier": "guarded",
  "effect_pct": 7.905504706809981,
  "kept": false,
  "reason": "did not survive the final re-measurement",
  "measured": {
    "mean_nanos": 16572689,
    "min_nanos": 16143357,
    "stddev_nanos": 288181,
    "runs": 4
  }
}
```

## `--verify`

`--verify RECIPE [input]` checks whether the recipe's binary may be used on an
input, and builds nothing. With no input it checks the one the recipe names.
`other.txt` holds two numbers:

```sh
$ domain expansion: mahoraga --verify big.mahoraga.json
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  八握剣異戒神将魔虚羅・MAHORAGA
  the wheel turns; it adapts.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  ✓ big.txt is the input this recipe was adapted to
$ echo $?
0
$ domain expansion: mahoraga --verify big.mahoraga.json other.txt
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  八握剣異戒神将魔虚羅・MAHORAGA
  the wheel turns; it adapts.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  · other.txt is a different input. Nothing in this recipe is pinned
    to the original, so the binary is still correct here:
      the input is 4 bytes; the recipe was adapted to 5889373
$ echo $?
0
```

A recipe with a pinned adaptation is refused on an input that breaks its
contract, and the refusal names the clause.

## `--replay`

`--replay RECIPE` rebuilds the binary from the recipe instead of searching,
runs it on the recipe's input and checks the output against the expected
file again:

```sh
$ domain expansion: mahoraga --replay big.mahoraga.json -o big-replayed
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  八握剣異戒神将魔虚羅・MAHORAGA
  the wheel turns; it adapts.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  rebuilt from big.mahoraga.json
  0 adaptation(s) reapplied, output re-checked
  binary  big-replayed
$ echo $?
0
$ ./big-replayed < big.txt
50001609941
$ echo $?
0
```

## Rebuilding from a recipe (`build --recipe`)

`domain build --recipe` applies a recipe's pass schedule and build flags
without the input. It refuses a recipe carrying a guarded or pinned
adaptation that was kept, since nothing checks the contract there; `--replay`
is the path that does. A `[recipe]` line on stderr says what was applied:

```sh
$ domain build big.domain --recipe big.mahoraga.json --explain -o from-recipe
[explain] Domain rewrote Sort + Sum → Sum (the reordering cannot change an order-insensitive result). Guaranteed hit.
[recipe] big.mahoraga.json: 0 adaptation(s) from 2026-12-16
$ echo $?
0
$ ./from-recipe < big.txt
50001609941
$ echo $?
0
```

## Errors

The program must print exactly the expected output before anything is
adapted. The usage errors exit 2:

```sh
$ domain expansion: mahoraga prog.domain in.txt wrong.txt --turns 1 --runs 3 --plain -o pw --recipe pw.json
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  八握剣異戒神将魔虚羅・MAHORAGA
  the wheel turns; it adapts.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

turn 1 — baseline and reconnaissance
domain: turn 1 (baseline and reconnaissance): the program does not produce the expected output — there is nothing to adapt until it does
$ echo $?
1
$ domain expansion: mahoraga prog.domain in.txt
domain: mahoraga needs three files: <file.domain> <input> <expected> (got 2)
$ echo $?
2
$ domain expansion: mahoraga prog.domain in.txt want.txt --tier bogus
domain: --tier takes general, guarded or pinned (got "bogus")
$ echo $?
2
$ domain expansion: mahoraga prog.domain in.txt want.txt --runs -1
domain: run counts cannot be negative
$ echo $?
2
$ domain expansion: mahoraga --verify big.mahoraga.json a b c
domain: with --replay or --verify, give at most <input> and <expected>
$ echo $?
2
$ domain expansion: mahoraga prog.domain in.txt want.txt --runs
domain: --runs needs a value
$ echo $?
2
```

## Notes and oddities

- With `--tier general` or `--tier guarded`, turns 2 and 8 (and with
  `general`, the pinned catalogue entries) are skipped, and the report says
  `N turn(s) of the wheel were skipped (--tier guarded)`. The recipe counts
  them in `turns_not_implemented`, a name kept so that older recipes still
  load.
- When nothing is kept, the binary written is the baseline. The recipe's
  `speedup` is still the measured ratio, which is only noise there, so the
  verdict never calls it an improvement. `adaptations` is an empty list when
  nothing was tried.
- `--verify` on a different input reports the sizes as `the input is N bytes;
  the recipe was adapted to M bytes`.
- The recipe's `tier` field records the `--tier` the search ran with, not the
  strongest tier among the adaptations kept.

## The benchmark suite

`bench/mahoraga/` — distinct from `bench/`, which asks whether compiled
Domain is within 2× of hand-written Go — is four ordinary Domain programs
built to answer: *given a program the compiler has already optimized as far
as it's allowed to, how much is left for a search that's allowed to look at
the input?* One program is a control (dominated by process startup, nothing
to adapt); the other three are slower than they look, each in a different
way. See [`bench/mahoraga/README.md`](../bench/mahoraga/README.md) for the
numbers.

## Where the pieces live

```
mahoraga/         the package: facts, catalogue, probe, recon, search,
                  recipe, replay, stats — no user interface
cmd/domain/       mahoraga.go (CLI), mahoraga_wheel*.go (the terminal UI)
bench/mahoraga/   the four-program benchmark suite and its A/B script
```

Nothing mahoraga finds feeds back into the optimizer automatically. When a
search turns up something that looks true in general, a human reads the
recipe and decides whether it becomes a pass. The two
commands answer different questions on purpose, and that boundary is the
point: nothing mahoraga discovers can loosen the optimizer's safety rules,
and nothing in those rules constrains what mahoraga is allowed to try.
