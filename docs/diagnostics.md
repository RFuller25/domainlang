# Diagnostics — the error engine and the `expansion:` commands

Domain's diagnostics engine (package `diag/`) sits on top of the static front
end and turns every failure into a positioned report: what is wrong, where,
why, and — whenever the repair is unambiguous — a machine-applicable fix.
Three expansion commands use it, and so do `domain run`, `domain build`, the
language server and the terminal editor. (The other expansion commands —
`explain`, `oracle`, `bench`, `mahoraga`, `visualize`, `development`,
`documentation`, `vscode` and `year of fortune` — are not part of the engine;
they are in [cli.md](cli.md).)

| Command | What it does | Changes files? |
|---|---|---|
| `domain expansion: lint FILE` | Prints errors (with fix suggestions), style warnings and performance hints | No |
| `domain expansion: fix FILE` | Applies every confident fix | Yes: writes `FILE.bak`, then rewrites `FILE` |
| `domain expansion: optimize FILE` | Applies a few source-level rewrites and reports what the optimizer will do | Yes, when a rewrite applies: writes `FILE.bak` first |

All three take exactly one file and no flags. Both the shell-split form
(`domain expansion: lint prog.domain`) and the quoted form
(`domain "expansion: lint" prog.domain`) work, with or without the colon, in
any case. Each prints a four-line banner first (a rule, a name, a tag line, a rule). Most transcripts on this page cut
the banner with `| tail -n +5`; the command shown in each block says so.

Source: `cmd/domain/expansion.go` (`cmdLint`, `cmdFix`, `cmdOptimize`),
`diag/` (`diag.go`, `lint.go`, `opinions.go`, `optimize.go`).

## The diagnostic format

Every diagnostic is printed the same way by lint, fix and optimize:

```text
<severity>[<code>]: <message>
  --> <file>:<line>:<column>
   N | <the source line>
     | ^^^^ (carets under the reported span)
  help: <what to do>            (optional)
  note: <more context>          (optional, may repeat)
  fix: auto-fixable — run `domain expansion: fix`   (only when a confident fix exists)
```

- Severity is **error** (the program cannot run), **warning** (it runs, but
  something looks wrong) or **hint** (it is fine; here is how to make it
  better).
- The code names the family: `lex` and `syntax` (the program does not read),
  `name`, `type` and `resolve` (it reads but does not mean anything),
  `internal` (the engine itself failed on this program — a bug in Domain, not
  in the program; the rest of the file is not checked); `style`, `dead-code`,
  `clarity` and `loop-declaration` for lint warnings and hints, and `perf` for
  a cost the compiler found.
- Colour is used only when stdout is a terminal, `NO_COLOR` is unset and
  `TERM` is not `dumb` (`isColorTerminal`).

## How the engine finds more than one error

The lexer and the resolver stop at their first error, and that is right for
`run`, `build` and `check` — later work depends on earlier results. The
engine sees further with a **fix-and-continue loop**: whenever a diagnostic
carries a *confident* fix, the engine applies it to a private in-memory copy
of the source and runs the front end again, surfacing whatever error was
hiding behind the one it just repaired, up to 30 rounds (`maxRepairRounds` in
`diag/analyze.go`). One `lint` run can therefore walk through a chain of
typos, a missing colon and a type error. The parser's own statement-boundary
recovery already reports every independently broken top-level line (up to
10), and each is enriched on its own. Analysis never writes to your file —
only `expansion: fix` and `expansion: optimize` write, and each saves the
original as `FILE.bak` first.

## domain expansion: lint

**Synopsis.** `domain expansion: lint FILE`

**Reads.** `FILE` only. It never runs the program.

**Output.** Each diagnostic followed by a blank line, then one summary line:

- `FILE: clean — no errors, warnings, or hints` when there is nothing; or
- `N error(s), N warning(s), N hint(s)`, then, if some errors have confident
  fixes, `N error(s) are auto-fixable — run `domain expansion: fix FILE``.

**Exit status.** 1 if there is at least one error, else 0. Warnings and hints
do not change the exit status. 2 for a usage error (no file, a flag).

