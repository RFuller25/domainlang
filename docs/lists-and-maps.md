# Lists, maps and sets

Every job you can do to a list, a map or a set, on one page, with where to
find it. It is an index: each name links to its full entry.

Domain has **two ways** to do most of these jobs, and which you use depends on
where you are:

- **A pipeline statement** works on the whole value flowing down the program:
  `Cursed Technique: Filter`, `Maximum Technique: Sum`. Use one when the list
  *is* the value.
- **A function** works inside a lambda (`Using: (x) -> …`), on a value the
  lambda was handed: `length(xs)`, `getor(m, k, 0)`. Use one when the list is
  part of something else — one line's numbers inside a `Map Each`, the
  accumulator of a `Fold`.

No function takes a lambda, so the jobs that need one ("keep the elements
where…", "sort by…") are statements only. Inside a lambda, write them as a
[pipeline body](expressions.md#pipeline-bodies--a-using-that-needs-a-primitive):
an indented pipeline in place of the lambda.

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Extract Integers
Cursed Technique: Map Each
    Using: (xs) -> max(xs) - min(xs) + length(xs)
Maximum Technique: Sum
Reveal: stdout
```
```input
5 1 9
7 5 3
```
```output
18
```

Here `Map Each` and `Sum` are statements over the list of lines, and `max`,
`min` and `length` are functions over one line's numbers.

**Every update is a new value.** Nothing changes a list, map or set in place
as far as your program can tell: `insert`, `set` and `del` return a new one.
In a `Fold`, `While` or `Repeat` the optimizer usually does the update in place
underneath, so building a collection a write at a time is fast —
[building and updating a collection](ref-builtins-collections.md#building-and-updating-a-collection)
says when.

On this page: [lists](#lists) · [tuples](#tuples) · [maps](#maps) ·
[sets](#sets) · [converting between them](#converting-between-them).

## Lists

A `List<T>` is ordered, all its elements share one type, and positions count
from 0. Full function reference: [ref-builtins-list.md](ref-builtins-list.md).

### Making a list

| To | Statement | Function |
|---|---|---|
| split text into pieces | [`Split`](ref-transforms.md#split--text---listtext), [`Split Each`](ref-transforms.md#split-each--listtext---listlisttext), [`Split Fields`](ref-transforms.md#split-fields--text---listtext-or-listtext---listlisttext) | [`split`](ref-builtins-text.md#text), [`words`](ref-builtins-text.md#text), [`chars`](ref-builtins-text.md#text) |
| pull every integer out of text | [`Extract Integers`](ref-transforms.md#extract-integers--text---listint-or-listtext---listlistint) | — |
| parse each line into fields | [`Match Pattern`](ref-transforms.md#match-pattern--text---v-or-listtext---listv) | — |
| turn text pieces into numbers | [`Convert To Integers`](ref-coercions.md#convert-to-integers--listtext---listint--listlisttext---listlistint), [`Convert To Floats`](ref-coercions.md#convert-to-floats--listtextint---listfloat-or-nested) | [`toint`](ref-builtins-text.md#text), [`tofloat`](ref-builtins-math.md#floats) |
| count from `lo` up to `hi` | [`Range`](ref-transforms.md#range----listint) | [`range`](ref-builtins-list.md#building-a-list) |
| write one out | — | [`list`](ref-builtins-list.md#building-a-list), [`emptylist`](ref-builtins-list.md#building-a-list) |
| `n` copies of a value | — | [`fill`](ref-builtins-list.md#building-a-list) |
| join two lists end to end | — | [`concat`](ref-builtins-list.md#building-a-list) |
| repeat a step and keep every state | [`Iterate`](ref-transforms.md#iterate--t--t---t---listt), [`Unfold`](ref-transforms.md#unfold--t--t---bool--t---t---listt) | — |
| read lists nested in lists, written as text | — | [`nestedflat`](ref-builtins-text.md#nested-lists-written-as-text) |

### Reading a list

| To | Statement | Function |
|---|---|---|
| how many elements | [`Count`](ref-reductions.md#count--listt--sett---int) | [`length`](ref-builtins-list.md#reading-a-list) |
| the element at a position | [`Take Item`](ref-transforms.md#take-item--listt---t) | [`item`](ref-builtins-list.md#reading-a-list), [`first`](ref-builtins-list.md#reading-a-list), [`last`](ref-builtins-list.md#reading-a-list) |
| the first `n`, all but the first `n`, a slice | — | [`take`](ref-builtins-list.md#reading-a-list), [`drop`](ref-builtins-list.md#reading-a-list), [`slice`](ref-builtins-list.md#reading-a-list) |
| the leading run that satisfies a test, or the rest | [`Take While`](ref-transforms.md#take-while--drop-while--listt--t---bool---listt), [`Drop While`](ref-transforms.md#take-while--drop-while--listt--t---bool---listt) | — |

### Searching a list

| To | Statement | Function |
|---|---|---|
| is a value in it | — | [`contains`](ref-builtins-collections.md#reading-a-set) |
| where is a value | — | [`indexof`](ref-builtins-list.md#searching-a-list) |
| how many equal a value | — | [`countof`](ref-builtins-list.md#searching-a-list) |
| how many satisfy a test | [`Count Matching`](ref-reductions.md#count-matching--listt--t---bool---int) | — |
| the first element, or its position, that satisfies a test | [`Find`](ref-reductions.md#find--find-index--listt--t---bool---t--listt--t---bool---int), [`Find Index`](ref-reductions.md#find--find-index--listt--t---bool---t--listt--t---bool---int) | — |
| does any / every element satisfy a test | [`Any`](ref-reductions.md#any--all--listt--t---bool---bool), [`All`](ref-reductions.md#any--all--listt--t---bool---bool) | — |
| when does a sequence of states start repeating | [`Find Cycle`](ref-reductions.md#find-cycle--listt---int-int-t-keyable-or-a-list-of-keyables) | — |

### Reshaping a list

| To | Statement | Function |
|---|---|---|
| change every element | [`Map Each`](ref-transforms.md#map-each--listt--t---u---listu) | — (a pipeline body) |
| keep the elements that satisfy a test | [`Filter`](ref-transforms.md#filter--listt--t---bool---listt) | — |
| split into those that pass and those that fail | [`Partition`](ref-transforms.md#partition--listt--t---bool---listlistt) | — |
| sort | [`Sort`](ref-expansions.md#sort--quicksort--listt---listt-t-ordered), [`Sort By`](ref-expansions.md#sort-by--listt--t---k---listt-k-ordered) | [`sort`](ref-builtins-list.md#first-order-list-operations) |
| reverse | [`Reverse`](ref-structure.md#reverse--listt---listt-or-text---text) | [`reverse`](ref-builtins-list.md#first-order-list-operations) |
| drop repeats, keeping first-seen order | [`Unique`](ref-transforms.md#unique--listt---listt-t-keyable) | [`unique`](ref-builtins-list.md#first-order-list-operations) |
| flatten a list of lists one level | [`Flatten`](ref-transforms.md#flatten--listlistt---listt) | [`flatten`](ref-builtins-list.md#first-order-list-operations) |
| pair each element with its position | [`Enumerate`](ref-transforms.md#enumerate--listt---listint-t) | [`enumerate`](ref-builtins-list.md#first-order-list-operations) |
| cut into blocks of `n` | [`Chunk`](ref-transforms.md#chunk--listt---listlistt) | [`chunk`](ref-builtins-list.md#first-order-list-operations) |
| every run of `n` neighbours | [`Window`](ref-transforms.md#window--listt---listlistt) | [`windows`](ref-builtins-list.md#first-order-list-operations) |
| every two neighbours | [`Pairs`](ref-transforms.md#pairs--listt---listt-t) | — |
| every two elements, or every `k` | [`All Pairs`](ref-expansions.md#all-pairs--combinations-k--listt--mode--lambda---), [`Combinations`](ref-expansions.md#all-pairs--combinations-k--listt--mode--lambda---) | — |
| every ordering, every subset | [`Permutations`](ref-expansions.md#permutations--listt---listlistt), [`Subsets`](ref-expansions.md#subsets--listt---listlistt) | — |
| sort lists-nested-in-lists written as text | [`Sort Nested`](ref-expansions.md#sort-nested--listtext---listtext) | [`nestedcmp`](ref-builtins-text.md#nested-lists-written-as-text) |
| rows to columns | [`Transpose`](ref-transforms-grid.md#transpose--gridt---gridt--listlistt---listlistt) | [`transpose`](ref-builtins-list.md#first-order-list-operations) |
| pair two lists element by element | [`Zip`](ref-reductions.md#zip--channel-consumer---lista-b) (two channels) | [`zip`](ref-builtins-list.md#first-order-list-operations) |
| running totals, or any running state | [`Scan`](ref-transforms.md#scan--listt--seed--acc-t---acc---listacc) | — |
| change the element at one position | — | [`set`](ref-builtins-list.md#changing-a-list) |

### Reducing a list to one value

| To | Statement | Function |
|---|---|---|
| total, product, largest, smallest | [`Sum`](ref-reductions.md#sum--listint---int), [`Product`](ref-reductions.md#max--min--product--listint---int), [`Max`](ref-reductions.md#max--min--product--listint---int), [`Min`](ref-reductions.md#max--min--product--listint---int) | [`sum`](ref-builtins-list.md#the-numbers-in-a-list), [`product`](ref-builtins-list.md#the-numbers-in-a-list), [`max`](ref-builtins-list.md#the-numbers-in-a-list), [`min`](ref-builtins-list.md#the-numbers-in-a-list) |
| total of a value computed from each element | [`Sum By`](ref-reductions.md#sum-by--product-by--listt--t---int---int), [`Product By`](ref-reductions.md#sum-by--product-by--listt--t---int---int) | — |
| the element with the largest / smallest key | [`Max By`](ref-reductions.md#min-by--max-by--listt--t---k---t-k-ordered), [`Min By`](ref-reductions.md#min-by--max-by--listt--t---k---t-k-ordered) | — |
| the first `k` (the `k` largest, after a descending `Sort`) | [`Select Top K`](ref-reductions.md#select-top-k--listint---listint-or---int-with--sum) | — |
| total each sub-list | [`Sum Each Group`](ref-reductions.md#sum-each-group--listlistint---listint) | — |
| join text with a separator | [`Join`](ref-reductions.md#join--listtext---text) | [`textjoin`](ref-builtins-text.md#text) |
| anything else, carrying a state | [`Fold`](ref-reductions.md#fold--listt--seed--acc-t---acc---acc), [`Reduce`](ref-reductions.md#reduce--listt--t-t---t---t) | — |
| the state after a huge number of steps | [`Fast Forward`](ref-expansions.md#fast-forward--s--s---s--times-n---s) | — |

## Tuples

A tuple holds a fixed number of values that need not share a type; a point is
the tuple `(Int, Int)`. Build one with [`tuple`](ref-builtins-list.md#tuples), read a field with [`item`](ref-builtins-list.md#reading-a-list)
and a literal index, or name the fields in a lambda's parameters:
`((name, size)) -> …`. Tuples are what `Enumerate`, `Zip`, `Pairs` and a map's
entries produce, and a tuple sort key sorts by its first field, then the next.

## Maps

A `Map<K,V>` binds keys to values, remembering the order keys first went in.
Keys must be *keyable*: `Int`, `Text`, or tuples, records and lists of them.
Full function reference: [ref-builtins-collections.md](ref-builtins-collections.md#maps).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by ""
Maximum Technique: Count By
    Using: (c) -> c
Cursed Technique: Filter Entries
    Using: (ch, n) -> n > 1
Reveal: stdout
```
```input
mississippi
```
```output
{i: 4, s: 4, p: 2}
```

### Making a map

| To | Statement | Function |
|---|---|---|
| count how often each key occurs | [`Count By`](ref-reductions.md#count-by--listt--t---k---mapk-int-k-keyable-or-a-list-of-keyables) | — |
| collect the elements under each key | [`Group By`](ref-reductions.md#group-by--listt--t---k---mapk-listt-k-keyable-or-a-list-of-keyables) | — |
| from `(key, value)` pairs | [`Convert To Map`](ref-coercions.md#convert-to-map--listk-v---mapkv-k-keyable-or-a-list-of-keyables) | [`tomap`](ref-builtins-collections.md#building-a-map) |
| an empty one, to fill in a `Fold` | — | [`emptymap`](ref-builtins-collections.md#building-a-map) |
| a value per node of a tree | [`Accumulate Up`](ref-expansions.md#accumulate-up--graphk--k---int---mapkint) | — |
| how many of each after N rounds of replacing every element | [`Evolve Counts`](ref-expansions.md#evolve-counts--listt--t---listt--times-n---mapt-int) | — |

### Reading a map

| To | Statement | Function |
|---|---|---|
| the value under a key | — | [`get`](ref-builtins-collections.md#reading-a-map) (error if absent), [`getor`](ref-builtins-collections.md#reading-a-map) (a default if absent) |
| is a key present | — | [`haskey`](ref-builtins-collections.md#reading-a-map) |
| how many entries | [`Count`](ref-reductions.md#count--listt--sett---int) | [`size`](ref-builtins-collections.md#reading-a-map) |
| the keys, the values, the pairs | [`Convert To Entries`](ref-coercions.md#convert-to-entries--mapkv---listk-v) | [`keys`](ref-builtins-collections.md#reading-a-map), [`values`](ref-builtins-collections.md#reading-a-map), [`entries`](ref-builtins-collections.md#reading-a-map) |
| the values under several keys | — | [`pluck`](ref-builtins-collections.md#reading-a-map) |
| the entry with the largest / smallest value | [`Max By`](ref-reductions.md#min-by--max-by--listt--t---k---t-k-ordered), [`Min By`](ref-reductions.md#min-by--max-by--listt--t---k---t-k-ordered) (a map reads as its entries) | — |

### Reshaping a map

| To | Statement | Function |
|---|---|---|
| change every value | [`Map Values`](ref-transforms-grid.md#map-values--mapkv--v---w---mapkw) | — |
| change every key | [`Map Keys`](ref-transforms.md#map-keys--mapkv--k---j---mapjv) | — |
| keep the entries that satisfy a test | [`Filter Entries`](ref-transforms-grid.md#filter-entries--mapkv--k-v---bool---mapkv) | — |
| add or replace one entry | — | [`insert`](ref-builtins-collections.md#changing-a-map) |
| remove one entry | — | [`del`](ref-builtins-collections.md#changing-a-map) |
| anything a list can do | the list statements (`Map Each`, `Filter`, `Sort By`, …) read a map as its `(key, value)` entries | — |

## Sets

A `Set<T>` holds each keyable value once, remembering first-insertion order.
Full function reference: [ref-builtins-collections.md](ref-builtins-collections.md#sets).

```domain run
Cursed Energy: stdin
Cursed Technique: Split Text by "\n"
Cursed Technique: Split Each by ""
Maximum Technique: Intersect
Reveal: stdout
```
```input
abcd
bcde
cdef
```
```output
{c, d}
```

| To | Statement | Function |
|---|---|---|
| from a list, dropping repeats | [`Convert To Set`](ref-coercions.md#convert-to-set--listt---sett-t-keyable-or-a-list-of-keyables) | [`toset`](ref-builtins-collections.md#building-a-set) |
| an empty one, to fill in a `Fold` | — | [`emptyset`](ref-builtins-collections.md#building-a-set) |
| is a value in it | — | [`contains`](ref-builtins-collections.md#reading-a-set) |
| how many | [`Count`](ref-reductions.md#count--listt--sett---int) | [`size`](ref-builtins-collections.md#reading-a-map) |
| add or remove one value | — | [`insert`](ref-builtins-collections.md#changing-a-map), [`del`](ref-builtins-collections.md#changing-a-map) |
| change every element | [`Map Elements`](ref-transforms.md#map-elements--sett--t---u---setu) | — |
| union, intersection, difference of two | — | [`union`](ref-builtins-collections.md#combining-sets), [`intersect`](ref-builtins-collections.md#combining-sets), [`difference`](ref-builtins-collections.md#combining-sets) |
| the same across a whole list of lists | [`Union`](ref-reductions.md#intersect--union--difference--listlistt---sett-t-keyable-or-a-list-of-keyables), [`Intersect`](ref-reductions.md#intersect--union--difference--listlistt---sett-t-keyable-or-a-list-of-keyables), [`Difference`](ref-reductions.md#intersect--union--difference--listlistt---sett-t-keyable-or-a-list-of-keyables) | — |
| walk it as a list | the list statements take a set as it is | [`tolist`](ref-builtins-collections.md#reading-a-set) |

## Converting between them

| From | To | Statement | Function |
|---|---|---|---|
| List | Set | [`Convert To Set`](ref-coercions.md#convert-to-set--listt---sett-t-keyable-or-a-list-of-keyables) | [`toset`](ref-builtins-collections.md#building-a-set) |
| List of `(key, value)` | Map | [`Convert To Map`](ref-coercions.md#convert-to-map--listk-v---mapkv-k-keyable-or-a-list-of-keyables) | [`tomap`](ref-builtins-collections.md#building-a-map) |
| Map | List of `(key, value)` | [`Convert To Entries`](ref-coercions.md#convert-to-entries--mapkv---listk-v) | [`entries`](ref-builtins-collections.md#reading-a-map) |
| Set | List | — (statements take a set as it is) | [`tolist`](ref-builtins-collections.md#reading-a-set) |
| List of lists, or of text | Grid | [`Convert To Grid`](ref-coercions.md#convert-to-grid--text--listlistt--listtext--sparset---gridt) | — |
| Grid | List of rows | [`Convert To Rows`](ref-coercions.md#convert-to-rows--gridt---listlistt) | [`row`](ref-builtins-records.md#reading-a-grid), [`col`](ref-builtins-records.md#reading-a-grid) |
| List of pairs, or a map of lists | Graph | [`Convert To Graph`](ref-coercions.md#convert-to-graph--listkk--listkkint--mapklistk---graphk) | [`graph`](ref-builtins-collections.md#graphs) |
| Graph | edges, or a map of lists | [`Convert To Edges`](ref-coercions.md#convert-to-edges--graphk---listk-k-int), [`Convert To Adjacency`](ref-coercions.md#convert-to-adjacency--graphk---mapk-listk) | [`edges`](ref-builtins-collections.md#graphs) |
