package gchain_test

import (
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/serious-snow/gchain"
)

func TestReduceByIndependentAccumulators(t *testing.T) {
	initialized := 0
	result := gchain.From([]string{"ax", "bx", "ay", "ax"}).ReduceBy(
		func(s string) byte { return s[0] },
		func() map[byte]int {
			initialized++
			return make(map[byte]int)
		},
		func(counts map[byte]int, s string) map[byte]int {
			counts[s[1]]++
			return counts
		},
	)
	want := map[byte]map[byte]int{'a': {'x': 2, 'y': 1}, 'b': {'x': 1}}
	if initialized != 2 || !reflect.DeepEqual(result, want) {
		t.Fatalf("initialized=%d, result=%v, want 2 independent groups %v", initialized, result, want)
	}
}

func TestReduceByOrderAndZeroValue(t *testing.T) {
	chain := gchain.From([]int{0, 1, 2, 4, 3})
	calls := 0
	got := chain.ReduceBy(
		func(n int) int { return n % 2 },
		func() int { calls++; return 0 },
		func(acc, n int) int { return 10*acc + n },
	)
	if calls != 2 || !maps.Equal(got, map[int]int{0: 24, 1: 13}) {
		t.Fatalf("ReduceBy()=%v, initial called %d times", got, calls)
	}
}

func TestToMapWith(t *testing.T) {
	values := []int{0, 2, 3, 4}
	pair := func(n int) (int, int) { return n % 2, n }
	merges := 0
	merge := func(old, next int) int {
		merges++
		return old*10 + next
	}
	want := map[int]int{0: 24, 1: 3}
	got := gchain.From(values).ToMapWith(pair, merge)
	if merges != 2 || !maps.Equal(got, want) {
		t.Fatalf("Chain.ToMapWith()=%v, merge called %d times", got, merges)
	}

	merges = 0
	got = gchain.From(values).Enumerate().MapKeys(func(i int) int {
		return values[i] % 2
	}).ToMapWith(merge)
	if merges != 2 || !maps.Equal(got, want) {
		t.Fatalf("Pairs.ToMapWith()=%v, merge called %d times", got, merges)
	}
}

func TestPartitionSinglePass(t *testing.T) {
	sourceCalls, predicateCalls := 0, 0
	chain := gchain.FromSeq(func(yield func(int) bool) {
		sourceCalls++
		for _, n := range []int{3, 4, 2, 1, 3} {
			if !yield(n) {
				return
			}
		}
	})
	even, odd := chain.Partition(func(n int) bool {
		predicateCalls++
		return n%2 == 0
	})
	if sourceCalls != 1 || predicateCalls != 5 {
		t.Fatalf("source calls=%d, predicate calls=%d", sourceCalls, predicateCalls)
	}
	if !slices.Equal(even, []int{4, 2}) || !slices.Equal(odd, []int{3, 1, 3}) {
		t.Fatalf("Partition()=(%v, %v)", even, odd)
	}
}

func TestEmptyAggregations(t *testing.T) {
	var empty gchain.Chain[int]
	key := func(n int) int { return n }
	add := func(a, b int) int { return a + b }
	grouped := empty.ReduceBy(key, func() int { t.Fatal("unexpected initial"); return 0 }, add)
	merged := empty.ToMapWith(func(n int) (int, int) { return n, n }, add)
	pairs := empty.Enumerate().ToMapWith(add)
	yes, no := empty.Partition(func(int) bool { return true })
	if grouped == nil || merged == nil || pairs == nil || yes == nil || no == nil ||
		len(grouped)+len(merged)+len(pairs)+len(yes)+len(no) != 0 {
		t.Fatalf("want non-nil empty results, got %v %v %v %v %v", grouped, merged, pairs, yes, no)
	}
}
