# Bit, logic and number-theory builtins

Part of the [expression layer reference](expressions.md).

Ints are 64-bit two's-complement numbers, and the bit builtins work on that
representation directly. Every argument and result on this page is an Int
unless the type column says otherwise.

### Bit operations

| Builtin | Type | Behavior |
|---|---|---|
| `band(a, b)` / `bor(a, b)` / `bxor(a, b)` | `Int × Int -> Int` | Bitwise and / or / exclusive or. |
| `bnot(n)` | `Int -> Int` | Bitwise complement: every bit flipped, which equals `-n - 1`. |
| `shl(a, n)` / `shr(a, n)` | `Int × Int -> Int` | Shift left, filling with zeros / arithmetic shift right, copying the sign bit in from the left. `shl` loses bits shifted past bit 63, so the sign can change: `shl(1, 63)` is -9223372036854775808. `shr` keeps a negative number negative and rounds toward minus infinity: `shr(-16, 2)` is -4. A shift of 64 or more gives 0 (and -1 for `shr` of a negative number). **Error** on a negative shift count. |
| `popcount(n)` | `Int -> Int` | The number of 1 bits in the 64-bit two's-complement representation, so `popcount(-1)` is 64. |
| `bandall(xs)` / `borall(xs)` / `bxorall(xs)` | `List<Int> -> Int` | Reduce a list with the operator, the way `sum` and `product` do. The empty list gives the operator's **identity**, so a later fold is unchanged by it: `0` for `or`/`xor` and **`-1`** for `and` (all bits set). `bxorall` is the "xor the whole column" one-liner. |
| `testbit(n, i)` | `Int × Int -> Bool` | Whether bit `i` is set; bit 0 is the least significant and bit 63 the sign bit. **Error** outside `0`–`63`. |
| `frombase(s, b)` | `Text × Int -> Int` | Read `s` as a number in base `b` (2–36). Digits above 9 are letters, in either case. Surrounding white space is ignored and a leading `+` or `-` is accepted. **Error** on a base outside 2–36, an empty Text, a character that is not a digit in that base, or a number too large for an Int. |
| `fromhex(s)` | `Text -> Int` | `frombase(s, 16)`, also accepting a `0x` or `0X` prefix. A sign and a prefix cannot be combined: `"-ff"` reads as -255 but `"-0x10"` is an error. |
| `frombin(s)` | `Text -> Int` | `frombase(s, 2)`: surrounding white space and a sign are accepted, a `0b` prefix is not. This is the parse a line of `0`s and `1`s needs. |
| `tobase(n, b)` | `Int × Int -> Text` | Write `n` in base `b` (2–36), with lower-case letters for digits above 9 and no prefix. A negative number is a minus sign followed by the digits of its absolute value, not its two's-complement bits. Zero is `0`. |
| `tohex(n)` / `tobin(n)` | `Int -> Text` | `tobase(n, 16)` / `tobase(n, 2)`: `tohex(-255)` is `-ff`, `tobin(-5)` is `-101`. |

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Apply
    Using: (xs) -> band(item(xs, 0), item(xs, 1)) + bor(item(xs, 0), item(xs, 1))
Reveal: stdout
```
```input
12,10
```
```output
22
```

Every operator on one pair, collected in a record so each result is labelled:

```domain run
# Bitwise operations on 64-bit two's-complement Ints.
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> consider a as first(xs) in consider b as item(xs, 1) in {and: band(a, b), or: bor(a, b), xor: bxor(a, b), not: bnot(a), popcount: popcount(a), left: shl(a, 4), right: shr(a, 2), neg_right: shr(-16, 2), bit3: testbit(a, 3)}
Reveal: stdout
```
```input
12
10
```
```output
{and: 8, or: 14, xor: 6, not: -13, popcount: 2, left: 192, right: 3, neg_right: -4, bit3: true}
```

The three reducers fold a whole list, and give the identity on an empty one:

```domain run
# Fold a whole list with one bitwise operation.
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {all_and: bandall(xs), all_or: borall(xs), all_xor: bxorall(xs), empty_and: bandall(drop(xs, 9)), empty_or: borall(drop(xs, 9))}
Reveal: stdout
```
```input
7
13
5
```
```output
{all_and: 5, all_or: 15, all_xor: 15, empty_and: -1, empty_or: 0}
```

Reading and writing other bases. Output digits are lower case, and a negative
number keeps its minus sign:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Apply
    Using: (ls) -> {bin: frombin(item(ls, 0)), hex: fromhex(item(ls, 1)), base36: frombase(item(ls, 2), 36), to_bin: tobin(10), to_hex: tohex(255), to_hex_neg: tohex(-255), to_base7: tobase(100, 7)}
Reveal: stdout
```
```input
1011
0xFF
zz
```
```output
{bin: 11, hex: 255, base36: 1295, to_bin: 1010, to_hex: ff, to_hex_neg: -ff, to_base7: 202}
```

A digit that does not belong to the base stops the program. With the input
`129`, `frombase(s, 8)` stops with
`frombase: "129" is not a base-8 number (in Apply)`, and a negative shift
count such as `shl(1, -2)` with `shl: negative shift count -2`.

### Logic

The infix connectives are `and`, `or` and `ikke` (prefix negation). These are
their **function** spellings, plus the `xor` that has no infix form at all.

