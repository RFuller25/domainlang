# Expressions

The expression layer is the small, plain language written inside a `Using:`
lambda. The pipeline moves data from statement to statement; an expression
decides one detail about one element — which to keep, what to turn it into,
how to combine two of them. Expressions also appear in `Consider` bindings,
in global declarations, and in the bodies of Domain Expansions.

This page covers lambdas, operators, conditionals, naming and updating values,
and the two things that sit between expressions and the pipeline: stage
bindings and pipeline bodies. The 215 builtin functions are on
[their own pages](#builtin-functions).

Expressions are type-checked with the rest of the program, before anything
runs.

## Lambdas

A lambda is a parenthesised parameter list, an arrow, and an expression:

```
(a, b) -> a + b = 2020
(r) -> (r.a <= r.c and r.b >= r.d) or (r.c <= r.a and r.d >= r.b)
(g) -> sum(take(reverse(g), 2))
```

**The operation decides how many parameters the lambda takes.** `Map Each`,
`Filter`, `Apply` and `Group By` take one; `Fold` takes two; `Combinations k`
takes k; `Combine` takes one per channel. You never declare parameter types:
they come from the type of the value flowing through the pipeline, and the
result type is worked out from the body. Where an operation needs a particular
result — `Filter` needs a `Bool` — a body of the wrong type is an error.

One parameter, in a `Map Each`. The body's type becomes the element type of
the result:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Using: (n) -> n * n
Reveal: stdout
```
```input
1,2,3
```
```output
[1, 4, 9]
```

Two parameters, because `Fold` hands its lambda the running total and the next
element:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Maximum Technique: Fold
    Seed: 0
    Using: (acc, n) -> acc * 10 + n
Reveal: stdout
```
```input
1,2,3
```
```output
123
```

Parameter names are ordinary identifiers and may not repeat: `(x, x) -> x` is
refused with `duplicate lambda parameter "x"`. A parameter cannot be written
to with `:=` — the error suggests `consider x as …` for a new value, or a
`Consider x As …` binding above the statement if the update has to outlive the
element (see [Updating a local](#updating-a-local--)).

### Destructuring a tuple parameter

When a parameter is a tuple, you can name its fields directly by writing a
parenthesized list of names where the parameter would go:

```
((n, map, x)) -> …              one tuple parameter, three fields
(acc, (name, qty)) -> …         beside an ordinary parameter
(acc, (key, (lo, hi))) -> …     patterns nest
((_, _, count)) -> count        `_` ignores a field
```

```domain run
Cursed Energy: stdin
Cursed Technique: Extract Integers
Cursed Technique: Enumerate
Maximum Technique: Fold
    Seed: 0
    Using: (acc, (i, x)) -> acc + i * x
Reveal: stdout
```
```input
5 1 9
```
```output
19
```

Patterns work in any parameter position, the accumulator of a `Fold`
included. (`Seed:` here is a lambda, which receives the list being folded.)

```domain run
Cursed Energy: stdin
Shikigami: Ints
Maximum Technique: Fold
    Seed: (xs) -> tuple(0, 0)
    Using: ((evens, odds), n) -> if n % 2 = 0 then tuple(evens + n, odds) else tuple(evens, odds + n)
Reveal: stdout
```
```input
1
2
3
4
```
```output
[6, 4]
```

Patterns nest, and `_` skips a field:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ps as split(l, " -> ") in tuple(tuple(toint(item(split(item(ps, 0), ","), 0)), toint(item(split(item(ps, 0), ","), 1))), item(ps, 1))
Cursed Technique: Map Each
    Using: (((x, y), _)) -> x * y
Reveal: stdout
```
```input
3,4 -> north
5,6 -> south
```
```output
[12, 30]
```

A pattern has at least two fields and must name at least one of them
(`((_, _)) -> 1` is refused: `the pattern (_, _) binds no names; write a plain
parameter instead`). It is shorthand for unpacking with `item(p, 0)`,
`item(p, 1)`, … so the names behave like any other parameter. If the
parameter is not a tuple, or has a different number of fields, that is a type
error (`the pattern (a, b) destructures a Tuple, but this parameter is Int`).
`_` is a placeholder only inside a pattern; anywhere else it is an ordinary
name.

## Values and operators

**Literals and names**

| Written | Is |
|---|---|
| `42`, `-7` | an `Int` (64-bit). A minus sign is the negation operator applied to the literal. |
| `3.25` | a `Float` — digits, a dot, and at least one digit after it. `.5`, `5.` and `1e3` are not literals. |
| `"text"` | a `Text`, written on one line |
| `{a: 1, b: x}` | a record (see below) |
| `Point{x: 1, y: 2}` | a value of a [Lineage](language.md#lineage--your-own-record-types) |
| `x` | a lambda parameter, or any other name in scope |
| `r.name` | a field of a record |
| `name(args…)` | a call (see [Function calls](#function-calls)) |
| `(expr)` | grouping |

Inside a Text literal, `\n` (newline), `\t` (tab), `\r` (carriage return),
`\\` (backslash), `\"` (double quote) and `\0` (the zero byte) are escapes;
any other backslash sequence is an error. Text values print without quotes:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (w) -> w + "\t\"" + w + "\" \\ done"
Reveal: stdout
```
```input
ab
cd
```
```output
[ab	"ab" \ done, cd	"cd" \ done]
```

**There is no `true` or `false`.** A `Bool` comes from a comparison, from
`and` / `or` / `ikke`, or from a builtin that answers a question (`contains`,
`isprime`, …). When you need a constant one, write `1 = 1` or `1 = 2`. (The
words do appear in one place: as the argument for a
[`Bool` Shikigami parameter](language.md#parameters).)

Lists, tuples, sets and maps have no literal syntax; they are built with
builtin functions such as `list(1, 2, 3)`, `tuple(a, b)`, `toset(xs)` and
`tomap(pairs)`.

**Operators**, loosest-binding first:

| Operators | Works on | Gives |
|---|---|---|
| `also` | anything | the value on its left ([below](#running-an-expression-for-its-effect--also)) |
| `:=` | a name and a value of its type | the value written ([below](#updating-a-local--)) |
| `or` | Bool | Bool |
| `and` | Bool | Bool |
| `ikke` (prefix) | Bool | Bool |
| `=` `<` `>` `<=` `>=` | see below | Bool |
| `+` `-` | Int, Float; `+` also joins two Texts | Int, Float, Text |
| `*` `/` `%` | Int, Float (`%` Int only) | Int, Float |
| `-` (prefix) | Int, Float | Int, Float |
| `f(…)`, `.field` | a call, a field access | |

Operators on one row bind equally and group left to right (`10 - 3 - 2` is
`(10 - 3) - 2`), except `:=`, which groups right to left.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> list(1 + 2 * 3 - 4 / 2, 10 - 3 - 2, 2 * 3 % 4, -2 * 3)
Reveal: stdout
Cursed Technique: Apply
    Using: (xs) -> list(ikke 1 = 2 and 2 = 3, ikke (1 = 2 and 2 = 3), 1 = 1 or 1 = 2 and 1 = 3, 1 + 1 = 2)
Reveal: stdout
```
```input
```
```output
[5, 5, 2, -6]
[false, true, true, true]
```

- **`=` is equality, always.** Writing to a name is spelled `:=`. `==`,
  `!=`, `&&`, `||` and `!` are not operators; writing one is an error that
  names the Domain spelling (`=`, `ikke a = b`, `and`, `or`, `ikke`).
- **`ikke` means "not"** (it is the Norwegian word). It binds looser than a
  comparison and tighter than `and`: `ikke a = b` is `ikke (a = b)`, and
  `ikke a and b` is `(ikke a) and b`. `and` binds tighter than `or`.

### Arithmetic

`+`, `-`, `*` and `/` work on Int and Float. When one operand is a Float and
the other an Int, the computation is done in Float. Int arithmetic wraps
around on overflow rather than failing (see [numbers](data-model.md#numbers)).

- **`/` on integers drops the remainder**, rounding toward zero: `-7 / 2` is
  `-3`.
- **`%` takes two Ints** and has the sign of the divisor, so it never gives a
  negative result for a positive right-hand side: `(0 - 1) % 5` is `4`. That
  is the behaviour wrap-around indexing wants. It binds like `*`, so
  `0 - 1 % 5` is `0 - (1 % 5)`. `mod(a, b)` is the same operation as a
  function. `x % 2.0` is refused: `% needs Int operands, got Int and Float`.
- **Dividing by zero stops the program**, and so does `%` by zero
  (`division by zero`, `mod by zero`).
- **`+` on two Texts joins them.** A Text and a number do not mix:
  `"n=" + x` is refused with `arithmetic needs Int or Float operands, got Text
  and Int`; convert with `totext` first.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> list(7 + 2, 7 - 2, 7 * 2, 7 / 2, 7 % 2, -7 / 2, -7 % 2, 7 % -2, 2 + 3 * 4, (2 + 3) * 4, -2 * -3)
Reveal: stdout
```
```input
```
```output
[9, 5, 14, 3, 1, -3, 1, -1, 14, 20, 6]
```

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> list(7 / 2.0, 1.5 + 1, 0.1 + 0.2, 3.0 * 2, tofloat(trunc(7.9)), tofloat(3) / 4)
Reveal: stdout
```
```input
```
```output
[3.5, 2.5, 0.30000000000000004, 6, 7, 0.75]
```

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (name) -> "Hello, " + name + "!"
Reveal: stdout
```
```input
Gojo
Yuji
```
```output
[Hello, Gojo!, Hello, Yuji!]
```

### Comparison

- **`=` compares any two values of the same type**, however large — two lists,
  records or grids are equal when their contents are. An Int and a Float
  compare by value.
- **`<` `<=` `>` `>=` compare values that have an order**: Int, Float, Text,
  a tuple of those, or a Lineage that declares `Order By`. An Int and a Float
  can be compared with each other. Text compares character by character by
  character code, so `"2" < "10"` is `false`; a tuple compares by its first
  differing field. This is the same ordering `Sort` uses. Other types — Bool,
  records, lists, maps, sets, grids — have no order, and comparing them this
  way is an error. Values of different types cannot be compared at all
  (`cannot compare Int < Text (different types)`).

See [the three properties types differ in](data-model.md#three-properties-types-differ-in).

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> list(3 = 3, 3 = 3.0, 2 < 10, "2" < "10", "abc" <= "abd", tuple(1, 9) < tuple(2, 0), list(1, 2) = list(1, 2))
Reveal: stdout
```
```input
```
```output
[true, true, true, false, true, true, true]
```

### Logic

`and`, `or` and `ikke` take Bools; `x and x > 1` on an Int `x` is refused with
`logical operator needs Bool operands, got Int and Bool`, and `ikke x` with
`ikke needs a Bool operand, got Int`.

**`and` and `or` stop early.** The right side is not evaluated when the left
side already decides the answer, so `n = 0 or 10 / n = 5` never divides by
zero. (The function forms `and(a, b)` and `or(a, b)` evaluate both arguments;
see [logic](ref-builtins-bits.md#logic).)

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (n) -> n > 0 and ikke n % 2 = 0 or n = -4
Reveal: stdout
```
```input
1
2
3
-4
-5
```
```output
[1, 3, -4]
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Filter
    Using: (x) -> x = 0 or 100 / x > 10
Reveal: stdout
```
```input
5
0
20
```
```output
[5, 0]
```

### Records and tuples

`{a: 1, b: x}` builds a record with fields `a` and `b`, and `r.a` reads a
field. Field names are plain words, not expressions. A record needs at least
one field, names may not repeat, and there is no trailing comma; each mistake
has its own message (`an empty record has no fields; write at least one, e.g.
{n: 0}`, `record has a duplicate field "a"`, `a record literal has no trailing
comma`). Reading a field the record does not have, or a field of something
that is not a record, is an error before the program runs. The function form
`record("a", 1, "b", x)` means the same thing, and `with(r, "a", v)` returns a
copy with one field replaced. Records also come out of `Match Pattern`, one
field per named hole. See [ref-builtins-records.md](ref-builtins-records.md).

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ws as split(l, " ") in {name: item(ws, 0), age: toint(item(ws, 1))}
Cursed Technique: Filter
    Using: (p) -> p.age >= 18
Cursed Technique: Map Each
    Using: (p) -> p.name
Reveal: stdout
```
```input
Megumi 15
Nanami 28
Gojo 28
```
```output
[Nanami, Gojo]
```

Braces build records only. To build a set or a map, use `toset` and `tomap`;
`{1: x}` is refused with a message that says so.

`tuple(a, b, …)` builds a tuple of two or more values, which may have
different types, and `item(t, i)` reads field `i` (from 0, a literal). Tuples
print like lists, `[a, b]`. Tuple patterns in lambda parameters (above) are
usually easier to read than `item`. See
[tuples](ref-builtins-list.md#tuples).

### Function calls

`name(arg, …)` calls:

- a builtin function ([below](#builtin-functions));
- a function binding made with `Consider f As (a, b) -> …`
  ([stage bindings](#stage-bindings--consider--as--consider--of));
- a [Domain Expansion definition](language.md#domain-expansion--your-own-functions);
- a Hereditary Technique, `Lineage.name(…)`, or an Innate Technique,
  `value.name(…)`.

There are no function values: a lambda cannot be stored in a name or passed to
a builtin. Calling an unknown name is an error before the program runs. When
the name is a common spelling from another language the error says what Domain
calls it (`unknown function "len"; Domain spells it length`); `map`, `filter`
and the like point to [pipeline bodies](#pipeline-bodies--a-using-that-needs-a-primitive);
any other unknown name points here (`the builtins are listed in
docs/expressions.md`). A wrong number of arguments is reported as `item takes
2 argument(s), got 1`.

## Conditional expressions

```
if cond then a else b
if length(xs) = 0 then -1 else first(xs)
if n < 0 then "neg" else if n = 0 then "zero" else "pos"
```

The condition must be a `Bool`, and both arms must have the same type — that
is the type of the whole expression. There is always an `else`. A wrong
condition or mismatched arms are refused (`if condition must be Bool, got
Int`; `if arms must have the same type, got Int and Text`).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Using: (n) -> if mod(n, 2) = 0 then "even" else "odd"
Reveal: stdout
```
```input
1,2,3
```
```output
[odd, even, odd]
```

**Only the chosen arm is evaluated.** So `if length(xs) = 0 then -1 else
first(xs)` is safe: `first` is never called on an empty list.

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> if n = 0 then 0 else 100 / n
Reveal: stdout
```
```input
5
0
20
```
```output
[20, 0, 5]
```

Conditionals chain, which is how a choice between more than two things is
written:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Using: (n) -> if n < 0 then -1 else if n = 0 then 0 else 1
Reveal: stdout
```
```input
-5,0,7
```
```output
[-1, 0, 1]
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> if n % 15 = 0 then "FizzBuzz" else if n % 3 = 0 then "Fizz" else if n % 5 = 0 then "Buzz" else totext(n)
Maximum Technique: Join with " "
Reveal: stdout
```
```input
9
10
14
15
```
```output
Fizz Buzz 14 FizzBuzz
```

An arm extends as far to the right as it can: `if c then a else b + 1` puts
`b + 1` in the else arm. Use parentheses for `(if c then a else b) + 1`.

`if`, `then` and `else` are keywords only in lower case and only in
expressions; elsewhere — a record field name, a lambda parameter — they are
ordinary names. They cannot be the name in a `consider` or a stage binding.

## Local bindings — `consider`

`consider NAME as VALUE in BODY` gives a name to a value for use inside
`BODY`. The value is computed once.

```
consider d as manhattan(a, b) in if d < 3 then d else 0
```

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Using: (n) -> consider d as abs(n - 10) in if d > 3 then d * 2 else d
Reveal: stdout
```
```input
1,9,20
```
```output
[18, 1, 20]
```

To introduce more than one name, nest them:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Extract Integers
Cursed Technique: Map Each
    Using: (xs) -> consider lo as min(xs) in consider hi as max(xs) in hi - lo
Reveal: stdout
```
```input
3 1 9
10 20
```
```output
[8, 10]
```

Each name can use the ones before it:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (l) -> consider ps as split(l, "-") in consider lo as toint(item(ps, 0)) in consider hi as toint(item(ps, 1)) in hi - lo + 1
Maximum Technique: Sum
Reveal: stdout
```
```input
2-4
6-8
10-10
```
```output
7
```

Use it whenever the same subexpression would otherwise be written twice — it
is then also computed only once.

The name exists only inside `BODY`, which extends as far right as it can. An
inner `consider` of the same name hides an outer one, and hides a lambda
parameter, for its own body only. The words `consider`, `as`, `in`, `if`,
`then`, `else` and `also` cannot be the name (`expected a name after
"consider", got the keyword "in"`), and like `if` they are special only in
expressions. The statement-level `Consider NAME As …`, with capitals, is a
different construct: a [stage binding](#stage-bindings--consider--as--consider--of).

## Writing an expression across lines

A long expression can be broken across lines in two ways. Neither changes what
it means.

**Inside parentheses, a line break is just a space.** Indent the continued
lines however reads best; `domain fmt` leaves that alignment alone.

```domain
Cursed Technique: Map Each
    Using: (p) -> min(list(
        manhattan(p, point(0, 0)),
        manhattan(p, point(9, 9))
    ))
```

**Lines indented under an argument continue its value.** This is the form for
an expression with no parentheses to break inside, such as a
`consider … in if … then … else …`:

```domain
Maximum Technique: Combine
    From: square, real
    Using: (s, r) ->
        consider t as s - 1 - min(list(
            abs((s * s) - r),
            abs((s * s) - s - r)
        ))
        in if r = (s * s)
            then s - 1
            else t
```

Everything indented deeper than the argument's own line belongs to its value;
the value ends where the indentation returns. The value may also start on the
line below the argument name — `Using:` alone, then the lambda.

In the REPL these behave like any other indented block: keep typing, and
finish with a blank line.

## Pipeline bodies — a `Using:` that needs a primitive

Expressions have no way to loop. There is no builtin that takes a function, so
nothing in an expression can map, filter or search. That matters when the
value a lambda receives is itself a list — a row of a list of rows, say — and
the job you want done to it is a pipeline operation.

**Indent a pipeline where the lambda would go.** It runs in the lambda's
place, once per element, with the element as its current value. Its final
value is the lambda's result.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Extract Integers
Cursed Technique: Map Each
    Domain Expansion: Sort, Descending
    Cursed Technique: Take Item 0
Reveal: stdout
```
```input
3 1 2
9 7 8
```
```output
[3, 9]
```

This is not special to `Map Each`. A body can stand in **wherever a
one-parameter `Using:` lambda is accepted** — `Filter`, `Sort By`, `Group By`,
`Count By`, `Sum By`, `Min By` / `Max By`, `Any` / `All`, `Find`, `Partition`,
`Take While` / `Drop While`, `Map Values`, `Apply`, `Iterate`, `Explore`, the
grid searches. The usual rule about result types still applies: under a
`Filter`, the body must end in a `Bool`.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Extract Integers
Cursed Technique: Filter
    Maximum Technique: Any
        Using: (n) -> n > 8
Cursed Technique: Map Each
    Using: (xs) -> length(xs)
Reveal: stdout
```
```input
3 1 2
9 7 8
```
```output
[3]
```

Two more shapes this makes possible — filtering rows by their sum, and sorting
rows by their total:

```domain
Cursed Technique: Filter            # keep the rows summing over 15
    Maximum Technique: Sum
    Cursed Technique: Apply
        Using: (s) -> s > 15

Domain Expansion: Sort By           # order rows by their total
    Maximum Technique: Sum
```

**More than one parameter: `Params:`.** A body turns one value into one value,
so for a lambda of two or more parameters you must say which parameter the
body works on and what the others are called. `Params:` lists the names; the
**last** one is the body's current value, and all of them can be read by name
inside the body.

```domain ignore
Maximum Technique: Fold            # a fold whose step needs a primitive
    Seed: (xs) -> 0
    Params: acc, line
    Domain Expansion: Sort
    Cursed Technique: Apply
        Using: (r) -> acc + first(r)
```

Here the body is a pipeline over `line`, the element; `acc` is the running
value, readable by name; and the body's result becomes the new `acc`. A
`Params:` name follows the rules for a
[stage binding](#stage-bindings--consider--as--consider--of): it may not be
the name of a builtin function, and two parameters may not share a name.

**Rules:**

- An operation that takes no `Using:` lambda does not accept a body.
- A lambda and a body together is an error. So is `Params:` beside a written
  lambda.
- Bodies nest.
- A `For` loop's variable is in scope inside a body written within the loop.
- A body may not declare a `Channel` or read one with `From:`.

## Stage bindings — `Consider … As` / `Consider … Of`

A `consider` names a value inside one expression. A **stage binding** names a
value for a whole pipeline statement: every lambda on it, and every statement
nested under it. It is written in the statement's indented block, alongside
`Mode:` and `Using:`. `Consider`, `As` and `Of` are matched without regard to
case.

There are two forms, and the difference is where the value comes from:

- **`Of`** computes it from the value arriving at the statement.
- **`As`** never sees that value. It names a constant, an expression, or a
  function.

`Of` is how a lambda that looks at one element gets at a fact about the whole
list:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Filter
    Consider biggest Of Max
    Using: (x) -> x = biggest
Reveal: stdout
```
```input
3,9,2,9
```
```output
[9, 9]
```

`As` names a constant or a helper function:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Consider limit As 4
    Consider clampTo As (n) -> min(list(n, limit))
    Using: (x) -> clampTo(x)
Reveal: stdout
```
```input
1,5,9
```
```output
[1, 4, 4]
```

Every form:

| Written | The name holds |
|---|---|
| `Consider accum As 3` | a constant |
| `Consider n As 2 * (k + 1)` | an expression over the bindings above it |
| `Consider len As (x) -> length(x)` | **a function** — call it as `len(xs)` |
| `Consider total Of Sum` | the result of an operation applied to the arriving value |
| `Consider total Of (xs) -> sum(xs)` | the same, written as a lambda |
| `Consider total Of` + an indented pipeline | the result of a sub-pipeline over the arriving value |
| `Consider line Of Itself` | the arriving value, unchanged |

What follows `Of` is an operation phrase, a lambda, or an indented pipeline —
never a bare expression, so `Of Sum` always means the operation `Sum`. An
operation phrase may have its own named arguments, indented under the binding.
An `Of` with a sub-pipeline looks like this:

```domain
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Integers
Cursed Technique: Filter
    Consider mean Of
        Maximum Technique: Sum
        Cursed Technique: Apply
            Using: (s) -> s / 5
    Using: (x) -> x > mean
Reveal: stdout
```

A function binding takes at least one parameter. Each call is expanded in
place, with each argument evaluated once, and function bindings can call the
ones above them:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Consider dims As (l) -> split(l, "x")
    Consider side As (l, i) -> toint(item(dims(l), i))
    Consider paper As (a, b, c) -> 2 * a * b + 2 * b * c + 2 * c * a + min(a * b, min(b * c, c * a))
    Using: (l) -> paper(side(l, 0), side(l, 1), side(l, 2))
Maximum Technique: Sum
Reveal: stdout
```
```input
2x3x4
1x1x10
```
```output
101
```

An operation with its own arguments, and `Of Itself`:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Consider longest Of Max By
        Using: (w) -> length(w)
    Consider all Of Itself
    Using: (w) -> (if w = longest then w + " <" else w) + "/" + totext(length(all))
Reveal: stdout
```
```input
nue
toad
divine dog
```
```output
[nue/3, toad/3, divine dog </3]
```

### Scope

A binding is in scope for **every lambda-valued argument on its statement** —
`Using:`, `By:`, `While:`, `Until:`, a measured `Times:` — and for every
statement nested under it. It goes out of scope when the statement ends.

Bindings are read top to bottom, and each can use the ones above it, so
`Consider half As total / 2` is fine after `Consider total Of Sum`.

A nearer name hides a farther one: a binding in an inner block hides an outer
binding of the same name, and a lambda parameter hides a binding.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Map Each
    Consider cap As 3
    Shikigami: Ints
    Cursed Technique: Map Each
        Using: (n) -> min(n, cap)
    Maximum Technique: Sum
Reveal: stdout
```
```input
1
5

2
2
9
```
```output
[4, 7]
```

A binding at the top of a Shikigami body covers the whole body and may use the
Shikigami's parameters. Anywhere else a binding must be written under a
statement; one on its own at the top level is refused.

**An `Of` binding sees what the *statement* receives.** On a `Map Each`, that
is the whole list, not one element — even though the lambda beside it sees one
element at a time. To name the element, put the `Consider` on a statement
*inside* the `Map Each`'s body, where the element is what arrives.
`Consider line Of Itself` is the direct way to do that. Under the first
statement there is no arriving value, so an `Of` there is refused (`has no
current value to name`).

**A binding is set up each time its statement runs.** On a loop statement
(`Repeat`, `While`, `For`), that is once for the whole loop, not once per lap.
A binding on a statement *inside* the loop's body is set up again on every
lap; see [Updating a local](#updating-a-local--) for what that means for a
value written with `:=`.

### What a binding cannot be

- **It may not take a builtin function's name.** `Consider length As …` is
  refused, because it would change what `length(xs)` means everywhere in
  scope. Nor may it be an expression keyword (`as`, `of`, `in`, `if`, `then`,
  `else`, `consider`, `and`, `or`, `ikke`, `also`).
- **One block may not bind a name twice**: a second `Consider` of the same
  name in the same block has nothing to shadow.
- **A function binding must be called.** Functions are not values in Domain,
  so `len` on its own is an error where `len(xs)` is wanted. Likewise a value
  binding cannot be called, and a function binding must get the right number
  of arguments.

### What a binding costs

A constant and a function cost nothing. The constant is substituted into the
lambdas that use it, and a function is expanded where it is called, before the
program is optimized. So `Consider target As 2020` with
`(a, b) -> a + b = target` is optimized exactly as if `2020` had been written
in the lambda.

An `Of` binding is not known until the data arrives. It is computed once when
the statement starts, and an optimization that depends on knowing the value in
advance does not apply (see [optimizer.md](optimizer.md)). The same goes for
any binding that is [updated with `:=`](#updating-a-local--).

## Updating a local — `:=`

`NAME := VALUE` writes a new value to a name that is already in scope. It is
itself an expression, and its value is the value written — so an update can
sit in the middle of a larger expression:

```
consider t as x * 2 in (t := t + 1) * 10
```

For `x = 3` that reads `t` as 6, writes 7, and gives 70.

What can be written to, and how long the write lasts:

| The name is | The write lasts |
|---|---|
| a `consider` local | until that expression finishes |
| a `Consider … As/Of` **stage binding** | until its statement ends: the next element sees it. A binding on a loop statement keeps the write from lap to lap; a binding on a statement inside the loop's body starts again each lap |
| a `Cursed Object` **global** | for the rest of the program, across statements and loop laps ([language.md](language.md#cursed-object--globals)) |

Writing to a stage binding is what lets a value carry from one element to the
next. Here it keeps a running total:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Consider running As 0
    Using: (x) -> running := running + x
Reveal: stdout
```
```input
1,2,3
```
```output
[1, 3, 6]
```

And here it counts the elements as they go by:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Consider seen As 0
    Using: (x) -> (seen := seen + 1) * x
Reveal: stdout
```
```input
5,5,5
```
```output
[5, 10, 15]
```

The binding is set up afresh each time its statement runs. Here the inner
`Map Each` runs once for each block, so its counter starts again at 0 for each
block:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n\n"
Cursed Technique: Map Each
    Shikigami: Lines
    Cursed Technique: Map Each
        Consider n As 0
        Using: (l) -> totext(n := n + 1) + l
Reveal: stdout
```
```input
a
b

c
d
e
```
```output
[[1a, 2b], [1c, 2d, 3e]]
```

The same holds in a loop. With the binding on the `Map Each` inside
`Repeat 3`, `k` counts 1, 2 on each lap, so each element gains 1 or 2 per lap.
With the binding on the `Repeat` itself, `k` counts 1 to 6 across all three
laps:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Repeat 3
    Cursed Technique: Map Each
        Consider k As 0
        Using: (x) -> x + (k := k + 1)
Reveal: stdout
```
```input
0
0
```
```output
[3, 6]
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Simple Domain: Repeat 3
    Consider k As 0
    Cursed Technique: Map Each
        Using: (x) -> x + (k := k + 1)
Reveal: stdout
```
```input
0
0
```
```output
[9, 12]
```

**Rules:**

- **The type cannot change.** `n := 1.5` on an `Int` binding is an error
  (`"n" holds Int, so := cannot write Float to it`); declare the binding as a
  Float instead.
- **The left side must be a name**, or an Heirloom like `Point.made`;
  `(x + 1) := 2` is refused.
- **Three kinds of name cannot be written to**: a lambda parameter, a function
  binding (`Consider f As (x) -> …`), and a Shikigami parameter. Each error
  says what to write instead.
- **Evaluation is left to right.** `n + (n := x) + n` reads the old `n`,
  writes, then reads the new one.
- **A write that is not reached does not happen.** `and` and `or` stop early
  and only one arm of an `if` runs, so in `x > 100 and (n := 1) > 0` the write
  is skipped when `x` is not over 100.
- **A binding computed from another is not recomputed.** After `Consider k As
  0` and `Consider k2 As k + 1`, a write to `k` leaves `k2` at 1.
- A write to a `consider` local stays inside that local, even if a stage
  binding outside has the same name.
- A write made from inside a [pipeline body](#pipeline-bodies--a-using-that-needs-a-primitive)
  reaches the binding like any other.

### What a write costs

A statement whose lambdas write to a binding no longer depends only on its
input, so the optimizer leaves that statement exactly as written (see
[optimizer.md](optimizer.md)). Statements that do not write are unaffected.

`domain expansion: visualize --expressions` shows what each subexpression
evaluated to by running the lambda again; it declines to do that for a lambda
that writes.

## Running an expression for its effect — `also`

`BODY also C1, C2, …` evaluates `BODY`, then each clause in order, throws the
clauses' values away, and gives `BODY`'s value. It is where you put a write
whose value is not the point:

```domain
Cursed Technique: Map Each          # each element, plus how many came before it
    Consider seen As 0
    Using: (x) -> x + seen also seen := seen + 1
```

**The body's value is taken before the clauses run.** A clause changes what
the *next* reader of the name sees, not what this expression has already
produced:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Consider total As 0
    Using: (x) -> total + x also total := total + x
Reveal: stdout
```
```input
3
1
4
1
5
```
```output
[3, 4, 8, 9, 14]
```

Inside parentheses, the next reader can be the rest of the same expression:

```
(x also n := n + 1) + n      # the old x, plus the new n
```

`also` binds more loosely than anything else, and its clause list runs to the
end of the expression. Two places would be ambiguous, and need parentheses;
each is refused with a message that shows the fix:

- **inside a function call's arguments**, where the clause commas and the
  argument commas would be confused — write `f((a also b), c)`;
- **two at the same level** — write `(a also b) also c`.

So a bare `also` goes where something else already ends the expression: the
end of a lambda body, the end of a `Consider … As` value, or a closing
parenthesis.

The clauses are type-checked like any expression, and one that fails at run
time fails the whole expression.

## Builtin functions

There are 215 builtin functions. Looking for a job on a list, map or set
rather than a function name? [lists-and-maps.md](lists-and-maps.md) lists every
one, with the pipeline statement and the function that each do it.

| Page | Covers |
|---|---|
| [ref-builtins-list.md](ref-builtins-list.md) | Lists — building, reading, searching, changing, sorting, zipping, chunking — tuples and integer ranges |
| [ref-builtins-collections.md](ref-builtins-collections.md) | Maps and Sets — building, reading, changing, combining — graphs, and what an update costs |
| [ref-builtins-math.md](ref-builtins-math.md) | Integer maths and floats |
| [ref-builtins-text.md](ref-builtins-text.md) | Text |
| [ref-builtins-bits.md](ref-builtins-bits.md) | Bit operations, logic and number theory |
| [ref-builtins-records.md](ref-builtins-records.md) | Records, dense grids (reading cells, neighbours), points and distances, sparse grids |
| [ref-builtins-view.md](ref-builtins-view.md) | Building and combining a picture, and writing a value as JSON |
| [ref-builtins-chance.md](ref-builtins-chance.md) | Random numbers |

Each page has worked examples for its group.

A builtin behaves the same whether the program is interpreted (`domain run`)
or compiled (`domain build`): the same answer, and the same errors with exit
status 1. `domain expansion: oracle` checks this for any program.

## What the expression layer does not have

- **Functions that take functions.** No builtin maps, filters or searches with
  a lambda you supply. Operations that need no lambda do exist as builtins —
  `sort`, `unique`, `flatten`, `product`, `zip`, `enumerate`, `chunk`,
  `windows`, `transpose`
  ([list builtins](ref-builtins-list.md#first-order-list-operations)). For
  anything that needs one, use a
  [pipeline body](#pipeline-bodies--a-using-that-needs-a-primitive).
- **User-defined functions.** A `Consider f As (x) -> …` binding gives you a
  helper for one statement. One every lambda can call, recursive if need be,
  is a [Domain Expansion definition](language.md#domain-expansion--your-own-functions).
  A [Shikigami](language.md#shikigami--user-defined-operations) names stages
  rather than an expression.
- **Recursion.** Write a recursive
  [Domain Expansion](language.md#domain-expansion--your-own-functions); it is
  memoized for you. For a search over a space of states, `Domain Expansion:
  Explore` ([reference](ref-expansions.md)) is usually faster, and `Longest
  Path`, `Minimum Cut` or `Largest Clique` cover the graph searches that
  usually call for it.
- **Literals for lists, tuples, maps, sets or Bools.**
