# Proposal: classes, objects and custom Domain Expansions

Branch: `oop-changes`. Status: proposal only, nothing implemented.
Keywords and the open questions were settled with Rhys on Dec 15, 2026
(see "Decisions" at the end).

## The short version

Domain can get classes, methods, class methods, class variables, objects as a
type, and user-written Domain Expansions **without giving up the thing that
makes it work: every value is an immutable value whose type is known before
the program runs.** The recommended design is:

1. **Custom Domain Expansions are real functions**, the first ones Domain has.
   Each is compiled once, can be called from any lambda (`ways(n)`) or as a
   pipeline stage (`Domain Expansion: ways`), may call itself, and is
   memoized automatically when it is recursive and pure. Because a Domain Expansion already
   means "the compiler owes you the result, not the method", memoizing is a
   faithful reading of the keyword rather than a trick.
2. **A class (keyword: `Lineage`) is a named record type.** It reuses
   the record machinery that already runs everywhere (field access, `with`,
   printing, keys, Go structs in compiled programs) and adds a name, so a
   `Point` is a different type from a `Vector` with the same fields.
3. **Methods (`Innate Technique`) are custom Domain Expansions that live in
   a Lineage** and get an implicit `self`. Class methods (`Hereditary
   Technique`) are the same without `self`. Instance variables are `Trait`s.
   Class variables (`Heirloom`) are globals under the Lineage's name and
   follow the rules globals already have. An object is an *Incarnation* of its
   Lineage, and `Incarnate:` turns records into one. Members behind a
   `Curtain` are private to the Lineage.
4. **`Cursed Technique: Switch`** picks one of several sub-pipelines by
   testing the current value. It is independent of the rest and small.

Build it in five stages: Switch first, because it is small and stands alone,
then functions, because methods are built on them and functions alone close
the "no recursion" gap in `docs/aoc-gaps.md`.

## What Domain has today, and why it shapes the design

These are the facts the design has to respect. Each was read from the code on
`main` at `44cde9d`.

- **There are no function values anywhere.** `Consider f As (x) -> …` is
  inlined at each call by beta-reduction (`prims/locals.go`, `inlineCall`),
  and a Shikigami call is replaced by its body (`prims/shikigami.go`). That is
  why recursion is refused: an inlined recursive definition never finishes
  expanding.
- **Expression calls only reach builtins.** `typecheck.callType` and
  `eval.evalCall` both start with "only builtin functions can be called", and
  `codegen.compileCall` emits Go for builtins only.
- **The parser already reads method-call syntax.** `p.dist(q)` parses today
  as a `CallExpr` whose `Fn` is a `FieldAccess` (`parser/expr.go`), and is
  then refused by the type checker. No new tokens are needed.
- **Records are structural.** `ir.Type` for `KRecord` is its list of fields;
  two records with the same fields are the same type. At runtime a record is
  `ir.RecordValue`; in a compiled program it is a Go struct named by its
  canonical field list (`codegen/types.go`).
- **Every value is immutable.** Updates (`with`, `insert`, `:=` on a local or
  global) produce new values. `Explore`'s visited set, Map keys, `=` comparing
  contents, Parts starting from the same globals, and the optimizer's
  in-place-update proof (`optimizer/linear.go`) all depend on this.
- **Expression walkers fail silently on new node kinds.** The comment on
  `ast.CallExpr.Braced` records why record literals were desugared to a
  `record(…)` call instead of getting their own node: walkers such as
  `rewriteExpr`, `collectIdents` and `renameIdents` fall through on a node they
  do not know, with no compile error. There are 42 `case *ast.CallExpr` arms
  across 17 files. The design below adds **no new expression node**; every new
  construct is a `CallExpr` or a `FieldAccess`, shapes every walker handles.
- **Two backends must agree.** The interpreter (`eval`, `interp`) and the Go
  code generator (`codegen`) are held to identical output, down to error
  wording, by differential tests. Everything here needs both.
- **The playground is the interpreter compiled to WebAssembly**, so anything
  the interpreter can do, the playground can do. Nothing proposed here needs a
  subprocess.

## Part 1: custom Domain Expansions that act as functions

### Options considered

