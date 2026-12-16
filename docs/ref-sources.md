# Sources — `Cursed Energy`

One class of the [primitive reference](primitives.md).

## Cursed Energy — sources

### Read Source — `(nothing) -> Text`

```
Cursed Energy: <target>
```

| | |
|---|---|
| Input | none (it must be the first stage) |
| Output | `Text` |
| Arguments | the target, written as the rest of the line |

Reads the whole target as one `Text` value. The target is everything after the
colon, with surrounding spaces removed:

- `stdin`, written in any case, or an empty string (`Cursed Energy: ""`),
  reads standard input. A bare `Cursed Energy:` with nothing after it is an
  error: `keyword "Cursed Energy" has no operation`.
- Any other target is a file path. When interpreting, a relative path is
  resolved against the directory that holds the program, not the current
  directory; a compiled binary resolves it against the working directory
  instead (see [compiler.md](compiler.md)).
- If the named file does not exist, the stage reads standard input instead.
  This is what lets `Cursed Energy: input.txt` run as
  `domain run day1.domain < input.txt` from anywhere. Any other failure to read
  the file is an error and does not fall back: `reading "dd": read dd: is a
  directory`.

All trailing `\r` and `\n` characters are removed from the end of the text (a
run of them, not just one; a typical puzzle input ends with one newline).
Nothing else is trimmed: leading blank lines and trailing spaces stay.

The keyword may be left off only on the first line of a program, where a bare
target such as `input.txt` or `stdin` is read as a source.

Errors:

- Written anywhere but first: `Cursed Energy (Read Source) must be the first
  stage; it takes no input`.
- No file and no standard input: `could not read source "..." and no stdin
  available`.

Cost: one read of the whole input.

```domain run
Cursed Energy: stdin
Reveal: stdout
```
```input
first line
second line


```
```output
first line
second line
```

The trailing blank lines were removed. A file target reads that file, and
falls back to standard input when no such file exists beside the program:

```domain run
Cursed Energy: day1.txt
Shikigami: Ints
Maximum Technique: Sum
Reveal: stdout
```
```input
1000
2000
3000
```
```output
6000
```

```domain ignore
Cursed Energy: stdin
Cursed Energy: stdin
Reveal: stdout
```
```text
domain: src_not_first.domain: 2:1: Cursed Energy (Read Source) must be the first stage; it takes no input
```
