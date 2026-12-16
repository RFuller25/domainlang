# Primitive reference

Every operation in Domain is either a primitive (implemented in Go, listed
here) or a Shikigami composed from primitives. There are 107 primitives. Types
are checked at resolve time: each primitive states the input type it requires
and the output type it produces, and a mismatch is a positioned error before
anything runs.

Notation: `T`, `U`, `K` are type variables; "keyable" means `Int`, `Text`,
or a Tuple/Record/List built from keyable types (so points key Maps and Sets,
and so does a whole list). A `Float` is never keyable (the legal Map key / Set
element / Graph node / `Explore` state types). "Ordered" means `Int`, `Float`,
`Text`, or a tuple of them; a record is keyable but not ordered.
Lambda-consuming primitives infer their output types from the lambda body via
the type checker.

Every primitive is supported by **both** backends (interpreter and compiled
binary) with identical success output, each pinned by an interpreter-vs-binary
oracle test. See [compiler.md](compiler.md).

Each section on the reference pages has the same parts: a synopsis of how the
stage is written, a table of its input, output and arguments, a description
with the errors it can raise, its cost, and examples.

---

## The pages

The reference is one page per keyword class, because that is the division the
language already makes: a primitive's keyword tells you what kind of step it
is, and the classes are what a reader is choosing between.

| Page | Covers | Stages |
|---|---|---|
| [ref-sources.md](ref-sources.md) | `Cursed Energy` — reading the input | 1 |
| [ref-transforms.md](ref-transforms.md) | `Cursed Technique` over lists and text: splitting, mapping, filtering, windowing, parsing | 27 |
| [ref-transforms-grid.md](ref-transforms-grid.md) | `Cursed Technique` over `Grid`, `Sparse` and `Map`: cells, cropping, rotation, entries | 9 |
| [ref-coercions.md](ref-coercions.md) | `Channeled Energy` — changing a value's type | 11 |
| [ref-reductions.md](ref-reductions.md) | `Maximum Technique` — many values to one, and the channel consumers | 27 |
| [ref-expansions.md](ref-expansions.md) | `Domain Expansion` — named algorithms the optimizer may substitute: sorts, searches, graph algorithms, exact solvers, and foreign blocks | 29 |
| [ref-structure.md](ref-structure.md) | `Reverse Cursed Technique`, the output stage `Reveal` and `Binding Vow`; the other statements are in [language.md](language.md) | 3 |

Five more stages are recognised by a `From:` argument naming channels before
the registry is consulted, and are not counted above: Combine, Zip, Zip With,
Fold From and Difference From. They are on
[ref-reductions.md](ref-reductions.md#channel-consumers).

Every primitive is also in the site's **primitive index**, which is filterable
and links straight to the heading here that documents it. `domain doc <name>`
prints a primitive's signature, summary and first example from these pages.

Every primitive has at least two examples that run; they are executed against
their printed output in both optimizer modes and in both backends, so nothing
in them can drift from what the language does. Examples that show an error are
not run, and quote the message.

## Rules that apply to every stage

- **A line is a keyword, a colon, and a phrase.** The phrase is matched by
  words, not exactly: each stage looks for one or two characteristic words,
  without regard to case, so `Convert List to Integers` and
  `Convert Each List to Integers` are both Convert To Integers. Each section
  gives the words its stage looks for.
- **The keyword must be the stage's own.** `Cursed Technique: Join` is an error
  (`unknown operation "Join" under "Cursed Technique"; known operations: ...`),
  because Join is a `Maximum Technique:` stage. The keyword may instead be left
  off entirely, and it is then inferred from the phrase.
- **Modifiers** follow the phrase after a comma: `, Descending` (Sort, Sort By)
  and `, Sum` (Select Top K).
- **Named arguments** are indented under the line, one per line, as
  `Name: value`. A value is a number, a string, an identifier (`Mode: Left`) or
  a lambda `(x) -> ...`.
- **Integers in the phrase can be named instead**: `Window 3` or `Size: 3`. A
  named integer may also be a lambda over the current value, such as
  `Size: (xs) -> length(xs) / 2` (a
  [measured argument](ref-transforms.md#measured-arguments)). Writing the same
  argument both ways is an error: `Window: Size: is written twice — once in the
  phrase and once as Size:; keep one`. The same holds for separators (`By:`,
  `With:`) and for values whose type matters (`Seed:`, `Fill:`, `Default:`,
  `Mark:`, `Start:`, `Goal:`).
- **A one-parameter `Using:` can be an indented pipeline.** The element flows
  through the nested stages and the result is the lambda's value.
- **Sets and maps can go where lists go.** A `Set` is read in insertion order
  and a `Map` as `(key, value)` entries in insertion order. Stages that keep
  the input's shape (Filter, Unique, Take While, Drop While, Partition, Sort By,
  Merge Ranges) return a `List` for such input. A section says so where a stage
  takes a list only.
- **Keyable** types are needed by the stages that remember values (Unique,
  Count By, Group By, sets, map keys, graph nodes, Explore, Fast Forward,
  Evolve Counts, Find Cycle).
- **Mode names.** Every `Mode:` value, and the `Answer:` of Connected
  Components, is matched without regard to case (`Mode: left` is `Left`). An
  unknown one is an error that lists the valid ones.
- **Loop bound.** Unfold, the step form of Find Cycle and Fast Forward stop
  with an error after 1,000,000,000 steps rather than run for ever.