| | A. Real functions (recommended) | B. Inlined, like `Consider … As` | C. Pipeline-bodied functions |
|---|---|---|---|
| What a definition is | an expression body compiled once | a lambda pasted into each call | a sub-pipeline run per call |
| Recursion | yes | no, same wall as Shikigami | yes, but slow |
| Memoization | automatic when pure | not applicable | possible |
| New runtime machinery | a function table and a call | none | a function table plus per-call pipeline runs |
| What it adds over today | a lot: recursion, memo, sharing across statements | little: a program-wide `Consider As` | recursion, at a high per-call cost |

**B** is cheap but gives almost nothing a `Consider … As` helper does not.
**C** reads well for some problems but each call runs a whole sub-pipeline,
types are harder to state, and it overlaps with Shikigami. **A** is the one
that changes what Domain can express.

### Proposed syntax

A definition sits beside Shikigami definitions, anywhere in the file. The
quoted name is a single identifier because it is also how the function is
called inside expressions. Every parameter and the result are typed, as a
Shikigami signature is, because there are no type variables.

```text
Domain Expansion "ways" (n: Int) : Int
    if n < 0 then 0
    else if n = 0 then 1
    else ways(n - 1) + ways(n - 2) + ways(n - 3)
```

The body is one expression, written across lines the same way a long `Using:`
lambda already can, with `consider … in` for local names. `Consider … As`
lines may sit at the top of the body for constants and helpers, as they do on
a statement.

**Called from a lambda**, like a builtin:

```text
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Sum By
    Using: (n) -> ways(n)
Reveal: stdout
```

**Called as a pipeline stage**, the current value is the first argument and
the rest are named arguments, the way Shikigami parameters are passed:

```text
Domain Expansion "climb" (grid: Grid<Int>, limit: Int) : Int
    ...

Cursed Energy: stdin
Shikigami: Digit Grid
Domain Expansion: climb
    limit: 3
Reveal: stdout
```

### Rules

- **Recursion is allowed**, directly and through other expansions. A depth cap
  (say 100,000 calls deep) turns a runaway recursion into a clear error naming
  the expansion, rather than a Go stack overflow, in both backends and the
  playground.
- **Recursive pure expansions are memoized automatically.** An expansion is pure when its body, and
  every expansion it calls, writes no global, reads no global that anything
  writes, and draws no randomness. The optimizer already computes exactly this
  for stages (`optimizer/globals.go`, `impure`; `ast.HasNondeterminism`), so
  the same test runs once per expansion, transitively over the call graph.
  The memo key is the argument tuple, using `ir.KeyOf`. Arguments that are not
  keyable (a `Float`, a `Grid`) switch memoization off for that expansion, and
  the linter says so. Only expansions that call themselves, directly or
  through other expansions, are memoized: for a small non-recursive body,
  hashing the arguments costs more than running it again, and a memo table
  for a function called with millions of different arguments only uses
  memory. `domain expansion: lint` reports which expansions are memoized.
- **An impure expansion is allowed but runs every time**, and `domain
  expansion: lint` names it, the same way it names stages that read written
  globals today.
- **Naming follows the Shikigami rule**: an expansion may not take the name of
  a builtin, an operation, a keyword, a loop kind or a vow. It also may not
  share a name with a global or a Channel.
- **A Shikigami may call an expansion; an expansion may not call a
  Shikigami**, because a Shikigami is a pipeline fragment and an expansion body
  is an expression. A pipeline body inside a lambda (an existing feature) is
  still available inside an expansion's body.
- **Libraries may hold expansions.** "A library holds Shikigami definitions
  and nothing else" becomes "Shikigami, Domain Expansions and Lineages". Prelude
  and imported expansions stay sealed off from the program's globals, as
  imported Shikigami are. The program's own expansions see the globals
  declared above their first call (decided Dec 15); one that writes a global
  or reads one that changes is not memoized.

### Where it touches the code

