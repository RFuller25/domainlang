# Diagnostics — the error engine and the `expansion:` commands

Domain's diagnostics engine (package `diag/`) sits on top of the static front
end and turns every failure into a rich, positioned report: what is wrong,
where, why, and — whenever the repair is unambiguous — a machine-applicable
fix. It powers the three diagnostic `domain expansion:` CLI commands below.
(The other expansion commands — `explain`, `oracle`, `bench`, `mahoraga`,
`visualize`, `development`, `documentation`, `vscode` and `year of fortune` —
are not part of the engine; they are in [cli.md](cli.md).)

## The report format

Every finding renders as a compiler-style block:

```
error[name]: unknown keyword "Cursed Tecnique"
  --> day1.domain:3:1
   3 | Cursed Tecnique: Split Text by "\n\n"
     | ^^^^^^^^^^^^^^^
  help: did you mean "Cursed Technique"?
  fix: auto-fixable — run `domain expansion: fix`
```

Three severities: **error** (the program cannot run), **warning** (it runs,
but something looks wrong), **hint** (it is fine; here is how to make it
better). The bracketed code classifies the finding: `lex` and `syntax` (the program
does not read), `name`, `type` and `resolve` (it reads but does not mean
anything), `style`, `clarity`, `loop-declaration` and `dead-code` (lint
warnings and hints), `perf` (a cost the compiler found), and `internal` (the
engine itself failed on this program — a bug worth reporting, never something
your program caused). Output is colored when stdout is an
interactive terminal (`NO_COLOR` and `TERM=dumb` are honored).

## How the engine finds more than one error

The lexer and the resolver stop at their first error, and that is correct for
`run`/`build`/`check` — later work depends on earlier results. The diagnostics
engine sees further with a **fix-and-continue loop**: whenever a diagnostic
carries a *confident* fix, the engine applies it to a private in-memory copy
of the source and re-runs the front end, surfacing whatever error was hiding
behind the one it just repaired. One `lint` run can therefore walk
through a chain of typos, a missing colon, and a type error in a single pass.
Analysis never writes to your file — only `expansion: fix` and `expansion:
optimize` write, and each saves the original as `<file>.bak` first.

## What the engine recognizes

**Lexical repairs** — smart quotes pasted from a chat app (`“…”` becomes
`"…"`, repairing the pair in one edit), en/em dashes, non-breaking spaces,
full-width colons, stray semicolons, tab indentation (rewritten to four
spaces), unterminated strings (closed at end of line), unknown escape
sequences (the valid set is listed), and inconsistent dedents (the engine
reconstructs the indentation widths in effect and proposes the nearest
enclosing block).

**Syntax repairs** — a missing colon after a keyword is located precisely:
`Reveal stdout` swallows both words into the keyword, so the engine finds the
longest *known* keyword prefix and puts the colon after it. The parser's own
statement-boundary recovery already reports every independently broken
top-level line (capped at 10), and each is enriched individually.

**Name intelligence** — unknown names are matched by case-insensitive edit
distance against the *live* vocabulary, never a hardcoded list:

- unknown **keywords** against the primitive registry plus the structural
  forms (`Channel`, `Shikigami`, `Simple Domain`); a pure case mismatch
  (`cursed technique:`) is repaired with certainty;
- unknown **operations** first against every primitive ID *under other
  keywords* — `Cursed Technique: Select Top 3` is redirected to `Maximum
  Technique:` with certainty because `Select Top K` exists there verbatim —
  then fuzzily against the IDs under the written keyword (`Splitt Each` →
  `Split Each`); placeholder words in IDs (`K`) match literal integers;
- unknown **Shikigami** against user definitions plus the prelude;
- unknown **channels** against the Channels actually defined in the file;
- **prefix-free lines** whose phrase names no operation (`Splt Each by …`)
  fuzzily against every primitive ID; since there is no keyword on the line to
  move, the repair rewrites the phrase itself.

