package gchain_test

import (
	"iter"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/serious-snow/gchain"
)

// 固定种子，交替使用已知长度和未知长度的源，与直接遍历切片的结果对照。
func TestRandomizedAgainstSlices(t *testing.T) {
	rng := rand.New(rand.NewPCG(2026, 1214))
	randomSlice := func() []int {
		values := make([]int, rng.IntN(50))
		for i := range values {
			values[i] = rng.IntN(31) - 15
		}
		return values
	}
	trials := 10000
	if testing.Short() {
		trials = 100
	}
	for i := range trials {
		a, b := randomSlice(), randomSlice()
		source := gchain.From(a)
		if i%2 == 1 {
			source = gchain.FromSeq(slices.Values(a))
		}
		size, step, take := rng.IntN(20)+1, rng.IntN(25)+1, rng.IntN(10)
		checkWindows(t, source, a, size, step, take)
		checkSets(t, source, a, b)
		checkStreams(t, source, a, take)
		checkAggregates(t, source, a)
		checkSelection(t, source, a, rng.IntN(55))
	}
}

// 保留重复键，并用非交换运算检查合并顺序。
func remainderKey(x int) int     { return x % 5 }
func evenValue(x int) bool       { return x%2 == 0 }
func combineValues(a, b int) int { return a*7 - b }

func checkWindows(t *testing.T, source gchain.Chain[int], values []int, size, step, take int) {
	t.Helper()
	var windows, groups [][]int
	for i := 0; i+size <= len(values); i += step {
		windows = append(windows, values[i:i+size])
	}
	var runs []int
	for i, v := range values {
		if i == 0 || remainderKey(values[i-1]) != remainderKey(v) {
			runs = append(runs, v)
			groups = append(groups, nil)
		}
		last := len(groups) - 1
		groups[last] = append(groups[last], v)
	}
	if got := source.DistinctUntilChangedBy(remainderKey).ToSlice(); !slices.Equal(got, runs) {
		t.Fatalf("DistinctUntilChangedBy: input %v, got %v, want %v", values, got, runs)
	}
	check := func(name string, chunks gchain.Chunks[int], want [][]int) {
		prefix := want[:min(take, len(want))]
		if got := chunks.Take(take).ToSlice(); !slices.EqualFunc(got, prefix, slices.Equal[[]int]) {
			t.Fatalf("%s.Take(%d): input %v, size=%d step=%d, got %v, want %v", name, take, values, size, step, got, prefix)
		}
		if got := chunks.ToSlice(); !slices.EqualFunc(got, want, slices.Equal[[]int]) {
			t.Fatalf("%s replay: input %v, size=%d step=%d, got %v, want %v", name, values, size, step, got, want)
		}
	}
	check("Window", source.Window(size, step), windows)
	check("ChunkBy", source.ChunkBy(remainderKey), groups)
}

func checkSets(t *testing.T, left gchain.Chain[int], a, b []int) {
	t.Helper()
	var union, intersection, difference []int
	for i, v := range slices.Concat(a, b) {
		sameKey := func(x int) bool { return remainderKey(v) == remainderKey(x) }
		if slices.ContainsFunc(union, sameKey) {
			continue
		}
		union = append(union, v)
		if i < len(a) {
			if slices.ContainsFunc(b, sameKey) {
				intersection = append(intersection, v)
			} else {
				difference = append(difference, v)
			}
		}
	}
	right := gchain.FromSeq(slices.Values(b))
	check := func(name string, result gchain.Chain[int], want []int) {
		for range 2 {
			if got := result.ToSlice(); !slices.Equal(got, want) {
				t.Fatalf("%s: inputs %v, %v, got %v, want %v", name, a, b, got, want)
			}
		}
	}
	check("UnionBy", left.UnionBy(right, remainderKey), union)
	check("IntersectBy", left.IntersectBy(right, remainderKey), intersection)
	check("ExceptBy", left.ExceptBy(right, remainderKey), difference)
}