| Builtin | Type | Behavior |
|---|---|---|
| `and(a, b)` / `or(a, b)` | `Bool × Bool -> Bool` | Conjunction / disjunction. Both arguments are always evaluated. |
| `xor(a, b)` | `Bool × Bool -> Bool` | Exactly one of the two is true. No infix spelling exists. |
| `not(a)` | `Bool -> Bool` | Negation — `ikke` as a function. |

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Maximum Technique: Count Matching
    Using: (n) -> xor(n > 1, n < 3)
Reveal: stdout
```
```input
1,2,5
```
```output
2
```

All four as functions:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> {n: n, even_and_big: and(n % 2 = 0, n > 10), odd_or_small: or(n % 2 = 1, n < 5), exactly_one: xor(n > 3, n < 8), not_zero: not(n = 0)}
Reveal: stdout
```
```input
0
6
12
```
```output
[{n: 0, even_and_big: false, odd_or_small: true, exactly_one: true, not_zero: false}, {n: 6, even_and_big: false, odd_or_small: false, exactly_one: false, not_zero: true}, {n: 12, even_and_big: true, odd_or_small: false, exactly_one: true, not_zero: true}]
```

**The function forms do not short-circuit.** Every builtin evaluates all of its
arguments before it runs, and these are builtins; the infix operators are
syntax and keep their short-circuit. The difference is observable:

```domain ignore
n > 0 and 100 / n > 3          # false when n is 0 — the right operand never runs
and(n > 0, 100 / n > 3)        # error when n is 0: division by zero
```

The infix short-circuit is what pairs `inbounds` with `at`:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Channeled Energy: Convert To Grid
Maximum Technique: Count Cells
    Using: (g, r, c) -> inbounds(g, r + 1, c) and at(g, r + 1, c) = "#"
Reveal: stdout
```
```input
..
##
```
```output
2
```

Prefer the infix operators when either operand can fail or is expensive. The
function forms are for `xor`, and for reading a chain of conditions as a
call — never for guarding one operand with another.

`and` and `or` are read as the operator wherever an operator can stand, and
as a function call only where an operand is expected, so both spellings
coexist: `a > 0 and and(b > 0, not(c < 0))` is one expression. After an
operand, `or(` is still the infix operator followed by a parenthesised
operand: `x or(y)` means `x or (y)`, not a call.

### Number theory

All of these take and return Ints unless the type says otherwise. More
integer functions — `gcd`, `lcm`, `factorial`, `choose`, `modpow`, `modinv`,
`solve2x2` — are on [ref-builtins-math.md](ref-builtins-math.md#math--number-theory).

| Builtin | Type | Behavior |
|---|---|---|
| `isprime(n)` | `Int -> Bool` | **Exact**, not probabilistic: deterministic Miller-Rabin over a witness set that settles every `Int`. Numbers below 2, every negative number included, are not prime. O(log³ n), because a 19-digit Int is legal to write and trial division would be three billion divisions. |
| `divisors(n)` | `Int -> List<Int>` | Every positive divisor, ascending. **Error** on a non-positive input (zero has infinitely many). One pass of trial division to √n, with no sort — about 3 × 10⁹ steps for the largest Ints. |
| `digits(n)` | `Int -> List<Int>` | The decimal digits of `\|n\|`, most significant first: `digits(-45)` is `[4, 5]` and `digits(0)` is `[0]`. |
| `fromdigits(ds)` | `List<Int> -> Int` | The number those digits spell — the inverse of `digits`. The empty list gives 0. **Error** on an element outside 0–9, or on overflow (a silently wrapped number is a wrong answer that looks right). |
| `crt(rs, ms)` | `List<Int> × List<Int> -> Int` | The smallest non-negative `x` with `x ≡ rs[i] (mod ms[i])` for every `i`. The moduli need **not** be coprime: each pair is checked for agreement modulo their gcd and merged on their lcm, so `crt(list(1, 3), list(4, 6))` is 9. **Error** when the lists differ in length or are empty, a modulus is not positive, two congruences contradict each other, or the combined modulus overflows an Int. |

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Maximum Technique: Count Matching
    Using: (n) -> isprime(n)
Reveal: stdout
```
```input
2,4,7,9,11
```
```output
3
```

`isprime` and `divisors` side by side:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> {n: n, prime: isprime(n), divisors: divisors(n)}
Reveal: stdout
```
```input
1
13
36
```
```output
[{n: 1, prime: false, divisors: [1]}, {n: 13, prime: true, divisors: [1, 13]}, {n: 36, prime: false, divisors: [1, 2, 3, 4, 6, 9, 12, 18, 36]}]
```

`digits` and `fromdigits` are inverses, which is how a numeric puzzle
manipulates a number's decimal form without going through text:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (t) -> fromdigits(reverse(digits(toint(t))))
Reveal: stdout
```
```input
1234
```
```output
4321
```

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> {n: n, digits: digits(n), digit_sum: sum(digits(n)), reversed: fromdigits(reverse(digits(n)))}
Reveal: stdout
```
```input
1203
-45
0
```
```output
[{n: 1203, digits: [1, 2, 0, 3], digit_sum: 6, reversed: 3021}, {n: -45, digits: [4, 5], digit_sum: 9, reversed: 54}, {n: 0, digits: [0], digit_sum: 0, reversed: 0}]
```

`crt` with coprime moduli, and with moduli that share a factor:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {coprime: crt(list(2, 3, 2), list(3, 5, 7)), shared: crt(list(1, 3), list(4, 6))}
Reveal: stdout
```
```input
```
```output
{coprime: 23, shared: 9}
```

`crt`, `isprime`, `modpow` and `modinv` can be used together in one program,
interpreted or compiled.
