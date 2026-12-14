# GChain

**简体中文** · [English](README.en.md)

GChain 是一个基于 Go 标准库 `iter.Seq` 和 `iter.Seq2` 的链式集合库。用同一套操作处理切片、map 和迭代器，直到需要结果时才开始读取数据。

[快速上手](#快速上手) · [常见用法](#常见用法) · [执行语义](#执行语义) · [API 速查](#api-速查) · [许可证](#许可证)

## 快速上手

需要 **Go 1.27 或更高版本**。在 Go 模块目录中安装最新发布版：

```sh
go get github.com/serious-snow/gchain@latest
```

下面的程序取出前两个偶数并计算平方。读到 `4` 时，`Take(2)` 就会停止上游迭代，`5` 和 `6` 不会进入筛选函数。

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

> 这份文档对应当前分支。若安装的版本缺少某个方法，请对照该版本标签下的 README。

## 常见用法

以下片段可放入上面的 `main` 函数中。使用 `strings` 的示例还需导入标准库 `strings`。

### 按键统计，不保留整组数据

如果只需要各组的总额，用 `ReduceBy` 为每个键维护一个累积值。`initial` 只在第一次遇到该键时调用，因此也可以为每个组创建独立的 map 或切片。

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

只统计数量用 `CountBy`。要保留每组的全部订单，用 `GroupBy`；只保留每笔订单的某个字段，用 `GroupMap`。

### 处理 map 和重复键

`MapKeys` 可能把不同的键映射到同一个键。`ToMap` 保留最后遇到的值；`ToMapWith` 可以显式指定合并规则。这里使用加法，所以结果不依赖 Go map 的遍历顺序。

```go
counts := gchain.FromMap(map[string]int{"GO": 2, "Go": 3, "SQL": 1}).
	MapKeys(strings.ToLower).
	ToMapWith(func(old, next int) int { return old + next })

fmt.Println(counts["go"], counts["sql"]) // 5 1
```

### 直接消费迭代器

`FlatMapSeq` 逐个展开内部迭代器，`Seq` 将结果交回 `range`。提前 `break` 会同时停止内外两层迭代，无需收集中间切片。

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

### 选择分块方式

```go
nums := gchain.From([]int{1, 1, 2, 2, 1})
byValue := func(n int) int { return n }
fmt.Println(nums.Chunk(3).ToSlice())         // [[1 1 2] [2 1]]
fmt.Println(nums.ChunkBy(byValue).ToSlice()) // [[1 1] [2 2] [1]]
fmt.Println(nums.Window(3, 1).ToSlice())     // [[1 1 2] [1 2 2] [2 2 1]]
```

`Chunk` 保留不足一块的尾部；`ChunkBy` 只合并相邻且键相同的元素；`Window` 只输出完整窗口。每个输出切片都有独立的底层存储，即使窗口重叠也可以分别修改。元素本身不会被深拷贝。

### 按键比较两个集合

集合运算和 `Concat` 一样，右侧参数是另一个 `Chain[T]`。每个键最多输出一次，保留最先遇到的元素。

```go
left := gchain.From([]int{3, 1, 3, 2})
right := gchain.From([]int{2, 4, 3})
key := func(n int) int { return n }

fmt.Println(left.UnionBy(right, key).ToSlice()) // [3 1 2 4]
fmt.Println(left.IntersectBy(right, key).ToSlice()) // [3 2]
fmt.Println(left.ExceptBy(right, key).ToSlice()) // [1]
```

## 执行语义

构建链不会读取数据。`ToSlice`、`Count`、`First` 等终端操作开始消费数据；`Seq` 和 `Seq2` 只返回迭代器，调用者开始迭代时才读取数据。

| 操作 | 何时能输出结果 |
| --- | --- |
| `Map`, `Filter`, `Take`, `Scan` | 逐个处理元素，无需构造中间切片。 |
| `DistinctBy`, `UnionBy` | 遇到新键即可输出，但需要记录已见过的键。 |
| `ChunkBy`, `Window` | 分块或窗口就绪后输出。`ChunkBy` 需要预读下一块的首个元素来确定边界。 |
| `IntersectBy`, `ExceptBy` | 先读完右侧并建立键集合，再按左侧顺序输出。右侧必须有限。 |
| `Reverse`, `GroupBy`, `GroupMap` | 读完整个输入后才能输出。即使下游只取第一项也一样。 |

### 数据源与边界情况

- `From` 捕获调用时的切片头，`FromMap` 保留原 map。两者都不复制元素；消费前对原切片元素或 map 内容的修改可见。Go map 的遍历顺序和分组之间的顺序均不保证。
- `FromSeq` 和 `FromSeq2` 沿用源迭代器的语义。一次性迭代器不会因包装成链而变得可重复使用。需要缓存结果时，先调用 `ToSlice` 或 `ToPairs`。
- `Enumerate` 按当前序列的消费顺序从 0 编号。需要原始索引时，在 `Filter` 之前调用它。
- `Scan` 每次遍历从传入的初始值开始，不深拷贝初始值或累积结果中的引用。
- 收集结果时，已知的元素数量可用于预分配。经过 `Filter` 后，原数量只是上限，不会按这个上限预分配。
- nil 切片和 nil map 视为空输入。传入 nil 回调、负索引、负的 `Take` 或 `Drop` 参数或非正的分块大小和步长会引发 panic。
- 链不会为数据源增加并发安全保证，也不提供错误传播链、排序或 Zip 操作。

## API 速查

[Chain](#chain) · [Pairs](#pairs) · [Groups](#groups) · [Chunks](#chunks)

`K` 作为 map 键或去重依据时必须满足 `comparable`，作为极值比较依据时必须满足 `cmp.Ordered`。`U` 表示转换或累积后的类型。

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `From(values)` | `Chain[T]` | 从切片创建链，不复制元素。 |
| `FromSeq(seq)` | `Chain[T]` | 接收标准库 `iter.Seq[T]`。 |
| `FromMap(values)` | `Pairs[K, V]` | 从 Go map 创建键值对序列。 |
| `FromSeq2(seq)` | `Pairs[K, V]` | 接收标准库 `iter.Seq2[K, V]`。 |

### Chain

`Chain[T]` 处理单值序列。查找方法返回的布尔值表示是否找到结果，未找到时返回对应类型的零值和 `false`。

#### 转换与筛选

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `Map(func(T) U)` | `Chain[U]` | 将每个元素映射为新值。 |
| `MapFilter(func(T) (U, bool))` | `Chain[U]` | 只输出第二个返回值为 true 的映射结果。 |
| `Filter(func(T) bool)` | `Chain[T]` | 保留匹配的元素。 |
| `FlatMap(func(T) []U)` | `Chain[U]` | 按顺序展开切片。 |
| `FlatMapSeq(func(T) iter.Seq[U])` | `Chain[U]` | 按顺序展开迭代器，跳过 nil。 |
| `Scan(zero, func(U, T) U)` | `Chain[U]` | 输出每一步的累积结果，不单独输出初始值。 |
| `Tap(func(T))` | `Chain[T]` | 向下游传递元素之前调用回调。 |
| `Concat(other)` | `Chain[T]` | 先消费当前链，再消费另一条链。 |
| `Take(n)` | `Chain[T]` | 最多取前 n 项。 |
| `Drop(n)` | `Chain[T]` | 跳过前 n 项。 |
| `TakeWhile(func(T) bool)` | `Chain[T]` | 取连续匹配的前缀，遇到首个不匹配项即停止。 |
| `DropWhile(func(T) bool)` | `Chain[T]` | 跳过连续匹配的前缀。 |
| `Reverse()` | `Chain[T]` | 缓存全部元素后逆序输出。 |
| `Enumerate()` | `Pairs[int, T]` | 给当前序列附加从 0 开始的索引。 |
| `Seq()` | `iter.Seq[T]` | 返回标准库迭代器。 |

#### 分组与分块

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `GroupBy(func(T) K)` | `Groups[K, T]` | 按键收集所有元素，组内保留原顺序。 |
| `GroupMap(func(T) (K, V))` | `Groups[K, V]` | 先提取键和值，再按键分组。 |
| `Chunk(n)` | `Chunks[T]` | 每 n 项一块，保留最后不足 n 项的块。 |
| `ChunkBy(func(T) K)` | `Chunks[T]` | 将连续同键的元素分为一块。 |
| `Window(size, step)` | `Chunks[T]` | 从索引 0 开始，每隔 step 项取一个长度为 size 的完整窗口。 |

#### 去重与集合运算

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `DistinctBy(func(T) K)` | `Chain[T]` | 每个键只保留第一次出现的元素。 |
| `DistinctUntilChangedBy(func(T) K)` | `Chain[T]` | 只保留每段连续相同键的首项。 |
| `UnionBy(other, key)` | `Chain[T]` | 按先左后右的顺序取并集。 |
| `IntersectBy(other, key)` | `Chain[T]` | 按左侧顺序取两侧共有的键。 |
| `ExceptBy(other, key)` | `Chain[T]` | 按左侧顺序取右侧没有的键。 |

#### 查找与判断

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `First()` | `(T, bool)` | 取第一项，找到后即停止。 |
| `Last()` | `(T, bool)` | 取最后一项。 |
| `Nth(n)` | `(T, bool)` | 取从 0 开始的第 n 项，越界返回 false。 |
| `Single()` | `(T, bool)` | 仅恰有一项时成功，最多读取两项。 |
| `Find(func(T) bool)` | `(T, bool)` | 取第一个匹配项，找到后即停止。 |
| `FindLast(func(T) bool)` | `(T, bool)` | 取最后一个匹配项。 |
| `MinBy(func(T) K)` | `(T, bool)` | 按 `cmp.Compare` 取键最小的首项。 |
| `MaxBy(func(T) K)` | `(T, bool)` | 按 `cmp.Compare` 取键最大的首项。 |
| `Any(func(T) bool)` | `bool` | 遇到匹配项即返回 true，空序列返回 false。 |
| `All(func(T) bool)` | `bool` | 遇到不匹配项即返回 false，空序列返回 true。 |

#### 收集与聚合

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `ToSlice()` | `[]T` | 收集全部元素。 |
| `ToMap(func(T) (K, V))` | `map[K]V` | 提取键值对，重复键保留最后一个值。 |
| `ToMapBy(func(T) K)` | `map[K]T` | 提取键，以原元素为值，重复键保留最后一项。 |
| `ToMapWith(f, merge)` | `map[K]V` | 提取键值对，仅在键重复时调用 `merge(old, next)`。 |
| `ToGroups(func(T) K)` | `map[K][]T` | 直接收集每个键对应的全部元素。 |
| `ToGroupMap(func(T) (K, V))` | `map[K][]V` | 直接收集每个键对应的全部映射值。 |
| `Partition(func(T) bool)` | `([]T, []T)` | 一次遍历返回匹配和不匹配的两个切片，各自保持原顺序。 |
| `Count()` | `int` | 统计元素数量。 |
| `CountBy(func(T) K)` | `map[K]int` | 按键计数。 |
| `Reduce(zero, func(U, T) U)` | `U` | 从初始值开始折叠，返回最终结果。 |
| `ReduceBy(key, initial, reduce)` | `map[K]U` | 每个键调用一次 `initial()`，随后对该键的每项执行 `reduce(acc, item)`。 |
| `ForEach(func(T))` | — | 按消费顺序对每项调用回调。 |

### Pairs

`Pairs[K, V]` 处理键值对。可以从 map、`iter.Seq2` 或 `Chain.Enumerate()` 创建。

#### 键值对转换与筛选

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `Filter(func(K, V) bool)` | `Pairs[K, V]` | 按键和值筛选。 |
| `FilterKeys(func(K) bool)` | `Pairs[K, V]` | 只按键筛选。 |
| `FilterValues(func(V) bool)` | `Pairs[K, V]` | 只按值筛选。 |
| `Map(func(K, V) U)` | `Chain[U]` | 将每个键值对映射为单值。 |
| `MapFilter(func(K, V) (U, bool))` | `Chain[U]` | 将键值对映射为单值，只保留第二个返回值为 true 的结果。 |
| `MapKeys(func(K) K2)` | `Pairs[K2, V]` | 转换键，保留原值。 |
| `MapValues(func(V) U)` | `Pairs[K, U]` | 转换值，保留原键。 |
| `Keys()` | `Chain[K]` | 提取键。 |
| `Values()` | `Chain[V]` | 提取值。 |
| `Concat(other)` | `Pairs[K, V]` | 顺序拼接另一个键值对序列。 |
| `Take(n)` | `Pairs[K, V]` | 最多取前 n 对。 |
| `Drop(n)` | `Pairs[K, V]` | 跳过前 n 对。 |
| `TakeWhile(func(K, V) bool)` | `Pairs[K, V]` | 取连续匹配的前缀。 |
| `DropWhile(func(K, V) bool)` | `Pairs[K, V]` | 跳过连续匹配的前缀。 |
| `Reverse()` | `Pairs[K, V]` | 缓存后逆序输出。 |
| `Seq2()` | `iter.Seq2[K, V]` | 返回标准库键值对迭代器。 |

#### 收集与查找

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `ToMap()` | `map[K]V` | 重复键保留最后一个值。 |
| `ToMapWith(merge)` | `map[K]V` | 重复键按消费顺序调用 `merge(old, next)`。 |
| `ToPairs()` | `[]Pair[K, V]` | 收集为带 `Key`、`Value` 字段的结构体切片。 |
| `Count()` | `int` | 统计键值对数量。 |
| `First()` | `(K, V, bool)` | 取第一个键值对。 |
| `Find(func(K, V) bool)` | `(K, V, bool)` | 取第一个匹配的键值对。 |
| `Any(func(K, V) bool)` | `bool` | 判断是否存在匹配的键值对。 |
| `All(func(K, V) bool)` | `bool` | 判断是否所有键值对都匹配。 |
| `Reduce(zero, func(U, K, V) U)` | `U` | 将键值对折叠为一个结果。 |
| `ForEach(func(K, V))` | — | 逐对调用回调。 |

### Groups

`GroupBy` 和 `GroupMap` 返回 `Groups[K, T]`。每组由一个键和一个切片组成。

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `Filter(func(K, []T) bool)` | `Groups[K, T]` | 按键和组内元素筛选整组。 |
| `Map(func(K, []T) U)` | `Chain[U]` | 将每组映射为单值。 |
| `MapValues(func([]T) U)` | `Pairs[K, U]` | 转换每组的切片，保留分组键。 |
| `Keys()` | `Chain[K]` | 提取分组键。 |
| `ToMap()` | `map[K][]T` | 收集为分组 map。 |
| `ToPairs()` | `[]Pair[K, []T]` | 收集为分组键和切片的键值对。 |
| `Count()` | `int` | 统计组数，而非元素总数。 |
| `ForEach(func(K, []T))` | — | 对每个组调用回调。 |
| `Seq2()` | `iter.Seq2[K, []T]` | 返回分组迭代器。 |

### Chunks

`Chunk`、`ChunkBy` 和 `Window` 返回 `Chunks[T]`。后续操作以整块切片为单位。

| 调用 | 返回值 | 说明 |
| --- | --- | --- |
| `Filter(func([]T) bool)` | `Chunks[T]` | 筛选整块。 |
| `Map(func([]T) U)` | `Chain[U]` | 将每块映射为一个值。 |
| `Take(n)` | `Chunks[T]` | 最多取前 n 块。 |
| `Drop(n)` | `Chunks[T]` | 跳过前 n 块。 |
| `TakeWhile(func([]T) bool)` | `Chunks[T]` | 取连续匹配的前缀块。 |
| `DropWhile(func([]T) bool)` | `Chunks[T]` | 跳过连续匹配的前缀块。 |
| `ToSlice()` | `[][]T` | 收集为二维切片。 |
| `Count()` | `int` | 统计块数。 |
| `First()` | `([]T, bool)` | 取第一块。 |
| `ForEach(func([]T))` | — | 对每块调用回调。 |
| `Seq()` | `iter.Seq[[]T]` | 返回分块迭代器。 |

## 许可证

采用 [MIT 许可证](LICENSE)。