| Area | Change |
|---|---|
| `ast` | `ExpansionDef` (name, params, result type, binds, body); `Program.Expansions` |
| `parser` | `Domain Expansion "name"` (a STRING after the keyword) is a definition; `Domain Expansion: Python` stays a foreign block |
| `prims` | register definitions, naming checks, purity, pipeline-stage call node, imports, prelude sealing |
| `typecheck` | `callType`: look the name up in the program's expansion table before refusing |
| `eval` | `evalCall`: run the body in a fresh environment, with the memo and the depth cap |
| `optimizer` | treat an expansion call as opaque; as pure only when the expansion is pure (`impure`, hoisting, CSE, `pureStage`) |
| `codegen` | one Go function per expansion, plus a memo map when pure; the call is a plain Go call |
| `lsp`, `format`, `tidy`, `diag` | symbols, completion, hover types, `domain fmt` round-trip, lint for unused or impure expansions; tidy's "still resolves" check covers it |
| `docs` | `language.md`, `expressions.md`, `ref-expansions.md`, `aoc-gaps.md` (No recursion shrinks); drift tests |

A design point worth stating: the expansion table has to belong to the
program being resolved, not to package-level state, because the editor's
background analysis and the runner share front-end state (`frontEndMu` in
`CLAUDE.md`). `typecheck` already seeds lambda environments from resolver
state (`seedBindings`), which is the pattern to follow, carefully.

## Part 2: classes and objects as a type

### Options considered

| | A. Named records (recommended) | B. Reference objects | C. Pure sugar over records |
|---|---|---|---|
| Representation | a record type with a name | a new kind with identity and mutable fields | plain records; methods inlined |
| `Point` vs `{x, y}` | different types | different types | the same type |
| Mutation | returns a new object (`with`) | in place | returns a new object |
| Works with `Explore`, Map keys, `=`, Parts | yes, unchanged | no, each needs rethinking | yes |
| Methods can recurse | yes, via Part 1 | yes | no |
| Cost | medium | very large | small |

**B** is what "OOP" means in Java or Python, but in Domain it would break the
guarantees listed above: an object changed through one name would change
under another, so `Explore` could not key on states, Parts would leak into
each other, and the optimizer's in-place proof would no longer hold. **C** is
cheap but does not give "objects as a type" honestly, since a `Point` would
silently equal any record with the same fields. **A** keeps every guarantee
and is mostly reuse.

### Proposed syntax

The keywords below follow Domain's Jujutsu Kaisen theme and are the ones
Rhys picked (see "Decisions").

```text
Lineage "Point":
    Trait r: Int
    Trait c: Int

    Heirloom made As 0

    Innate Technique "step" (d: Text) : Point
        if d = "U" then with(self, "r", self.r - 1)
        else if d = "D" then with(self, "r", self.r + 1)
        else if d = "L" then with(self, "c", self.c - 1)
        else with(self, "c", self.c + 1)

    Innate Technique "manhattan" (other: Point) : Int
        abs(self.r - other.r) + abs(self.c - other.c)

    Hereditary Technique "parse" (t: Text) : Point
        consider xs as split(t, ",") in Point{r: toint(item(xs, 0)), c: toint(item(xs, 1))}
```

| Written | Means |
|---|---|
| `Lineage "Point":` | declares the class `Point` |
| `Trait r: Int` | an instance variable (a field). `Trait r: Int As 0` gives it a default |
| `Heirloom made As 0` | a class variable, shared by the Lineage. It is a global named `Point.made` |
| `Innate Technique "step" (…) : T` | a method: a Part 1 expansion with `self` bound to the object |
| `Hereditary Technique "parse" (…) : T` | a class method: a Part 1 expansion with no `self` |
| `Point{r: 1, c: 2}` | makes an object (an Incarnation of `Point`); fields with defaults may be left out |
| `Incarnate: Point` | a pipeline stage that turns the current record, or each record in a list, into Points |
| `p.r` | reads a field, as on any record |
| `p.step("U")` | calls a method |
| `Point.parse("3,4")` | calls a class method |
| `Point.made` | reads a class variable; `Point.made := Point.made + 1` writes it |
| `with(p, "r", 5)` | a copy of `p` with `r` changed, as on any record |

Used in a program:

```text
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (line) -> Point.parse(line)
Maximum Technique: Fold
    Seed: (ps) -> Point{r: 0, c: 0}
    Using: (far, p) -> if p.manhattan(Point{r: 0, c: 0}) > far.manhattan(Point{r: 0, c: 0}) then p else far
Reveal: stdout
```

### Objects as a type

A Lineage name is a type everywhere a type is written: Shikigami signatures,
expansion parameters and results, inside other types (`List<Point>`,
`Map<Point, Int>`, `Set<Point>`), and in error messages.