**How errors are found.** The engine applies each confident fix to a working
copy and re-analyzes, up to 30 rounds (`diag.Analyze`), so one run can report
a chain of errors where fixing the first reveals the next. The second
diagnostic then shows the line as it reads after the first fix (see the
`All Pairs` example under [fix](#domain-expansion-fix)).

```sh
$ domain expansion: lint sum.domain
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  六眼・SIX EYES
  nothing escapes perception.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
sum.domain: clean — no errors, warnings, or hints
$ echo $?
0
$ domain expansion: lint
domain: missing <file.domain>
$ echo $?
2
$ domain expansion: lint sum.domain --bogus
domain: expansion commands take no flags (got "--bogus")
$ echo $?
2
```

## Error diagnostics

Errors stop a program from running. `domain run` and `domain check` print
only the first one, on one line (`domain: FILE: L:C: message`); lint prints
all of them in the format above, with help.

Errors whose fix is marked confident are applied by `domain expansion: fix`
and by `alt+a` / `alt+shift+a` in the editor. These are the families
(`diag/diag.go`, the enrichment functions):

| Error | Help offered | Confident fix |
|---|---|---|
| tab in indentation | replace each tab with four spaces | yes |
| newline in a string / unterminated string | close the string | yes |
| unknown escape in a string | help only | no |
| unexpected character: curly quotes, en/em dash, non-breaking space, full-width colon, semicolon | the plain ASCII character | yes |
| inconsistent dedent | re-indent to the nearest valid width | only when one width fits |
| missing `:` after a keyword | add the colon | yes |
| unknown keyword | "did you mean" the nearest keyword | yes, when there is a single near match |
| unknown operation under a keyword | "did you mean" the nearest operation, or the keyword it belongs under | yes |
| `Innate Domain` naming a library | use `Inherited Technique` | yes |
| unknown Shikigami | "did you mean" the nearest | yes |
| unknown channel in `From:` | "did you mean" the nearest channel | yes, when edit distance ≤ 2 |
| type mismatch | a conversion to try (`adviseConversion`) | no |
| others (missing `Using:`, separator, operation, already defined, start coordinates, inlining too deep, expected a keyword, unexpected dedent, indented body, expected newline, argument value, integer after `-`) | help text only | no |

### What the engine recognizes

**Lexical repairs** — smart quotes pasted from a chat app (`“…”` becomes
`"…"`, the pair repaired in one edit), en and em dashes, non-breaking spaces,
full-width colons, stray semicolons, tab indentation (rewritten to four
spaces), unterminated strings (closed at the end of the line), unknown escape
sequences (the valid set is listed), and inconsistent dedents (the engine
reconstructs the indentation widths in effect and proposes the nearest
enclosing block).

**Syntax repairs** — a missing colon after a keyword is located precisely:
`Shikigami Ints` swallows both words into the keyword, so the engine finds the
longest *known* keyword prefix and puts the colon after it.

**Names** — unknown names are matched by case-insensitive edit distance
against the *live* vocabulary, never a hardcoded list:

- unknown **keywords** against the primitive registry plus the structural
  forms (`Channel`, `Shikigami`, `Simple Domain`); a pure case mismatch
  (`cursed technique:`) is repaired with certainty;
- unknown **operations** first against every primitive *under other
  keywords* — `Cursed Technique: All Pairs` is redirected to the keyword that
  has it (see the [fix](#domain-expansion-fix) example) — then fuzzily against
  the operations under the written keyword (`Summ` → `Sum`); placeholder words
  in names (`K`) match literal integers;
- unknown **Shikigami** against user definitions plus the prelude;
- unknown **channels** against the Channels actually defined in the file;
- **lines with no keyword** whose phrase names no operation (`Splt Text by …`)
  fuzzily against every primitive; since there is no keyword on the line to
  move, the repair rewrites the phrase itself.

**Keyword inference** ([optional keywords](language.md#optional-keywords))
adds two errors of its own, both of which prefer asking to guessing: a phrase
that matches primitives under two different keywords reports both and asks
for the keyword, and a Shikigami named after a built-in is refused at its
definition with the reserved-name rule spelled out.

**Types** — a type mismatch says what the pipeline was carrying and what the
primitive needs, and when a single-step bridge exists, names the line to
insert: `List<Text>` flowing into `Sum` suggests
`Channeled Energy: Convert To Integers`; raw `Text` into a grid operation
suggests `Channeled Energy: Convert To Grid`.

**Expressions** — the mistakes a hand used to another language makes inside a
lambda are named, with the Domain spelling:

- operators Domain spells differently are refused by the lexer with the
  replacement: `==` (equality is a single `=`), `!=` and `<>` (write
  `ikke a = b`), `&&` (`and`), `||` (`or`) and `!` (`ikke`):

  ```text
  error[syntax]: "==" is not an operator in Domain; equality is a single "=": a = b
  ```

- an **unknown function** gets one targeted hint instead of a list of every
  builtin: a function that takes a function (`map`, `filter`, `fold`, `any`,
  `sortby`, …) points at
  [pipeline bodies](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive),
  since no builtin takes a lambda; a name another language uses for a builtin
  Domain spells differently is translated (`len` → `length`, `str` →
  `totext`, `join` → `textjoin`, `count` → `countof`/`occurrences`, `dist` →
  `sqdist`, `hash` → `md5`, …); anything else gets the nearest builtin names
  by edit distance (`neigbors8` → "did you mean neighbors8?");
- an **argument written as an expression** where a value belongs —
  `Seed: tuple(50, 0)`, `Seed: 2 * n` — says to write a lambda
  (`Seed: (x) -> …`) rather than reporting the token the parser stopped at.

### Examples

Each is run through lint (banner cut) and then `domain run`:

Tab indentation:

```sh
$ cat -A e_tab.domain
Cursed Energy: stdin$
Shikigami: Ints$
Cursed Technique: Map Each$
^IUsing: (x) -> x + 1$
Reveal: stdout$
$ domain expansion: lint e_tab.domain | tail -n +5
error[syntax]: tabs are not allowed for indentation; use spaces
  --> e_tab.domain:4:1
   4 | 	Using: (x) -> x + 1
     | ^
  help: Domain indentation is spaces only; replace each tab with four spaces
  fix: auto-fixable — run `domain expansion: fix`

1 error(s), 0 warning(s), 0 hint(s)
1 error(s) are auto-fixable — run `domain expansion: fix e_tab.domain`
$ domain run e_tab.domain < e_tab.input
domain: e_tab.domain: 4:1: tabs are not allowed for indentation; use spaces
$ echo $?
1
```

A curly quote:

```sh
$ cat e_quote.domain
Cursed Energy: stdin
Cursed Technique: Split Text by “\n”
Reveal: stdout
$ domain expansion: lint e_quote.domain | tail -n +5
error[syntax]: unexpected character "“"
  --> e_quote.domain:2:33
   2 | Cursed Technique: Split Text by “\n”
     |                                 ^
  help: this is a curly left quote; Domain expects plain "\""
  fix: auto-fixable — run `domain expansion: fix`

1 error(s), 0 warning(s), 0 hint(s)
1 error(s) are auto-fixable — run `domain expansion: fix e_quote.domain`
```

An unterminated string:

```sh
$ cat e_unterminated.domain
Cursed Energy: stdin
Cursed Technique: Split Text by "\n
Reveal: stdout
$ domain expansion: lint e_unterminated.domain | tail -n +5
error[syntax]: unterminated string literal (newline in string)
  --> e_unterminated.domain:2:33
   2 | Cursed Technique: Split Text by "\n
     |                                 ^
  help: close the string with '"' before the end of the line
  fix: auto-fixable — run `domain expansion: fix`

1 error(s), 0 warning(s), 0 hint(s)
1 error(s) are auto-fixable — run `domain expansion: fix e_unterminated.domain`
```

A missing colon:

```sh
$ cat e_colon.domain
Cursed Energy: stdin
Shikigami Ints
Reveal: stdout
$ domain expansion: lint e_colon.domain | tail -n +5
error[syntax]: expected ':' after keyword "Shikigami Ints", got NEWLINE
  --> e_colon.domain:2:15
   2 | Shikigami Ints
     |               ^
  help: add a ':' after "Shikigami" — e.g. `Shikigami: Ints`
  fix: auto-fixable — run `domain expansion: fix`

1 error(s), 0 warning(s), 0 hint(s)
1 error(s) are auto-fixable — run `domain expansion: fix e_colon.domain`
```

A misspelled keyword:

```sh
$ cat e_kw.domain
Cursed Energy: stdin
Shikigami: Ints
Maximum Tecnique: Sum
Reveal: stdout
$ domain expansion: lint e_kw.domain | tail -n +5
error[name]: unknown keyword "Maximum Tecnique"
  --> e_kw.domain:3:1
   3 | Maximum Tecnique: Sum
     | ^^^^^^^^^^^^^^^^
  help: did you mean "Maximum Technique"?
  fix: auto-fixable — run `domain expansion: fix`

1 error(s), 0 warning(s), 0 hint(s)
1 error(s) are auto-fixable — run `domain expansion: fix e_kw.domain`
```

A misspelled operation (the note lists every operation under that keyword):

```sh
$ cat e_op.domain
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Summ
Reveal: stdout
$ domain expansion: lint e_op.domain | tail -n +5
error[name]: unknown operation "Summ" under "Maximum Technique"
  --> e_op.domain:3:1
   3 | Maximum Technique: Summ
     | ^^^^^^^
  help: did you mean "Sum"?
  note: operations available under "Maximum Technique": All, Any, Count, Count By, Count Cells, Count Matching, Difference, Find, Find Cycle, Find Index, Fold, Group By, Intersect, Join, Max, Max By, Merge Ranges, Min, Min By, Product, Product By, Reduce, Select Top K, Sum, Sum By, Sum Each Group, Union
  fix: auto-fixable — run `domain expansion: fix`

1 error(s), 0 warning(s), 0 hint(s)
1 error(s) are auto-fixable — run `domain expansion: fix e_op.domain`
```

An unknown Shikigami:

```sh
$ cat e_shiki.domain
Cursed Energy: stdin
Shikigami: Intz
Maximum Technique: Sum
Reveal: stdout
$ domain expansion: lint e_shiki.domain | tail -n +5
error[name]: unknown Shikigami "Intz"
  --> e_shiki.domain:2:1
   2 | Shikigami: Intz
     | ^^^^^^^^^
  help: did you mean "Ints"?
  fix: auto-fixable — run `domain expansion: fix`

1 error(s), 0 warning(s), 0 hint(s)
1 error(s) are auto-fixable — run `domain expansion: fix e_shiki.domain`
```

An unknown channel:

```sh
$ cat e_chan.domain
Cursed Energy: stdin
Shikigami: Ints
Channel "evens":
    Cursed Technique: Filter
        Using: (x) -> x % 2 = 0
Channel "odds":
    Cursed Technique: Filter
        Using: (x) -> x % 2 = 1
Maximum Technique: Zip
    From: evens, odd
Reveal: stdout
$ domain expansion: lint e_chan.domain | tail -n +5
error[name]: unknown channel "odd" in From:
  --> e_chan.domain:9:1
   9 | Maximum Technique: Zip
     | ^^^^^^^
  help: did you mean channel "odds"?
  fix: auto-fixable — run `domain expansion: fix`

1 error(s), 0 warning(s), 0 hint(s)
1 error(s) are auto-fixable — run `domain expansion: fix e_chan.domain`
```

A type error with no automatic fix:

```sh
$ cat type2.domain
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Maximum Technique: Count
Reveal: stdout
$ domain expansion: lint type2.domain | tail -n +5
error[type]: Count expects a List input, got Int
  --> type2.domain:4:1
   4 | Maximum Technique: Count
     | ^^^^^^^
  note: the value flowing into this line is Int, but Count needs a List input

1 error(s), 0 warning(s), 0 hint(s)
$ cat type.domain
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> x + "a"
Reveal: stdout
$ domain expansion: lint type.domain | tail -n +5
error[resolve]: Map Each: 4:21: arithmetic needs Int or Float operands, got Int and Text
  --> type.domain:3:1
   3 | Cursed Technique: Map Each
     | ^^^^^^

1 error(s), 0 warning(s), 0 hint(s)
```

The second of these is reported with code `resolve`, not `type`: the
arithmetic check inside a lambda happens while the stage is resolved, and
its message carries the lambda's own position (`4:21`).

## The linter

Lint warnings and hints never stop a program. They are produced by
`diag.Lint` (`diag/lint.go`), over the top level, every Channel body and every
Shikigami body, and only when the program resolves — a statement the resolver
never reached has nothing to check.

### style: an argument nothing reads

A `Name:` argument line under a stage that does not take that argument. When
the name is close to one the stage does take, the help says "did you mean".
The suggestion is not made when the stage already has the argument it would
suggest.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
    Usng: (x) -> x * 2
Reveal: stdout
```
```input
1
2
3
```
```output
6
```
```text
$ domain expansion: lint unused_arg_typo.domain | tail -n +5
warning[style]: "Sum" ignores the argument "Usng"
  --> unused_arg_typo.domain:4:5
   4 |     Usng: (x) -> x * 2
     |     ^^^^
  help: did you mean `Using:`? nothing reads `Usng:`, so it has no effect

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Usng: (x) -> x * 2
    Using: (x) -> x + 1
Maximum Technique: Sum
    Size: 3
Reveal: stdout
```
```input
1
2
3
```
```output
9
```
```text
$ domain expansion: lint unused_arg.domain | tail -n +5
warning[style]: "Map Each" ignores the argument "Usng"
  --> unused_arg.domain:4:5
   4 |     Usng: (x) -> x * 2
     |     ^^^^
  help: delete the `Usng:` line — nothing reads it, so it has no effect

warning[style]: "Sum" ignores the argument "Size"
  --> unused_arg.domain:7:5
   7 |     Size: 3
     |     ^^^^
  help: delete the `Size:` line — nothing reads it, so it has no effect

0 error(s), 2 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

### style: an unused binding

A `Consider NAME As …` or `Consider NAME Of …` whose name is never read.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider limit As 10
    Consider total Of (xs) -> sum(xs)
    Using: (x) -> x * 2
Reveal: stdout
```
```input
1
2
3
```
```output
[2, 4, 6]
```
```text
$ domain expansion: lint unused_binding.domain | tail -n +5
warning[style]: nothing reads the binding "limit"
  --> unused_binding.domain:4:5
   4 |     Consider limit As 10
     |     ^^^^^^^^
  help: delete the `Consider limit …` line — no expression in this stage names it, so it has no effect

warning[style]: nothing reads the binding "total"
  --> unused_binding.domain:5:5
   5 |     Consider total Of (xs) -> sum(xs)
     |     ^^^^^^^^
  help: delete the `Consider total Of …` line — no expression in this stage names it, so its value is computed and thrown away

0 error(s), 2 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

### style: an expression written into an operation phrase

A builtin call written where the operation phrase expects literal words. The
`range` in a `For` loop phrase is exempt.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Window length(xs) 2
Reveal: stdout
```
```input
1
2
3
4
```
```output
[[1, 2], [2, 3], [3, 4]]
```
```text
$ domain expansion: lint phrase_expr.domain | tail -n +5
warning[style]: "Window length(xs) 2" looks like an expression, but an operation phrase holds literals only
  --> phrase_expr.domain:3:1
   3 | Cursed Technique: Window length(xs) 2
     | ^^^^^^
  help: the phrase layer keeps only the literal words and numbers here, so the rest of this line is discarded
  note: expressions live in an indented lambda argument: `Using: (xs) -> …`

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

### style: an unused Channel

A `Channel` that no `From:` reads.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Channel "evens":
    Cursed Technique: Filter
        Using: (x) -> x % 2 = 0
Maximum Technique: Sum
Reveal: stdout
```
```input
1
2
3
```
```output
6
```
```text
$ domain expansion: lint channel_unused.domain | tail -n +5
warning[style]: Channel "evens" is defined but never consumed
  --> channel_unused.domain:3:1
   3 | Channel "evens":
     | ^^^^^^^
  help: consume it with a `From: evens` argument, or delete the Channel

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

### style: imports

A library imported twice, and a library imported but never used. The library
in both examples is `lib/twice.domain`, shown after each program.

```domain run
Inherited Technique: lib/twice
Inherited Technique: lib/twice
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Reveal: stdout
```
```lib lib/twice.domain
Shikigami "Twice"
    Cursed Technique: Map Each
        Using: (x) -> x * 2
```
```input
1
2
3
```
```output
6
```
```text
$ domain expansion: lint imports.domain | tail -n +5
warning[style]: library "lib/twice" is imported more than once
  --> imports.domain:2:1
   2 | Inherited Technique: lib/twice
     | ^^^^^^^^^
  help: delete the duplicate `Innate Domain` line

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

The help names `Innate Domain` although the duplicated line is an
`Inherited Technique`; that is the text the tool prints.

```domain run
Inherited Technique: lib/twice
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert List to Integers
Maximum Technique: Sum
Reveal: stdout
```
```lib lib/twice.domain
Shikigami "Twice"
    Cursed Technique: Map Each
        Using: (x) -> x * 2
```
```input
1
2
3
```
```output
6
```
```text
$ domain expansion: lint import_unused.domain | tail -n +5
warning[style]: library "lib/twice" is imported but nothing from it is summoned
  --> import_unused.domain:1:1
   1 | Inherited Technique: lib/twice
     | ^^^^^^^^^
  help: call one of its Shikigami, or delete the `Inherited Technique` line

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

The "imported but nothing from it is summoned" check runs only when every
`Shikigami:` stage in the program names a Shikigami defined in the program
itself. A program that summons a prelude Shikigami such as `Ints` never gets
this warning, even when the import is unused: the first example above has an
unused import and no warning for it.

### style: Shikigami definitions

A Shikigami defined but never summoned, defined twice, or named like a prelude
Shikigami (which it then shadows).

```domain run
Shikigami "Double"
    Cursed Technique: Map Each
        Using: (x) -> x * 2
Shikigami "Double"
    Cursed Technique: Map Each
        Using: (x) -> x * 3
Shikigami "Ints"
    Cursed Technique: Extract Integers
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Reveal: stdout
```
```input
1
2
3
```
```output
6
```
```text
$ domain expansion: lint shikigami.domain | tail -n +5
warning[style]: Shikigami "Double" is defined but never summoned
  --> shikigami.domain:1:1
   1 | Shikigami "Double"
     | ^^^^^^^^^
  help: call it with `Shikigami: Double`, or delete the definition

warning[style]: Shikigami "Double" is defined more than once; the later definition wins
  --> shikigami.domain:4:1
   4 | Shikigami "Double"
     | ^^^^^^^^^
  help: rename or remove one of the definitions

warning[style]: Shikigami "Double" is defined but never summoned
  --> shikigami.domain:4:1
   4 | Shikigami "Double"
     | ^^^^^^^^^
  help: call it with `Shikigami: Double`, or delete the definition

warning[style]: Shikigami "Ints" shadows the prelude definition of the same name
  --> shikigami.domain:7:1
   7 | Shikigami "Ints"
     | ^^^^^^^^^
  help: rename it unless shadowing the prelude is intentional

0 error(s), 4 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

### style: Reveal

The pipeline never reveals its result; a `Part` never reveals; two Parts with
the same label.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
```
```input
1
2
3
```
```output

```
```text
$ domain expansion: lint noreveal.domain | tail -n +5
warning[style]: the pipeline's result is never revealed
  --> noreveal.domain:3:1
   3 | Maximum Technique: Sum
     | ^^^^^^^
  help: add `Reveal: stdout` as the final statement to print the result

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

```sh
$ cat parts.domain
Cursed Energy: stdin
Shikigami: Ints
Part "1":
    Maximum Technique: Sum
    Reveal: stdout
    Maximum Technique: Count
Part "1":
    Maximum Technique: Max
    Reveal: stdout
Part "2":
    Maximum Technique: Min
$ domain expansion: lint parts.domain | tail -n +5
error[type]: Count expects a List input, got Int
  --> parts.domain:6:5
   6 |     Maximum Technique: Count
     |     ^^^^^^^
  note: the value flowing into this line is Int, but Count needs a List input

warning[dead-code]: this statement runs after the last Reveal; its result is never observed
  --> parts.domain:6:5
   6 |     Maximum Technique: Count
     |     ^^^^^^^
  help: move it before the Reveal, or delete it

warning[style]: Part "1" is defined more than once
  --> parts.domain:7:1
   7 | Part "1":
     | ^^^^
  help: give each Part a distinct label so its output can be told apart

warning[style]: Part "2" never reveals anything, so it produces no output
  --> parts.domain:10:1
  10 | Part "2":
     | ^^^^
  help: add `Reveal: stdout` at the end of the Part's body

1 error(s), 3 warning(s), 0 hint(s)
```

(That program also has a type error, so it does not run: the line after the
Reveal in Part 1 receives an Int.)

### dead-code: a statement after the last Reveal

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Reveal: stdout
Cursed Technique: Apply
    Using: (v) -> v * 2
```
```input
1
2
3
```
```output
6
```
```text
$ domain expansion: lint deadcode.domain | tail -n +5
warning[dead-code]: this statement runs after the last Reveal; its result is never observed
  --> deadcode.domain:5:1
   5 | Cursed Technique: Apply
     | ^^^^^^
  help: move it before the Reveal, or delete it

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

### loop-declaration: a Cursed Object inside a loop body

A declaration re-runs on every lap, so a counter declared inside a loop never
counts. Only a declaration with a plain expression value is flagged; one
written `Of` a lambda is meant to re-run.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Simple Domain: Repeat 3
    Cursed Object: laps As 0
    Cursed Technique: Apply
        Using: (v) -> v * 2
Reveal: stdout
```
```input
5
```
```output
40
```
```text
$ domain expansion: lint loopdecl.domain | tail -n +5
warning[loop-declaration]: `Cursed Object: laps` is inside a loop body, so it is re-declared every lap and never carries a value from one lap to the next
  --> loopdecl.domain:5:20
   5 |     Cursed Object: laps As 0
     |                    ^^^^
  help: declare it above the loop and write `Cursed Tool: laps As …` inside, which changes the value instead of replacing it

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

### clarity

Four source-clarity checks. The optimizer already fixes the cost of three of
them; the message says so.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Quicksort
Reverse Cursed Technique: Reverse
Reveal: stdout
```
```input
3
1
2
```
```output
[3, 2, 1]
```
```text
$ domain expansion: lint cl_sortrev.domain | tail -n +5
hint[clarity]: Sort followed by Reverse is one sort in the opposite direction
  --> cl_sortrev.domain:3:1
   3 | Domain Expansion: Quicksort
     | ^^^^^^
  help: write `Domain Expansion: Quicksort, Descending` and drop the Reverse
  note: the optimizer already fuses this pair; the hint is about source clarity

0 error(s), 0 warning(s), 1 hint(s)
$ echo $?   # lint's own status
0
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Quicksort
Domain Expansion: Quicksort, Descending
Reveal: stdout
```
```input
3
1
2
```
```output
[3, 2, 1]
```
```text
$ domain expansion: lint cl_twosort.domain | tail -n +5
warning[clarity]: two sorts in a row; the second ordering wins and this sort is wasted work
  --> cl_twosort.domain:3:1
   3 | Domain Expansion: Quicksort
     | ^^^^^^
  help: delete this line

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Sort, Descending
Cursed Technique: Take Item 0
Reveal: stdout
```
```input
3
1
2
```
```output
3
```
```text
$ domain expansion: lint cl_take0.domain | tail -n +5
hint[clarity]: sorting the whole list to take the first item is O(n log n) for an O(n) question
  --> cl_take0.domain:3:1
   3 | Domain Expansion: Sort, Descending
     | ^^^^^^
  help: replace both lines with `Maximum Technique: Max`

0 error(s), 0 warning(s), 1 hint(s)
$ echo $?   # lint's own status
0
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (x) -> x > 1
Maximum Technique: Count
Reveal: stdout
```
```input
3
1
2
```
```output
2
```
```text
$ domain expansion: lint cl_filtcount.domain | tail -n +5
hint[clarity]: Filter followed by Count can be a single pass
  --> cl_filtcount.domain:3:1
   3 | Cursed Technique: Filter
     | ^^^^^^
  help: write `Maximum Technique: Count Matching` with the same Using: lambda
  note: the optimizer fuses this pair automatically; the hint is about source clarity

0 error(s), 0 warning(s), 1 hint(s)
$ echo $?   # lint's own status
0
```

### perf hints

Hints about cost that the optimizer could not remove.

A recursive `Domain Expansion` that cannot be memoized. The reason is one of:
it draws randomness; it uses a global that changes; a parameter's type cannot
be a memo key (Float is one).

```domain run
Domain Expansion "halve" (x: Float, k: Int) : Float
    if k = 0 then x else halve(x / 2.0, k - 1)

Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> halve(1.0, n)
Reveal: stdout
```
```input
3
```
```output
[0.125]
```
```text
$ domain expansion: lint perf_memo.domain | tail -n +5
hint[perf]: Domain Expansion halve is recursive but not memoized: its parameter x is Float, which cannot be a memo key
  --> perf_memo.domain:1:1
   1 | Domain Expansion "halve" (x: Float, k: Int) : Float
     | ^^^^^^
  help: every call runs its body again; a recursion that revisits the same arguments can take exponential time

0 error(s), 0 warning(s), 1 hint(s)
$ echo $?   # lint's own status
0
```

An accumulator update that still copies (pass `markLinearAccumulators`
declined). The message names the builtin, the loop and the reason, and the
help and notes say what to change:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert List to Integers
Cursed Technique: Apply
    Using: (xs) -> tuple(xs, emptymap(0, 0), 0)
Simple Domain: While
    Using: (s) -> item(s, 2) < 40
    Cursed Technique: Apply
        Using: (s) -> consider m as insert(item(s, 1), item(s, 2), 1) in
                      tuple(item(s, 0), m, item(s, 2) + size(item(s, 1)))
Cursed Technique: Apply
    Using: (s) -> size(item(s, 1))
Reveal: stdout
```
```input
1
2
3
```
```output
10
```
```text
$ domain expansion: lint perf_declined.domain | tail -n +5
hint[perf]: `insert` copies the whole collection on every pass through While — the accumulator is read again after this update, so the copy is observed
  --> perf_declined.domain:9:43
   9 |         Using: (s) -> consider m as insert(item(s, 1), item(s, 2), 1) in
     |                                           ^
  help: bind the other fields to names *before* this update, then build the result from those names
  note: the rule is "nothing reads the accumulator after the write", and it does not distinguish a read of one field from a read of another
  note: if the later read is genuinely of the value before this update, the copy is required and there is nothing to change

0 error(s), 0 warning(s), 1 hint(s)
$ echo $?   # lint's own status
0
```

A stage whose rewrites are stood down because it reads a global that is
written after its declaration:

```domain run
Cursed Energy: stdin
Cursed Object: n As 10
Shikigami: Ints
Cursed Technique: Map Each
    Using: (x) -> x + n
Cursed Tool: n Of Count
Cursed Technique: Map Each
    Using: (x) -> x + n
Maximum Technique: Sum
Reveal: stdout
```
```input
1
2
3
```
```output
45
```
```text
$ domain expansion: lint perf_global.domain | tail -n +5
hint[perf]: Map Each touches `n`, which something writes after it is declared, so its rewrites (fusion, algorithm substitution, expression simplification) are stood down
  --> perf_global.domain:4:1
   4 | Cursed Technique: Map Each
     | ^^^^^^
  help: a stage reading a global that changes is not a pure function of its input, so the optimizer leaves it alone. A global nothing writes after it is declared costs its readers nothing, so the fix is usually to stop writing it — or to move the work that does not need it into a stage of its own

hint[perf]: Map Each touches `n`, which something writes after it is declared, so its rewrites (fusion, algorithm substitution, expression simplification) are stood down
  --> perf_global.domain:7:1
   7 | Cursed Technique: Map Each
     | ^^^^^^
  help: a stage reading a global that changes is not a pure function of its input, so the optimizer leaves it alone. A global nothing writes after it is declared costs its readers nothing, so the fix is usually to stop writing it — or to move the work that does not need it into a stage of its own

0 error(s), 0 warning(s), 2 hint(s)
$ echo $?   # lint's own status
0
```

## The compiler's opinions

Beyond "it works" and "it does not", the compiler has a view on how a program
is written, and acts on it in one of two ways:

1. **If it can make the program faster without changing anything the program
   can observe, it does, silently.** The [optimizer](optimizer.md) rewrites on
   every run and build; `--explain` lists what it did. Among its rewrites:
   invariant work moved out of a per-element lambda (`sort(all)` computed once
   instead of per element), a `contains` over a fixed list turned into a set
   lookup, `contains(keys(m), k)` into `haskey(m, k)`, `length(sort(xs))` into
   `length(xs)`, a Text built by `acc + …` in a `Fold` into one buffer.
2. **If it cannot, it warns** (`warning[perf]`), saying what the program pays,
   what to write instead, and — in a note — why it did not make the change
   itself. These warnings are the *opinions* (`diag/opinions.go`). They never
   stop a program. Lint prints them with the other warnings.

The perf *hints* above — a stage stood down for reading a global something
writes, an update that keeps its copy, a recursion that cannot be memoized —
are shown only by lint: they are prices for a choice the program made, and a
program built on globals has dozens of them.
`domain run` and `domain build` print them to stderr before running or
building, followed by one count line:

```text
N performance note(s) — the program runs either way; --quiet hides them
```

They are printed only when the optimizer is on: `--quiet` or `--no-optimize`
hides them.

| Opinion | When |
|---|---|
| "`EXPR` does not depend on the element, but this STAGE computes it again for every one" | `hoistInvariants` declined: the expression can fail, the lambda is shared, or the type is unknown. The set variant reads "`contains` scans all of `X`…". |
| "`first(sort(xs))` sorts the whole list to read the smallest element" (also `last`, `item(…, 0)`) | a sort used to read one end |
| "`first(reverse(xs))` copies the whole list, reversed, to read one end of it" | a reverse used to read one end |
| "this All Pairs tries every combination — O(n²)" (O(n³) for Combinations 3) | a pair or triple scan in Mode First or Count whose target is not a literal |

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider all Of Itself
    Using: (x) -> x + max(all)
Reveal: stdout
```
```input
3
1
2
```
```output
[6, 4, 5]
```
```text
$ domain expansion: lint op_hoist.domain | tail -n +5
warning[perf]: `max(all)` does not depend on the element, but this Map Each computes it again for every one
  --> op_hoist.domain:5:23
   5 |     Using: (x) -> x + max(all)
     |                       ^^^^^^^^
  help: compute it once for the stage — `Consider once As max(all)` — and use `once`
  note: the compiler moves work like this out of the loop itself only when it cannot fail. This can — on an empty list, for one — and computed up front it would fail even when the stage has no elements to run on

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> first(sort(xs))
Reveal: stdout
```
```input
3
1
2
```
```output
1
```
```text
$ domain expansion: lint op_sortfirst.domain | tail -n +5
warning[perf]: `first(sort(xs))` sorts the whole list to read the smallest element — O(n log n) for an O(n) question
  --> op_sortfirst.domain:4:20
   4 |     Using: (xs) -> first(sort(xs))
     |                    ^^^^^^^^^^^^^^^
  help: for a list of numbers, write `min(xs)`
  note: the compiler makes this swap itself when the list is a plain name, keeping the empty-list error as it was; spelled any other way it stays as written, because the two report different errors and it does not change what a program says when it fails

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> first(reverse(xs))
Reveal: stdout
```
```input
3
1
2
```
```output
2
```
```text
$ domain expansion: lint op_revfirst.domain | tail -n +5
warning[perf]: `first(reverse(xs))` copies the whole list, reversed, to read one end of it
  --> op_revfirst.domain:4:20
   4 |     Using: (xs) -> first(reverse(xs))
     |                    ^^^^^^^^^^^^^^^^^^
  help: write `last(xs)`
  note: the compiler makes this swap itself when the list is a plain name, keeping the empty-list error as it was; spelled any other way it stays as written, because the two report different errors and it does not change what a program says when it fails

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: All Pairs
    Consider target Of (xs) -> first(xs)
    Mode: Count
    Using: (a, b) -> a + b = target
Reveal: stdout
```
```input
5
1
4
3
2
```
```output
2
```
```text
$ domain expansion: lint op_pairs.domain | tail -n +5
warning[perf]: this All Pairs tries every combination — O(n²) — because its target `target` is not a number written in the program
  --> op_pairs.domain:3:1
   3 | Domain Expansion: All Pairs
     | ^^^^^^
  help: with the target written as an integer literal, the compiler runs this as an O(n) hash scan instead; if the target is a constant, write it in
  note: the hash scans are specialised on the target at compile time, so one that is only known when the program runs keeps the scan as written

0 error(s), 1 warning(s), 0 hint(s)
$ echo $?   # lint's own status
0
```

How `run` shows them, and how `--quiet` hides them:

```sh
$ domain run op_sortfirst.domain < op_sortfirst.input
warning[perf]: `first(sort(xs))` sorts the whole list to read the smallest element — O(n log n) for an O(n) question
  --> op_sortfirst.domain:4:20
   4 |     Using: (xs) -> first(sort(xs))
     |                    ^^^^^^^^^^^^^^^
  help: for a list of numbers, write `min(xs)`
  note: the compiler makes this swap itself when the list is a plain name, keeping the empty-list error as it was; spelled any other way it stays as written, because the two report different errors and it does not change what a program says when it fails

1 performance note(s) — the program runs either way; --quiet hides them

1
$ domain run op_sortfirst.domain --quiet < op_sortfirst.input
1
$ domain run op_sortfirst.domain --no-optimize < op_sortfirst.input
1
```

## domain expansion: fix

**Synopsis.** `domain expansion: fix FILE`

**What it does.** Runs the same analysis as lint, applies every confident fix
(repeating until no more apply), saves the original as `FILE.bak` (keeping the
file's permission bits) and writes the fixed program to `FILE`.

**Output.**

- `FILE: nothing to fix` when there are no errors. Exit 0. Warnings are not
  fixed.
- `FILE: no automatic fixes available; N error(s) need a human:` followed by
  each error. Exit 1. The file is not touched.
- `FILE: applied N fix(es) (original saved as FILE.bak)`, then for each fix
  `  line L: <message>` and `          → <help>`. If errors remain:
  `N error(s) could not be fixed automatically:` followed by each one, and
  exit 1. Otherwise exit 0.

A chain of two fixes on one line. The first moves `All Pairs` to the keyword
lint suggests, which is still wrong, and the second moves it again:

```sh
$ cat pairs.domain
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: All Pairs
    Consider target Of (xs) -> first(xs)
    Mode: Count
    Using: (a, b) -> a + b = target
Reveal: stdout
$ domain expansion: lint pairs.domain | tail -n +5
error[name]: unknown operation "All Pairs" under "Cursed Technique"
  --> pairs.domain:3:1
   3 | Cursed Technique: All Pairs
     | ^^^^^^^^^^^^^^^^
  help: "All" is a Maximum Technique operation — write `Maximum Technique: All Pairs`
  note: operations available under "Cursed Technique": Apply, Chunk, Drop While, Enumerate, Extract Integers, Filter, Filter Entries, Find Cells, Flatten, Flip Grid, Iterate, Map Cells, Map Each, Map Elements, Map Keys, Map Nodes, Map Values, Map Weights, Match Pattern, Pad Grid, Pairs, Partition, Ragged Columns, Range, Rotate Grid, Scan, Split, Split Each, Split Fields, Subgrid, Take Item, Take While, Transpose, Unfold, Unique, Window
  fix: auto-fixable — run `domain expansion: fix`

error[name]: unknown operation "All Pairs" under "Maximum Technique"
  --> pairs.domain:3:1
   3 | Maximum Technique: All Pairs
     | ^^^^^^^^^^^^^^^^^
  help: "All Pairs" is a Domain Expansion operation — write `Domain Expansion: All Pairs`
  note: operations available under "Maximum Technique": All, Any, Count, Count By, Count Cells, Count Matching, Difference, Find, Find Cycle, Find Index, Fold, Group By, Intersect, Join, Max, Max By, Merge Ranges, Min, Min By, Product, Product By, Reduce, Select Top K, Sum, Sum By, Sum Each Group, Union
  fix: auto-fixable — run `domain expansion: fix`

warning[perf]: this All Pairs tries every combination — O(n²) — because its target `target` is not a number written in the program
  --> pairs.domain:3:1
   3 | Domain Expansion: All Pairs
     | ^^^^^^
  help: with the target written as an integer literal, the compiler runs this as an O(n) hash scan instead; if the target is a constant, write it in
  note: the hash scans are specialised on the target at compile time, so one that is only known when the program runs keeps the scan as written

2 error(s), 1 warning(s), 0 hint(s)
2 error(s) are auto-fixable — run `domain expansion: fix pairs.domain`
$ domain expansion: fix pairs.domain
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  反転術式・REVERSE CURSED TECHNIQUE
  negative turned positive — wounds close.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
pairs.domain: applied 2 fix(es) (original saved as pairs.domain.bak)
  line 3: unknown operation "All Pairs" under "Cursed Technique"
          → "All" is a Maximum Technique operation — write `Maximum Technique: All Pairs`
  line 3: unknown operation "All Pairs" under "Maximum Technique"
          → "All Pairs" is a Domain Expansion operation — write `Domain Expansion: All Pairs`
$ echo $?
0
$ diff pairs.domain.bak pairs.domain
3c3
< Cursed Technique: All Pairs
---
> Domain Expansion: All Pairs
$ domain run pairs.domain --quiet < pairs.input
2
```

Some errors fixed, some left:

```sh
$ cat mixed.domain
Cursed Energy: stdin
Shikigami: Intz
Maximum Technique: Sum
Maximum Technique: Count
Reveal: stdout
$ domain expansion: fix mixed.domain | tail -n +5
mixed.domain: applied 1 fix(es) (original saved as mixed.domain.bak)
  line 2: unknown Shikigami "Intz"
          → did you mean "Ints"?

1 error(s) could not be fixed automatically:

error[type]: Count expects a List input, got Int
  --> mixed.domain:4:1
   4 | Maximum Technique: Count
     | ^^^^^^^
  note: the value flowing into this line is Int, but Count needs a List input

$ echo ${PIPESTATUS[0]}
1
$ cat mixed.domain
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum
Maximum Technique: Count
Reveal: stdout
```

Nothing to fix, and nothing fixable:

```sh
$ domain expansion: fix clean.domain | tail -n +5
clean.domain: nothing to fix
$ domain expansion: fix type2.domain | tail -n +5
type2.domain: no automatic fixes available; 1 error(s) need a human:

error[type]: Count expects a List input, got Int
  --> type2.domain:4:1
   4 | Maximum Technique: Count
     | ^^^^^^^
  note: the value flowing into this line is Int, but Count needs a List input

$ echo ${PIPESTATUS[0]}
1
```

## domain expansion: optimize

**Synopsis.** `domain expansion: optimize FILE`

**What it does.**

1. If the program has errors, prints
   `FILE: cannot optimize a broken program — N error(s):`, the errors, and
   `run `domain expansion: fix FILE` first`. Exit 1.
2. Applies source rewrites (`diag.OptimizeSource`, `diag/optimize.go`) one at
   a time until none applies. If any applied, saves `FILE.bak` and rewrites
   `FILE`, printing `FILE: rewrote the source (N change(s), original saved as FILE.bak)`
   and one `  line L: <description>` per change. Otherwise prints
   `FILE: no source-level rewrites apply`.
3. Prints `IR optimizations applied on every run/build (N):` and the explain
   messages the optimizer produces for the (rewritten) program, or
   `no further IR optimizations apply`.
4. If some accumulator updates still copy, prints
   `accumulator updates that still copy (N):`, one line per update with the
   short reason, and `run `domain expansion: lint FILE` for what to change`.

Exit status 0 unless the program is broken or a file cannot be read or
written.

**The source rewrites**, in priority order:

| Rewrite | Printed description |
|---|---|
| A Sort immediately followed by another Sort | `removed a redundant Sort (the following Sort's ordering wins)` |
| Sort followed by Reverse | `fused Sort + Reverse into one Descending sort` (or `Ascending`) |
| `Consider NAME Of Apply` with `Using: (l) -> l` | `replaced the identity Apply naming "NAME" with `Of Itself`` |
| Statements after the final Reveal | `removed dead code after the final Reveal` |
| A Channel nothing reads | `removed unused Channel "NAME"` |

One program with four rewrites:

```sh
$ cat prog.domain
Cursed Energy: stdin
Shikigami: Ints
Channel "spare":
    Maximum Technique: Max
Domain Expansion: Quicksort
Domain Expansion: Quicksort
Reverse Cursed Technique: Reverse
Cursed Technique: Map Each
    Using: (x) -> x * 10
Maximum Technique: Count
Reveal: stdout
Cursed Technique: Apply
    Using: (n) -> n + 1
$ domain run prog.domain --quiet < prog.input
3
$ domain expansion: optimize prog.domain
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  黒閃・BLACK FLASH
  struck within 0.000001 seconds of convergence.
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
prog.domain: rewrote the source (4 change(s), original saved as prog.domain.bak)
  line 5: removed a redundant Sort (the following Sort's ordering wins)
  line 5: fused Sort + Reverse into one Descending sort
  line 10: removed dead code after the final Reveal
  line 3: removed unused Channel "spare"

IR optimizations applied on every run/build (2):
  Domain rewrote Sort + Map Each + Count → Map Each + Count (every stage after the Sort works one element at a time, so its ordering never reaches the result). Guaranteed hit.
  Domain rewrote Map Each + Count → Count (mapping preserves length). Guaranteed hit.
$ cat prog.domain
Cursed Energy: stdin
Shikigami: Ints
Domain Expansion: Quicksort, Descending
Cursed Technique: Map Each
    Using: (x) -> x * 10
Maximum Technique: Count
Reveal: stdout
$ domain run prog.domain --quiet < prog.input
3
```

The identity Apply:

```sh
$ cat ident.domain
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider all Of Apply
        Using: (l) -> l
    Using: (x) -> x + length(all)
Reveal: stdout
$ domain expansion: optimize ident.domain | tail -n +5
ident.domain: rewrote the source (1 change(s), original saved as ident.domain.bak)
  line 4: replaced the identity Apply naming "all" with `Of Itself`

no further IR optimizations apply
$ cat ident.domain
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider all Of Itself
    Using: (x) -> x + length(all)
Reveal: stdout
```

A program with an accumulator update that still copies, and a broken
program:

```sh
$ domain expansion: optimize declined.domain | tail -n +5
declined.domain: no source-level rewrites apply
no further IR optimizations apply
accumulator updates that still copy (1):
  line 9: `insert` in While — the accumulator is read after it
run `domain expansion: lint declined.domain` for what to change
$ domain expansion: optimize broken.domain | tail -n +5
broken.domain: cannot optimize a broken program — 1 error(s):

error[type]: Count expects a List input, got Int
  --> broken.domain:4:1
   4 | Maximum Technique: Count
     | ^^^^^^^
  note: the value flowing into this line is Int, but Count needs a List input

run `domain expansion: fix broken.domain` first
$ echo ${PIPESTATUS[0]}
1
```

## Exit codes

The same convention as the rest of the CLI: `0` success (for `lint`, warnings
and hints still exit 0, so it is CI-friendly); `1` errors found, `fix` left
errors it could not fix, `optimize` refused a broken program, or a file could
not be read or written; `2` a usage error (unknown expansion command, missing
file, a flag).
