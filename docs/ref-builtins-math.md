# Numeric builtins

Part of the [expression layer reference](expressions.md).

The arithmetic operators `+`, `-`, `*`, `/` and `%` are described in
[data-model.md](data-model.md#numbers): Int arithmetic wraps on overflow, `/`
truncates toward zero, `%` is floored, and an Int mixed with a Float is
promoted to Float. The builtins below follow the same rules unless they say
otherwise. `N` in a type means Int or Float; "the promoted type" is an Int when
every numeric argument is an Int and a Float otherwise.

### Math / number theory

| Builtin | Type | Behavior |
|---|---|---|
| `abs(n)` | `Int -> Int`, `Float -> Float` | Absolute value, keeping the type. Like negation, `abs` of the smallest Int (-9223372036854775808) wraps back to itself. |
| `sign(n)` | `Int -> Int` | `-1`, `0`, or `1`. Int only; for a Float, compare with `0.0`. |
| `gcd(a, b)` | `Int × Int -> Int` | Non-negative greatest common divisor; `gcd(0, 0) = 0`. |
| `lcm(a, b)` | `Int × Int -> Int` | Non-negative least common multiple; `lcm(a, 0) = 0`. **Error** when the result does not fit in an Int: `lcm(9223372036854775807, 2)` stops with `lcm: lcm(9223372036854775807, 2) overflows Int`. |
| `modpow(b, e, m)` | `Int × Int × Int -> Int` | `b^e mod m` by repeated squaring, with every product taken in 128 bits so no step overflows. The result is in `[0, m)`, also for a negative base. Cost O(log e). **Error** if `e < 0` or `m <= 0`. |
| `modinv(a, m)` | `Int × Int -> Int` | Multiplicative inverse of `a` mod `m`, in `[0, m)`; `a` may be negative. **Error** if `m <= 0` or `a` and `m` are not coprime. |
| `solve2x2(a, b, c, d, e, f)` | `Int × … -> (Int, Int)` | Solves `a·x + b·y = c`, `d·x + e·y = f` (Cramer) and returns `(x, y)`. **Error** when the determinant is zero or the solution is not integral. |
| `mod(a, b)` | `Int × Int -> Int` | Floored modulo — the `%` operator as a function. The result has the sign of `b` (or is 0), so it is non-negative for a positive modulus whatever the sign of `a`. **Error** on a zero modulus. |
| `divmod(a, b)` | `Int × Int -> (Int, Int)` | Quotient and remainder together, matching `mod`: the quotient is floored, so `q*b + r = a` holds for negative `a` too. That quotient differs from `/`, which truncates: `divmod(-7, 5)` is `[-2, 3]` while `-7 / 5` is `-1`. **Error** on a zero divisor. |
| `pow(b, e)` | `N × N -> N` | With two Ints, exponentiation by squaring: the result is an Int, wraps on overflow, and `pow(0, 0)` is 1. **Error** on a negative Int exponent (the answer would not be an Int). With a Float on either side the result is a Float and any exponent is allowed: `pow(2.0, -1)` is 0.5, `pow(2, 0.5)` is the square root. |
| `isqrt(n)` | `Int -> Int` | Integer square root: the largest `k` with `k*k <= n`. Exact for every Int, unlike `floor(sqrt(tofloat(n)))`, which loses precision above 2⁵³. **Error** on negative input. |
| `clamp(v, lo, hi)` | `N × N × N ->` the promoted type | `v` confined to `[lo, hi]`. The three are promoted together, so one Float argument makes the result a Float. **Error** when `lo > hi`. |
| `factorial(n)` | `Int -> Int` | n! for n from 0 to 20. **Error** on a negative `n` or past `20!`, which overflows Int — a wrapped factorial is a wrong answer that looks right. |
| `choose(n, k)` | `Int × Int -> Int` | Binomial coefficient, computed multiplicatively so it stays in range far past where `factorial` overflows. `0` when `k` is negative or greater than `n`. **Error** on a negative `n`, or when the answer itself exceeds Int. |
| `min(a, b)` / `max(a, b)` | `N × N -> N` | The two-argument scalar form, beside the one-argument list reductions on [ref-builtins-list.md](ref-builtins-list.md). Mixed Int and Float arguments are promoted. |

`isprime`, `divisors`, `digits`, `fromdigits` and `crt` are on
[ref-builtins-bits.md](ref-builtins-bits.md#number-theory).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Apply
    Using: (xs) -> gcd(item(xs, 0), item(xs, 1)) + lcm(item(xs, 0), item(xs, 1))
Reveal: stdout
```
```input
12,18
```
```output
42
```

`mod` is floored, so it answers with the sign of the divisor rather than of
the dividend — which is what wrapping a coordinate needs:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Integers
Cursed Technique: Map Each
    Using: (n) -> mod(n, 3)
Reveal: stdout
```
```input
-4,-1,5
```
```output
[2, 2, 2]
```

`abs` and `sign` keep an Int an Int, `pow` of two Ints stays an Int, and
`divmod` floors its quotient:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> {n: n, abs: abs(n), sign: sign(n), cube: pow(n, 3), mod5: mod(n, 5), divmod5: divmod(n, 5)}
Reveal: stdout
```
```input
-7
0
12
```
```output
[{n: -7, abs: 7, sign: -1, cube: -343, mod5: 3, divmod5: [-2, 3]}, {n: 0, abs: 0, sign: 0, cube: 0, mod5: 0, divmod5: [0, 0]}, {n: 12, abs: 12, sign: 1, cube: 1728, mod5: 2, divmod5: [2, 2]}]
```

`clamp` keeps an Int an Int when all three arguments are Ints:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Map Each
    Using: (n) -> tuple(n, clamp(n, 0, 100))
Reveal: stdout
```
```input
-20
55
130
```
```output
[[-20, 0], [55, 55], [130, 100]]
```

The rest of the integer functions:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {gcd: gcd(first(xs), item(xs, 1)), lcm: lcm(first(xs), item(xs, 1)), factorial: factorial(10), choose: choose(10, 3), modinv: modinv(3, 11), solve: solve2x2(1, 1, 10, 1, -1, 2)}
Reveal: stdout
```
```input
84
36
```
```output
{gcd: 12, lcm: 252, factorial: 3628800, choose: 120, modinv: 4, solve: [6, 4]}
```

`modpow` stays exact for a modulus near the top of the Int range, and lands
in `[0, m)` for a negative base:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {modpow: modpow(3, 200, 1000000007), neg_base: modpow(-2, 3, 5), big: modpow(2, 100, 9223372036854775783)}
Reveal: stdout
```
```input
```
```output
{modpow: 136318165, neg_base: 2, big: 3435973836800}
```

The errors name the builtin and the value. With the input `21`,
`factorial(first(xs))` stops with `factorial: 21! overflows Int (max is 20!)`;
`modinv(6, 9)` stops with `modinv: 6 has no inverse modulo 9 (not coprime)`;
`solve2x2(2, 4, 1, 1, 2, 3)` stops with
`solve2x2: system has no unique solution (determinant is zero)`.

**Interpreter and compiled programs.** `modpow` and `modinv` work in both. But
a program that uses one of them together with `crt` or `isprime` runs under
`domain run` and fails to build with `domain build`: the generated program
declares a helper named `dmMulMod` twice (`dmMulMod redeclared in this
block`). Each group works on its own.

### Floats

| Builtin | Type | Behavior |
|---|---|---|
| `tofloat(x)` | `Int \| Float \| Text -> Float` | Widen or parse. A Text may have surrounding white space and exponent notation (`"1e3"`). **Error** if the text is not a number. |
| `floor(f)` | `Float -> Int` | Largest integer ≤ f. |
| `ceil(f)` | `Float -> Int` | Smallest integer ≥ f. |
| `round(f)` | `Float -> Int` | Nearest integer, halves away from zero: `round(2.5)` is 3, `round(-2.5)` is -3. |
| `trunc(x)` | `Int \| Float -> Int` | Toward zero. Identity on an Int, which makes it the conversion to use when the input might be either. |
| `sqrt(x)` | `Int \| Float -> Float` | **Error** on negative input. |
| `log(x)` | `Int \| Float -> Float` | Natural logarithm. **Error** on a non-positive input. |
| `log2(x)` / `log10(x)` | `Int \| Float -> Float` | Base 2 / base 10, same rules. |
| `exp(x)` | `Int \| Float -> Float` | e^x. **Error** when the result is infinite: `exp(1000)` "has no finite value". |
| `sin(x)` / `cos(x)` / `tan(x)` | `Int \| Float -> Float` | Radians. |
| `atan2(y, x)` | `Int \| Float × … -> Float` | The angle of `(x, y)` from the positive x axis, between -π and π, quadrant-aware. Note the argument order: `y` first. There is no constant for π; `4.0 * atan2(1, 1)` gives it. |
| `hypot(a, b)` | `Int \| Float × … -> Float` | `sqrt(a² + b²)` without the intermediate overflow. |

`floor`, `ceil` and `round` take a Float only; an Int argument is a type
error (`floor needs Float, got Int`), because it would already be whole. A
Float outside the Int range, infinity or NaN converts to
-9223372036854775808 with any of `floor`, `ceil`, `round` or `trunc`, rather
than stopping the program.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Floats
Cursed Technique: Map Each
    Using: (f) -> floor(f)
Reveal: stdout
```
```input
1.9,2.1,3.5
```
```output
[1, 2, 3]
```

`round` is half away from zero, which is where it parts company with `floor`
and `trunc`:

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ","
Channeled Energy: Convert To Floats
Cursed Technique: Map Each
    Using: (f) -> round(f)
Reveal: stdout
```
```input
1.5,-1.5,2.4
```
```output
[2, -2, 2]
```

All four conversions side by side:

```domain run
Cursed Energy: stdin
Shikigami: Lines
Cursed Technique: Map Each
    Using: (t) -> {x: tofloat(t), floor: floor(tofloat(t)), ceil: ceil(tofloat(t)), round: round(tofloat(t)), trunc: trunc(tofloat(t))}
Reveal: stdout
```
```input
2.5
-2.5
-0.4
7.0
```
```output
[{x: 2.5, floor: 2, ceil: 3, round: 3, trunc: 2}, {x: -2.5, floor: -3, ceil: -2, round: -3, trunc: -2}, {x: -0.4, floor: -1, ceil: 0, round: 0, trunc: 0}, {x: 7, floor: 7, ceil: 7, round: 7, trunc: 7}]
```

The real-valued functions always return a Float, which prints without a
decimal point when it is whole:

```domain run
Cursed Energy: stdin
Shikigami: Ints
Cursed Technique: Apply
    Using: (xs) -> {sqrt: sqrt(first(xs)), isqrt: isqrt(item(xs, 1)), pow_half: pow(2, 0.5), hypot: hypot(3, 4), log: log(exp(2.0)), log2: log2(1024), log10: log10(0.001)}
Reveal: stdout
```
```input
49
50
```
```output
{sqrt: 7, isqrt: 7, pow_half: 1.4142135623730951, hypot: 5, log: 2, log2: 10, log10: -3}
```

Angles are in radians:

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> consider pi as 4.0 * atan2(1, 1) in {pi: pi, sin: sin(pi / 6.0), cos: round(cos(pi) * 1000.0), tan: tan(0.0), quadrant: atan2(-1, -1)}
Reveal: stdout
```
```input
```
```output
{pi: 3.141592653589793, sin: 0.49999999999999994, cos: -1000, tan: 0, quadrant: -2.356194490192345}
```

Arithmetic, comparisons, and `=` accept any mix of `Int` and `Float`; a mixed
expression computes in `Float` (the numeric tower's single promotion rule).
Division by zero is a clean error for both. `abs`, `min`, `max`, `clamp` and
`pow` follow the same promotion: `pow(2, 10)` is the `Int` 1024,
`pow(x, 0.5)` is the square root it looks like.

**Infinity and NaN.** Neither can be written as a literal, and most
operations that would leave the reals are an **error where they happen**
rather than a poison value that surfaces three stages later: `log(0)`,
`sqrt(-4)`, `exp(1000)` and dividing by `0.0` all fail with a positioned
message. They can still enter a program: `tofloat("inf")` and
`tofloat("nan")` read them, and a Float `pow` that overflows, such as
`pow(10.0, 400.0)`, gives infinity. They print as `+Inf`, `-Inf` and `NaN`;
NaN is not equal to itself; and `tojson` refuses both.

```domain run
Cursed Energy: stdin
Cursed Technique: Apply
    Using: (s) -> {inf: tofloat("inf"), nan: tofloat("nan"), overflow: pow(10.0, 400.0), nan_equal: tofloat("nan") = tofloat("nan"), to_int: trunc(tofloat("inf"))}
Reveal: stdout
```
```input
```
```output
{inf: +Inf, nan: NaN, overflow: +Inf, nan_equal: false, to_int: -9223372036854775808}
```