**Prefix inference** ([optional keywords](language.md#optional-keywords)) adds
two errors of its own, both of which prefer asking to guessing: a phrase that
matches primitives under two different keywords reports both and asks for the
keyword, and a Shikigami named after a built-in is refused at its definition
with the reserved-name rule spelled out.

**Type intelligence** — a type mismatch explains what the pipeline was
carrying versus what the primitive needs, and when a single-step bridge
exists, names the exact line to insert: `List<Text>` flowing into `Sum`
suggests `Channeled Energy: Convert To Integers`; raw `Text` into a grid
operation suggests `Channeled Energy: Convert To Grid`, which takes the text
as it is.

**Expression intelligence** — the mistakes a hand used to another language
makes inside a lambda are named, with the Domain spelling:

- operators Domain spells differently are refused by the lexer with the
  replacement: `==` (equality is a single `=`), `!=` and `<>` (write
  `ikke a = b`), `&&` (`and`), `||` (`or`) and `!` (`ikke`):

  ```
  "==" is not an operator in Domain; equality is a single "=": a = b
  ```

- an **unknown function** gets one targeted hint instead of a list of every
  builtin: a function that takes a function (`map`, `filter`, `fold`, `any`,
  `sortby`, …) points at [pipeline bodies](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive),
  since no builtin takes a lambda; a name another language uses for a builtin
  Domain spells differently is translated (`len` → `length`, `str` →
  `totext`, `join` → `textjoin`, `count` → `countof`/`occurrences`, `dist` →
  `sqdist`, `hash` → `md5`, …); anything else gets the nearest builtin names
  by edit distance (`neigbors8` → "did you mean neighbors8?");
- an **argument written as an expression** where a value belongs —
  `Seed: tuple(50, 0)`, `Seed: 2 * n` — says to write a lambda
  (`Seed: (x) -> …`) rather than reporting the token the parser stopped at.

## The linter

`Lint` runs whenever the source parses, over the top level, every Channel
body, and every Shikigami body.

Style and hygiene (warnings):

- a `Channel` defined but never consumed by a `From:`;
- a `Shikigami` defined but never summoned, defined twice, or shadowing a
  prelude name;
- statements after the last `Reveal` whose results nothing observes
  (`Binding Vow`, further `Reveal`s and `Part` blocks are exempt — all three
  are observable), checked per scope, so work after a `Part`'s own final
  `Reveal` is reported too;
- a pipeline that never `Reveal`s at all — satisfied by a program whose
  `Part` blocks do the revealing;
- a `Part` whose body never `Reveal`s, so it produces no output;
- two `Part` blocks sharing a label, which makes their output
  indistinguishable;
- a named argument the primitive on that line never read — `Sze: 3` on a
  `Join`, or a `Size:` on a primitive that takes none. An unread argument is
  silently dropped at runtime, so this is the quietest way to write a program
  that does something other than what it says. The check asks the resolver
  what happened rather than keeping a list of accepted names: `prims.ArgSet`
  marks each argument as a primitive looks it up, so it can never drift from
  what `Build` actually reads. It runs only over a program that resolved
  cleanly, since a statement the resolver never reached never had the chance
  to read anything;
- a `Consider` binding nothing reads. An `As` binding nothing names is dead
  weight; an `Of` one computes a value on every pass through its stage and
  throws it away, so the help says which it is. It reads the same mark the
  unread-argument check does (`ast.Binding.Used`, set when an expression
  actually resolves the name), which catches the near miss for free: a binding
  shadowed by a lambda parameter of the same name everywhere it could have
  been read was never resolved, so it arrives as a binding nothing reads;
- an expression written into an operation phrase.
  `Cursed Technique: Window length(xs) / 2` parses to the words
  `[Window length xs]` plus the integer `2`, and every primitive reads only
  the integer — so the line runs as `Window 2`. The test is a call shape, not
  a name: the word must both name an expression builtin and be followed by
  `(`, so a channel called `cells` is not mistaken for one. Expressions belong
  in an indented lambda argument (`Size: (xs) -> length(xs) / 2`, see
  [primitives.md](ref-transforms.md#measured-arguments)).

Clarity hints (code `clarity`) — spellings the optimizer already rewrites, so
nothing is left to pay, but whose source reads better another way:

- `Sort` followed by `Reverse` — one sort in the opposite direction;
- two sorts in a row — the first is wasted work;
- `Sort` followed by `Take Item 0` — an O(n log n) spelling of `Min`/`Max`;
- `Filter` followed by `Count` — one fused `Count Matching` pass.

Performance findings (code `perf`) are the costs that *are* left to pay — see
the next section.

## The compiler's opinions

Beyond "it works" and "it does not", the compiler has a view on how a
program is written. It acts on that view in one of two ways:

1. **If it can make the program faster without changing anything the program
   can observe, it does, silently.** The optimizer's passes
   ([optimizer.md](optimizer.md)) rewrite on every run and build; `--explain`
   lists what they did. Among them: invariant work moved out of a per-element
   lambda (`sort(all)` computed once instead of per element), a `contains`
   over a fixed list turned into a set lookup, `contains(keys(m), k)` into
   `haskey(m, k)`, `length(sort(xs))` into `length(xs)`, a Text built by
   `acc + …` in a `Fold` into one buffer.
2. **If it cannot, it warns** (`warning[perf]`), saying what the program pays,
   what to write instead, and — in a note — why it did not make the change
   itself. `domain run` and `domain build` print these on stderr before the
   program runs; `--quiet` hides them. They never stop a program running.

The warnings:

- **Invariant work it could not move.** Work in a per-element lambda that does
  not depend on the element, left in place because it can fail (moved out, it
  would fail even over an empty list, which never evaluated it), because the
  lambda is shared by two stages, or because its type is not visible from the
  stage. The help writes the `Consider` that computes it once.
- **A sort or a reversal to read one element.** `first(sort(xs))` and
  `item(sort(xs), 0)` are `min(xs)`; `last(sort(xs))` is `max(xs)`;
  `first(reverse(xs))` is `last(xs)`. The compiler does not swap them itself
  because on an empty list the two report different errors — though when the list is a plain name the optimizer makes the swap itself behind an empty-list guard, so the original still fails in its own words.
- **A pair or triple scan left quadratic.** `All Pairs` / `Combinations 3`
  whose predicate is a sum of its parameters equal to something that is not
  an integer literal: the O(n) and O(n²) hash scans are specialised on the
  target at compile time.

`expansion: lint` shows these alongside the rest. It also shows the perf
*hints* — a stage stood down for reading a global something writes, an update
that keeps its copy — which `run` and `build` leave out: those are prices for a
choice the program made, and a program built on globals has dozens of them.

## The commands

```
domain expansion: lint <file>             read-only: every error with its suggestion, plus warnings and hints
domain expansion: fix <file>              apply every confident fix in place (original → <file>.bak)
domain expansion: optimize <file>         optimization report + source rewrites (original → <file>.bak)
```

Both the shell-split form (`domain expansion: lint prog.domain`) and the
quoted form (`domain "expansion: lint" prog.domain`) work, with or without
the colon, case-insensitively.

**lint** never writes. It prints every finding with full notes and ends with a
tally plus how many errors `fix` could repair automatically. Exit code is 1
only for errors — warnings and hints exit 0, so it is CI-friendly.

**fix** applies exactly the *confident* subset: repairs the engine would bet
on (typo corrections within tight edit distance, case fixes, colon insertion,
tab/smart-quote/semicolon cleanup, string closing). Anything ambiguous is
reported for a human instead. The original is saved as `<file>.bak` before
the file is touched.

**optimize** refuses a broken program (run `fix` first). It has two layers:

1. *Source rewrites* — the subset of optimizations with an exact source
   spelling, applied to your file (with a `.bak`): fusing `Sort` + `Reverse`
   into one directional sort, deleting a redundant double sort, deleting dead
   statements after the final `Reveal`, and deleting unused Channels. Each
   rewrite is applied one at a time and the program is re-resolved after
   each; a rewrite that would break the program is rolled back.
2. *The IR report* — everything the 51-pass optimizer will substitute on
   every run/build of the (possibly rewritten) program, in the same wording
   as `--explain`.

## Exit codes

Same convention as the rest of the CLI: `0` success (for `lint`, warnings and
hints still exit 0), `1` errors found / fix left unfixable errors / compile
or run failure, `2` usage error (unknown expansion command, missing file,
stray flag).