- **Equality** compares the Lineage and then the fields, as records do today.
- **Keyable** when every field is keyable, so objects work as Map keys, Set
  elements and `Explore` states.
- **Ordered only if the Lineage says how.** Records are not ordered, because
  their fields have names rather than positions. A Lineage can opt in with an
  ordering line, which makes `Sort`, `Min By`, `<` and the rest work:

  ```text
  Lineage "Point":
      Trait r: Int
      Trait c: Int
      Order By: (p) -> tuple(p.r, p.c)
  ```

- **Prints with its name**, `Point{r: 1, c: 2}`, so output says what it is.
  Plain records keep printing as they do now, so no existing expected output
  changes.
- **Converting into a Lineage**: `Incarnate: Point` turns a record with
  matching fields (what `Match Pattern` produces), or each record in a list,
  into Points. With a `Using:` lambda it builds each Point from each element
  instead, for input that is not already a record:

  ```text
  Shikigami: Lines
  Incarnate: Point
      Using: (line) -> Point.parse(line)
  ```
- **Passed to a Shikigami**: still only as the current value, since a
  Shikigami parameter is substituted as a literal. Expansions take objects as
  parameters freely.

### Private members: `Curtain`

Members indented under `Curtain:` inside a Lineage can be used only by that
Lineage's own Innate and Hereditary Techniques:

```text
Lineage "Counter":
    Trait n: Int As 0
    Curtain:
        Trait seen: Set<Int> As emptyset(0)
        Innate Technique "remember" (x: Int) : Counter
            with(self, "seen", insert(self.seen, x))
    Innate Technique "add" (x: Int) : Counter
        if contains(self.seen, x) then self
        else with(self.remember(x), "n", self.n + 1)
```

- Reading, `with`-ing or calling a curtained member from outside the Lineage
  is a type error that names the member and the Lineage.
- `Point{…}` written outside the Lineage cannot set a curtained Trait, so
  every curtained Trait needs a default, or the Lineage gives a Hereditary
  Technique to build one.
- Curtained Traits still take part in equality, keys and ordering, and still
  print, because `Reveal` output is the answer and hiding part of it would be
  surprising. This is the one choice here worth a second look.
- The check is in `typecheck` only. Nothing changes at run time, so it costs
  nothing in either backend.

### Mutation and "setters"

Objects are values. A method that "changes" the object returns a new one, and
the caller keeps it the way Domain keeps any changing value: in a `Fold`
accumulator, a loop's current value, a `:=` local or a global. This is the one
place Domain's OOP will feel different from Python's, and it is deliberate.

### Where it touches the code