func checkStreams(t *testing.T, source gchain.Chain[int], values []int, take int) {
	t.Helper()
	var flat, scan, tapped []int
	acc := 3
	for _, v := range values {
		acc = combineValues(acc, v)
		scan = append(scan, acc)
		if v != 0 {
			flat = append(flat, v, -v)
		}
	}
	flattened := source.FlatMapSeq(func(v int) iter.Seq[int] {
		if v == 0 {
			return nil
		}
		return slices.Values([]int{v, -v})
	})
	prefix := flat[:min(take, len(flat))]
	if got := flattened.Take(take).ToSlice(); !slices.Equal(got, prefix) {
		t.Fatalf("FlatMapSeq.Take(%d): input %v, got %v, want %v", take, values, got, prefix)
	}
	if got := flattened.ToSlice(); !slices.Equal(got, flat) {
		t.Fatalf("FlatMapSeq replay: input %v, got %v, want %v", values, got, flat)
	}
	running := source.Tap(func(v int) { tapped = append(tapped, v) }).Scan(3, combineValues)
	for range 2 {
		if got := running.ToSlice(); !slices.Equal(got, scan) || !slices.Equal(tapped, values) {
			t.Fatalf("Tap.Scan: input %v, tapped %v, got %v, want %v", values, tapped, got, scan)
		}
		tapped = nil
	}
}

func checkAggregates(t *testing.T, source gchain.Chain[int], values []int) {
	t.Helper()
	var even, odd []int
	totals, merged := map[int]int{}, map[int]int{}
	for _, v := range values {
		if evenValue(v) {
			even = append(even, v)
		} else {
			odd = append(odd, v)
		}
		k := remainderKey(v)
		totals[k] += v
		if prev, ok := merged[k]; ok {
			merged[k] = combineValues(prev, v)
		} else {
			merged[k] = v
		}
	}
	if yes, no := source.Partition(evenValue); !slices.Equal(yes, even) || !slices.Equal(no, odd) {
		t.Fatalf("Partition: input %v, got %v, %v, want %v, %v", values, yes, no, even, odd)
	}
	sum := func(a, b int) int { return a + b }
	if got := source.ReduceBy(remainderKey, func() int { return 0 }, sum); !maps.Equal(got, totals) {
		t.Fatalf("ReduceBy: input %v, got %v, want %v", values, got, totals)
	}
	pair := func(v int) (int, int) { return remainderKey(v), v }
	if got := source.ToMapWith(pair, combineValues); !maps.Equal(got, merged) {
		t.Fatalf("Chain.ToMapWith: input %v, got %v, want %v", values, got, merged)
	}
	pairs := source.Enumerate().MapKeys(func(i int) int { return remainderKey(values[i]) })
	if got := pairs.ToMapWith(combineValues); !maps.Equal(got, merged) {
		t.Fatalf("Pairs.ToMapWith: input %v, got %v, want %v", values, got, merged)
	}
}

func checkSelection(t *testing.T, source gchain.Chain[int], values []int, index int) {
	t.Helper()
	one, last, lo, hi := -1, -1, -1, -1
	if len(values) == 1 {
		one = 0
	}
	for i, v := range values {
		if evenValue(v) {
			last = i
		}
		if lo < 0 || remainderKey(v) < remainderKey(values[lo]) {
			lo = i
		}
		if hi < 0 || remainderKey(v) > remainderKey(values[hi]) {
			hi = i
		}
	}
	check := func(name string, i int) func(int, bool) {
		return func(got int, ok bool) {
			exists := i >= 0 && i < len(values)
			var want int
			if exists {
				want = values[i]
			}
			if got != want || ok != exists {
				t.Fatalf("%s: input %v, index %d, got (%d,%t), want (%d,%t)", name, values, i, got, ok, want, exists)
			}
		}
	}
	check("Nth", index)(source.Nth(index))
	check("Last", len(values)-1)(source.Last())
	check("FindLast", last)(source.FindLast(evenValue))
	check("Single", one)(source.Single())
	check("MinBy", lo)(source.MinBy(remainderKey))
	check("MaxBy", hi)(source.MaxBy(remainderKey))
}

func TestUnboundedSourceStops(t *testing.T) {
	reads := 0
	ints := gchain.FromSeq(func(yield func(int) bool) {
		for i := 0; ; i++ {
			reads++
			if reads > 20 {
				t.Fatal("source did not stop")
			}
			if !yield(i) {
				return
			}
		}
	})

	if got := ints.Window(4, 6).Take(3).Count(); got != 3 || reads != 16 {
		t.Fatalf("Window: got %d windows after %d reads, want 3 after 16", got, reads)
	}

	reads = 0
	groups := ints.ChunkBy(func(n int) int { return n / 3 })
	if got := groups.Take(2).Count(); got != 2 || reads != 7 {
		t.Fatalf("ChunkBy: got %d chunks after %d reads, want 2 after 7", got, reads)
	}

	reads = 0
	common := ints.IntersectBy(gchain.From([]int{2, 4, 2}), func(v int) int { return v })
	if got := common.Count(); got != 2 || reads != 5 {
		t.Fatalf("IntersectBy: got %d items after %d reads, want 2 after 5", got, reads)
	}
}
