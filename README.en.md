# GChain

[简体中文](README.md) · **English**

GChain is a collection library built on Go’s `iter.Seq` and `iter.Seq2`. Use the same chainable operations on slices, maps, and iterators. A chain reads its source only when you ask for results.

[Quick start](#quick-start) · [Recipes](#recipes) · [Execution model](#execution-model) · [API reference](#api-reference) · [License](#license)

## Quick start

Requires **Go 1.27 or later**. Install the latest release from your Go module:

```sh
go get github.com/serious-snow/gchain@latest
```

This program squares the first two even numbers. Once it reaches `4`, `Take(2)` stops the pipeline, so the filter never sees `5` or `6`.

```go
package main

import (
	"fmt"

	"github.com/serious-snow/gchain"
)

func main() {
	squares := gchain.From([]int{1, 2, 3, 4, 5, 6}).
		Filter(func(n int) bool { return n%2 == 0 }).
		Map(func(n int) int { return n * n }).
		Take(2).
		ToSlice()

	fmt.Println(squares) // [4 16]
}
```

> This README describes the current branch. If a method is missing from your installation, check the README at your release tag.

## Recipes

Run these snippets inside `main` above. For examples that use `strings`, add the standard library `strings` import.

### Aggregate by key without storing every item

Use `ReduceBy` to keep a running total per key. It calls `initial` once for each new key, so you can also create a separate map or slice for each group.

```go
type Order struct {
	Team   string
	Amount int
}
orders := []Order{{"api", 12}, {"web", 7}, {"api", 8}}

totals := gchain.From(orders).ReduceBy(
	func(o Order) string { return o.Team },
	func() int { return 0 },
	func(sum int, o Order) int { return sum + o.Amount },
)
fmt.Println(totals["api"], totals["web"]) // 20 7
```

Use `CountBy` for counts, `GroupBy` to keep the orders in each group, or `GroupMap` to keep just one field from each order.

### Transform a map and merge duplicate keys

`MapKeys` can turn distinct keys into the same key. `ToMap` keeps the last value seen, while `ToMapWith` lets you choose how to merge values. Addition makes this example independent of Go map iteration order.

```go
counts := gchain.FromMap(map[string]int{"GO": 2, "Go": 3, "SQL": 1}).
	MapKeys(strings.ToLower).
	ToMapWith(func(old, next int) int { return old + next })

fmt.Println(counts["go"], counts["sql"]) // 5 1
```

### Work with iterators

`FlatMapSeq` streams values from each inner iterator. Use `Seq` to range over the result. Breaking out of the loop stops both iterators without collecting intermediate slices.

```go
lines := strings.Lines("one two\nthree four\n")
words := gchain.FromSeq(lines).FlatMapSeq(strings.FieldsSeq)

for word := range words.Seq() {
	fmt.Println(word)
	if word == "two" {
		break
	}
}
// one
// two
```

### Choose a chunking strategy

```go
nums := gchain.From([]int{1, 1, 2, 2, 1})
byValue := func(n int) int { return n }
fmt.Println(nums.Chunk(3).ToSlice())         // [[1 1 2] [2 1]]
fmt.Println(nums.ChunkBy(byValue).ToSlice()) // [[1 1] [2 2] [1]]
fmt.Println(nums.Window(3, 1).ToSlice())     // [[1 1 2] [1 2 2] [2 2 1]]
```

`Chunk` keeps a short final chunk. `ChunkBy` groups only adjacent items with the same key. `Window` emits only full windows. Each output slice has independent backing storage, even when windows overlap. Elements are not deep-copied.

### Compare two collections by key

Like `Concat`, set operations take another `Chain[T]`. Each key appears at most once, represented by the first item encountered.

```go
left := gchain.From([]int{3, 1, 3, 2})
right := gchain.From([]int{2, 4, 3})
key := func(n int) int { return n }

fmt.Println(left.UnionBy(right, key).ToSlice()) // [3 1 2 4]
fmt.Println(left.IntersectBy(right, key).ToSlice()) // [3 2]
fmt.Println(left.ExceptBy(right, key).ToSlice()) // [1]
```

## Execution model

Building a chain does not read its source. Terminal operations such as `ToSlice`, `Count`, and `First` start consumption. `Seq` and `Seq2` only return iterators; the caller starts consumption by iterating.

| Operations | When can they emit a result? |
| --- | --- |
| `Map`, `Filter`, `Take`, `Scan` | Process one item at a time without intermediate slices. |
| `DistinctBy`, `UnionBy` | Emit on the first occurrence of each key and remember seen keys. |
| `ChunkBy`, `Window` | Emit when a run or window is ready. `ChunkBy` reads one item ahead to detect a boundary. |
| `IntersectBy`, `ExceptBy` | Index all keys from the finite right side, then stream the left side in order. |
| `Reverse`, `GroupBy`, `GroupMap` | Read the entire source before yielding, even if the consumer only asks for the first result. |

### Sources and edge cases

- `From` captures the slice header and `FromMap` retains the original map. Neither copies elements. Changes to existing slice elements or map entries before consumption are visible. Map and group iteration order is unspecified.
- `FromSeq` and `FromSeq2` preserve source semantics. Wrapping a single-use iterator does not make it reusable. Use `ToSlice` or `ToPairs` to keep the results.
- `Enumerate` numbers the current sequence from zero. Call it before filtering to keep original indices.
- `Scan` starts each traversal with the supplied seed. References in the seed and accumulated values are not deep-copied.
- Collectors can preallocate when the size is known. After `Filter`, the original size is only an upper bound and is not used for preallocation.
- Nil slices and maps are empty sources. Nil callbacks, negative indices or take/drop counts, and nonpositive chunk sizes, window sizes, or steps panic.
- Chains add no concurrency guarantees beyond those of the source. Error-aware chains, sorting, and zip operations are outside the current API.

## API reference

[Chain](#chain) · [Pairs](#pairs) · [Groups](#groups) · [Chunks](#chunks)

Keys used for maps or deduplication must satisfy `comparable`. Keys used for extrema must satisfy `cmp.Ordered`. `U` denotes an output or accumulator type.

| Call | Returns | Behavior |
| --- | --- | --- |
| `From(values)` | `Chain[T]` | Wrap a slice without copying elements. |
| `FromSeq(seq)` | `Chain[T]` | Wrap an `iter.Seq[T]`. |
| `FromMap(values)` | `Pairs[K, V]` | Wrap a Go map as a sequence of key-value pairs. |
| `FromSeq2(seq)` | `Pairs[K, V]` | Wrap an `iter.Seq2[K, V]`. |

### Chain

`Chain[T]` processes individual values. Lookup methods return a boolean indicating success. A failed lookup returns the zero value and `false`.

#### Transform and filter

| Call | Returns | Behavior |
| --- | --- | --- |
| `Map(func(T) U)` | `Chain[U]` | Transform each item. |
| `MapFilter(func(T) (U, bool))` | `Chain[U]` | Emit the mapped value only when the second result is true. |
| `Filter(func(T) bool)` | `Chain[T]` | Keep matching items. |
| `FlatMap(func(T) []U)` | `Chain[U]` | Flatten slices in order. |
| `FlatMapSeq(func(T) iter.Seq[U])` | `Chain[U]` | Flatten iterators in order, skipping nil iterators. |
| `Scan(zero, func(U, T) U)` | `Chain[U]` | Emit each updated accumulator, excluding the seed. |
| `Tap(func(T))` | `Chain[T]` | Run a callback before passing each item downstream. |
| `Concat(other)` | `Chain[T]` | Read this chain before the other one. |
| `Take(n)` | `Chain[T]` | Stop after at most n items. |
| `Drop(n)` | `Chain[T]` | Skip the first n items. |
| `TakeWhile(func(T) bool)` | `Chain[T]` | Stop before the first nonmatching item. |
| `DropWhile(func(T) bool)` | `Chain[T]` | Skip the matching prefix. |
| `Reverse()` | `Chain[T]` | Buffer the sequence and emit it in reverse. |
| `Enumerate()` | `Pairs[int, T]` | Pair each item with its zero-based index. |
| `Seq()` | `iter.Seq[T]` | Return a standard library iterator. |

#### Group and chunk

| Call | Returns | Behavior |
| --- | --- | --- |
| `GroupBy(func(T) K)` | `Groups[K, T]` | Group items by key, preserving order within each group. |
| `GroupMap(func(T) (K, V))` | `Groups[K, V]` | Group projected values by key. |
| `Chunk(n)` | `Chunks[T]` | Split into chunks of n, keeping a short final chunk. |
| `ChunkBy(func(T) K)` | `Chunks[T]` | Group adjacent items with equal keys. |
| `Window(size, step)` | `Chunks[T]` | Emit full windows of size items at indices 0, step, 2 × step, and so on. |

#### Deduplicate and combine sets

| Call | Returns | Behavior |
| --- | --- | --- |
| `DistinctBy(func(T) K)` | `Chain[T]` | Keep the first item for each key. |
| `DistinctUntilChangedBy(func(T) K)` | `Chain[T]` | Keep the first item of each run of equal keys. |
| `UnionBy(other, key)` | `Chain[T]` | Take the union, visiting the left side first. |
| `IntersectBy(other, key)` | `Chain[T]` | Keep shared keys in left-side order. |
| `ExceptBy(other, key)` | `Chain[T]` | Keep keys absent from the right side in left-side order. |

#### Find and match

| Call | Returns | Behavior |
| --- | --- | --- |
| `First()` | `(T, bool)` | Stop at the first item. |
| `Last()` | `(T, bool)` | Return the last item. |
| `Nth(n)` | `(T, bool)` | Stop at zero-based index n. Return false if out of range. |
| `Single()` | `(T, bool)` | Succeed only for one item. Read at most two. |
| `Find(func(T) bool)` | `(T, bool)` | Stop at the first match. |
| `FindLast(func(T) bool)` | `(T, bool)` | Return the last match. |
| `MinBy(func(T) K)` | `(T, bool)` | Return the first item with the smallest key using `cmp.Compare`. |
| `MaxBy(func(T) K)` | `(T, bool)` | Return the first item with the largest key using `cmp.Compare`. |
| `Any(func(T) bool)` | `bool` | Stop at the first match. False for an empty sequence. |
| `All(func(T) bool)` | `bool` | Stop at the first mismatch. True for an empty sequence. |

#### Collect and aggregate

| Call | Returns | Behavior |
| --- | --- | --- |
| `ToSlice()` | `[]T` | Collect all items. |
| `ToMap(func(T) (K, V))` | `map[K]V` | Project key-value pairs. The last value wins. |
| `ToMapBy(func(T) K)` | `map[K]T` | Index the original items by key. The last item wins. |
| `ToMapWith(f, merge)` | `map[K]V` | Project pairs and call `merge(old, next)` only for repeated keys. |
| `ToGroups(func(T) K)` | `map[K][]T` | Collect items into a map of slices. |
| `ToGroupMap(func(T) (K, V))` | `map[K][]V` | Collect projected values into a map of slices. |
| `Partition(func(T) bool)` | `([]T, []T)` | Split into matches and nonmatches in one pass, preserving order in both slices. |
| `Count()` | `int` | Count items. |
| `CountBy(func(T) K)` | `map[K]int` | Count items per key. |
| `Reduce(zero, func(U, T) U)` | `U` | Fold items into a single result starting from the seed. |
| `ReduceBy(key, initial, reduce)` | `map[K]U` | Call `initial()` once per key and `reduce(acc, item)` for each item. |
| `ForEach(func(T))` | — | Run a callback for each item in order. |

### Pairs

`Pairs[K, V]` processes key-value pairs from a map, an `iter.Seq2`, or `Chain.Enumerate()`.

#### Transform and filter pairs

| Call | Returns | Behavior |
| --- | --- | --- |
| `Filter(func(K, V) bool)` | `Pairs[K, V]` | Filter on both key and value. |
| `FilterKeys(func(K) bool)` | `Pairs[K, V]` | Filter by key. |
| `FilterValues(func(V) bool)` | `Pairs[K, V]` | Filter by value. |
| `Map(func(K, V) U)` | `Chain[U]` | Transform each pair into a single value. |
| `MapFilter(func(K, V) (U, bool))` | `Chain[U]` | Map each pair to a value and keep it only if the second result is true. |
| `MapKeys(func(K) K2)` | `Pairs[K2, V]` | Transform keys and keep values. |
| `MapValues(func(V) U)` | `Pairs[K, U]` | Transform values and keep keys. |
| `Keys()` | `Chain[K]` | Project keys. |
| `Values()` | `Chain[V]` | Project values. |
| `Concat(other)` | `Pairs[K, V]` | Append another pair sequence. |
| `Take(n)` | `Pairs[K, V]` | Take at most n pairs. |
| `Drop(n)` | `Pairs[K, V]` | Skip the first n pairs. |
| `TakeWhile(func(K, V) bool)` | `Pairs[K, V]` | Take the matching prefix. |
| `DropWhile(func(K, V) bool)` | `Pairs[K, V]` | Skip the matching prefix. |
| `Reverse()` | `Pairs[K, V]` | Buffer pairs and emit them in reverse. |
| `Seq2()` | `iter.Seq2[K, V]` | Return a standard library pair iterator. |

#### Collect and find

| Call | Returns | Behavior |
| --- | --- | --- |
| `ToMap()` | `map[K]V` | Collect into a map. The last value wins. |
| `ToMapWith(merge)` | `map[K]V` | Combine duplicate keys with `merge(old, next)` in iteration order. |
| `ToPairs()` | `[]Pair[K, V]` | Collect structs with `Key` and `Value` fields. |
| `Count()` | `int` | Count pairs. |
| `First()` | `(K, V, bool)` | Stop at the first pair. |
| `Find(func(K, V) bool)` | `(K, V, bool)` | Stop at the first matching pair. |
| `Any(func(K, V) bool)` | `bool` | Report whether any pair matches. |
| `All(func(K, V) bool)` | `bool` | Report whether every pair matches. |
| `Reduce(zero, func(U, K, V) U)` | `U` | Fold pairs into a single result. |
| `ForEach(func(K, V))` | — | Run a callback for each pair. |

### Groups

`GroupBy` and `GroupMap` return `Groups[K, T]`. Each group consists of a key and a slice.

| Call | Returns | Behavior |
| --- | --- | --- |
| `Filter(func(K, []T) bool)` | `Groups[K, T]` | Filter entire groups by key and items. |
| `Map(func(K, []T) U)` | `Chain[U]` | Transform each group into a single value. |
| `MapValues(func([]T) U)` | `Pairs[K, U]` | Transform each group’s slice and keep its key. |
| `Keys()` | `Chain[K]` | Project group keys. |
| `ToMap()` | `map[K][]T` | Collect groups into a map. |
| `ToPairs()` | `[]Pair[K, []T]` | Collect pairs of group keys and slices. |
| `Count()` | `int` | Count groups, not individual items. |
| `ForEach(func(K, []T))` | — | Run a callback for each group. |
| `Seq2()` | `iter.Seq2[K, []T]` | Return a group iterator. |

### Chunks

`Chunk`, `ChunkBy`, and `Window` return `Chunks[T]`. Subsequent operations work on whole slices.

| Call | Returns | Behavior |
| --- | --- | --- |
| `Filter(func([]T) bool)` | `Chunks[T]` | Filter entire chunks. |
| `Map(func([]T) U)` | `Chain[U]` | Transform each chunk into a single value. |
| `Take(n)` | `Chunks[T]` | Take at most n chunks. |
| `Drop(n)` | `Chunks[T]` | Skip the first n chunks. |
| `TakeWhile(func([]T) bool)` | `Chunks[T]` | Take the matching prefix of chunks. |
| `DropWhile(func([]T) bool)` | `Chunks[T]` | Skip the matching prefix of chunks. |
| `ToSlice()` | `[][]T` | Collect a slice of chunks. |
| `Count()` | `int` | Count chunks. |
| `First()` | `([]T, bool)` | Stop at the first chunk. |
| `ForEach(func([]T))` | — | Run a callback for each chunk. |
| `Seq()` | `iter.Seq[[]T]` | Return a chunk iterator. |

## License

Released under the [MIT License](LICENSE).