| Area | Change |
|---|---|
| `ir` | `Type` gains a `Name` for `KRecord`; `Equal`, `String`, `canonicalKey`, `DeepEqual`, `KeyOf`, ordering and printing take it into account; `RecordValue` carries the Lineage name for printing and equality |
| `ast`, `parser` | `ClassDef` and its members; `Lineage "Name":` blocks; class names in written types (`parser/types.go`); `Point{…}` desugars to a `record(…)` call carrying the name, like `{…}` does now |
| `prims` | the Lineage table, `lowerTypeExpr` resolving names, constructors and defaults, the `Incarnate` stage, class variables as namespaced globals, naming rules |
| `typecheck` | `fieldType` on named records; `callType` dispatching `p.m(…)` on the receiver's static type and `Point.m(…)` on the Lineage; `Order By` for ordering |
| `eval` | method and class-method calls (through Part 1's call path) |
| `codegen` | one Go struct per Lineage named after it; methods and class methods as Go functions; class variables as globals |
| `optimizer` | class-variable writes count as global writes, which the existing purity rules already handle |
| tooling and docs | fmt, lsp (field and method completion after `.`), lint, `tojson` keeps working, `data-model.md` gains a Lineage type, new language section |

## Part 3: what the two parts unlock together

**Self-referential Lineages, meaning trees.** `docs/aoc-gaps.md` calls "no
recursive data" the one limit with no general workaround. A named type can
refer to itself by name, which a structural type cannot:

```text
Lineage "Tree":
    Trait value: Int
    Trait kids: List<Tree>

    Innate Technique "total" () : Int
        self.value + Tree.sumfrom(self.kids, 0)

    Hereditary Technique "sumfrom" (ts: List<Tree>, i: Int) : Int
        if i >= length(ts) then 0
        else item(ts, i).total() + Tree.sumfrom(ts, i + 1)
```

This is worth doing but it is the riskiest stage, so it is last and separate.
Every piece of code that walks a type recursively (`containsView`, the
keyable and ordered checks, `FormatValueTyped`, `canonicalKey`, codegen's
struct and helper generation, the JSON encoder) has to stop at a named type
instead of descending forever. The index-recursion above also shows the next
gap: without functions as arguments there is no `sum of kids by total`, which
a later proposal could address with method references.

## Part 4: `Cursed Technique: Switch`

A Switch tests the current value and runs one of several indented
sub-pipelines, the way a `Channel` already runs an indented sub-pipeline. The
classic Advent of Code use is the sample input needing different constants
from the real one:

```text
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Switch
    Case: (ls) -> length(ls) < 20
        Shikigami: Robots
            w: 11
            h: 7
    Otherwise:
        Shikigami: Robots
            w: 101
            h: 103
Reveal: stdout
```

### Rules

- **`Case:` takes a lambda from the current value to `Bool`**, followed by its
  indented arm. Tests run in order, the first true one wins, and only its arm
  runs. Tests may read globals and earlier Channels like any lambda.
- **`Otherwise:`** runs when no test passes. It may be left out only when every
  arm keeps the value's type, and then a value that passes no test goes on
  unchanged.
- **Every arm ends at the same type**, which is the type after the Switch. A
  mismatch is a type error that names each arm and the type it ends at.
- **Arms are ordinary pipelines**: Shikigami, loops, Channels (visible only
  inside that arm), custom expansions once Stage 1 lands. A `Part` inside an
  arm is refused, because the set of answers a program gives must not depend
  on its input.
- **Per-element choices stay as they are.** Choosing per item is already
  `if … then … else` inside a `Using:` lambda; a Switch is for when the
  branches are whole pipelines.

### Where it touches the code

| Area | Change |
|---|---|
| `ast`, `parser` | a Switch statement holding `Case` and `Otherwise` arms, each a sub-pipeline, parsed the way `Channel` bodies are |
| `prims`, `typecheck` | resolve each arm on the incoming type; check that the arms agree |
| `eval` | run the tests in order, then the chosen arm |
| `codegen` | an `if … else if … else` chain around the compiled arms |
| `optimizer` | each arm is optimized as its own pipeline; nothing fuses across the Switch; a Switch is impure if any test or arm is |
| tooling and docs | fmt, lsp, lint and tidy learn the block (tidy leaves arms alone until taught); `ref-transforms.md` and `language.md` sections |

## What this costs

These are estimates from how the existing features behave, not measurements.

- **Programs that use none of this: no change.** Their speed and output stay
  the same. Parsing and checking gain a few table lookups.
- **Compiled programs using it run about as fast as hand-written Go.**
  Lineages become Go structs, techniques and expansions become Go functions,
  memo tables are Go maps and a Switch is an `if` chain.
- **The interpreter (`domain run`, the playground) is where calls cost
  something.** A custom expansion call costs about what a lambda call costs
  today, more than a builtin. Memoizing hashes the arguments on every call,
  which is why only recursive expansions are memoized. A recursion deeper than
  the cap stops with an error rather than running on.
- **Memory.** Memo tables last for the whole run. For Advent of Code sizes
  that is small; a program that memoizes millions of distinct arguments will
  notice it.
- **Trees (Stage 4).** Printing a tree, comparing two trees or using one as a
  key walks the whole tree, so those cost time in proportion to its size.
- **Development time.** Each stage is built twice (interpreter and compiler)
  with differential tests, so the full test suite, already several minutes,
  grows, likely by a minute or two over the whole branch. Each stage needs its
  docs pages for the drift tests, the website docs need a pass after the
  branch merges, and PRD is synced at each merge to `main`.
- **A bigger language.** Seven new keywords (`Lineage`, `Trait`, `Heirloom`,
  `Innate Technique`, `Hereditary Technique`, `Incarnate`, `Curtain`) plus
  `Switch`, `Case` and `Otherwise`. fmt, lsp, lint and tidy each have to learn
  them.
- **The playground download** grows slightly with the new code.
- **Money: none.** Everything uses the Go standard library; no new
  dependencies or services.

## Recommended plan

| Stage | What ships | Rough size | Main risk |
|---|---|---|---|
| 0. `Cursed Technique: Switch` | Case and Otherwise arms, type check across arms, both backends, tooling, docs | roughly 800 to 1,500 lines | optimizer passes that assume a straight pipeline |
| 1. Custom Domain Expansions | definitions, lambda calls, pipeline-stage calls, recursion with a depth cap, memo when recursive and pure, both backends, tooling, docs | largest stage, roughly 2,500 to 4,000 lines with tests | optimizer purity and interpreter/compiler parity |
| 2. Lineages with fields | named records, constructors and defaults, type names everywhere, printing, keys, `Order By`, `Incarnate` | roughly 1,500 to 2,500 lines | every `KRecord` and type-equality path has to respect the name |
| 3. Innate and Hereditary Techniques, Heirlooms, Curtain | dispatch on the receiver, `self`, `Point.m(…)`, Heirlooms as globals, private members | roughly 1,500 to 2,000 lines | dispatch needs types, so it lives in typecheck and eval, not in the resolver's untyped rewrite |
| 4. Self-referential Lineages (in scope for this branch) | trees and other recursive data | roughly 1,500 to 3,000 lines | infinite recursion in type walkers |
| Later, if wanted | inheritance or interfaces; methods as arguments | not sized | subtyping clashes with `List<T>`, keys and equality |

The sizes are rough, from how big the comparable existing features are
(`prims/shikigami.go`, `prims/locals.go`, the record support across `ir`,
`typecheck`, `eval` and `codegen`), and include tests and docs. Each stage
ends with `go test ./...` passing, the docs drift tests passing, and examples
in `examples/` run through both backends. Each stage is usable on its own.

Inheritance is left out on purpose. Domain's types have no subtyping, and
adding it would ripple through `List<T>`, Map keys, equality and the
optimizer. What people usually want from inheritance here (shared fields and
shared methods) can be revisited once Stages 1 to 3 are in use.

## Risks and how the plan handles them

- **Silent walker fall-through.** No new expression node; method calls,
  class-method calls, constructors and class variables are all `CallExpr` or
  `FieldAccess`. A test should still walk a program using every new form
  through each of the 17 walker files.
- **Optimizer correctness.** A pass that treats an expansion call as a pure
  builtin when it is not could hoist or merge it. The purity of each expansion
  is computed once and consulted wherever `impure` and `HasNondeterminism` are
  today. Calls are never inlined by the optimizer in Stage 1.
- **Interpreter and compiler drift.** Memoization, the depth cap's error text,
  and printing with Lineage names need differential tests from the start.
- **Shared front-end state.** The expansion and Lineage tables belong to one
  resolved program, so the editor's background analysis cannot see a stale
  table from the program being run.
- **Name clashes with future builtins.** A user expansion named `cycle` breaks
  the day a builtin `cycle` is added. The Shikigami rule (refuse at the
  definition) already accepts that trade-off; the same rule applies.
- **Deep recursion in the playground.** The depth cap protects the browser
  tab the same way it protects the command line.
- **PRD.** All work happens on DEV's `oop-changes`; PRD is synced only when a
  stage is merged to `main`, as `CLAUDE.md` describes.

## Decisions (Dec 15, 2026)

1. **Names.** Class `Lineage`; instance variable `Trait`; class variable
   `Heirloom`; method `Innate Technique`; class method `Hereditary
   Technique`; an object is an *Incarnation* of its Lineage, and the
   `Incarnate:` stage makes them; private members go under `Curtain:`.
   `Domain Expansion "name"` stays the keyword for a standalone function.
2. **Value semantics: yes.** Objects are immutable values and a "setter"
   returns a new object.
3. **Memoization: automatic.** Refined here to recursive pure expansions, for
   the speed and memory reasons above.
4. **Pipeline-stage calls: yes.**
5. **Trees (Stage 4): in scope for this branch.**
6. **`Cursed Technique: Switch`: added**, as Stage 0.

## Still open

- Should curtained Traits print? Proposed: yes.
- Should `Otherwise:` always be required in a Switch? Proposed: only when an
  arm changes the type.
