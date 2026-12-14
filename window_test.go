package gchain_test

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/serious-snow/gchain"
)

func TestChunkByRuns(t *testing.T) {
	values := []string{"a1", "a2", "b1", "a3", "a4"}
	calls := 0
	chunks := gchain.From(values).ChunkBy(func(s string) byte {
		calls++
		return s[0]
	})
	if calls != 0 {
		t.Fatal("ChunkBy ran before consumption")
	}
	first, ok := chunks.First()
	if !ok || !slices.Equal(first, []string{"a1", "a2"}) || calls != 3 {
		t.Fatalf("First()=(%v, %t), consumed %d elements, want 3 including lookahead", first, ok, calls)
	}

	calls = 0
	got := chunks.ToSlice()
	want := [][]string{{"a1", "a2"}, {"b1"}, {"a3", "a4"}}
	if !reflect.DeepEqual(got, want) || calls != len(values) {
		t.Fatalf("ChunkBy()=%v, key calls=%d", got, calls)
	}
	got[0][0] = "changed"
	if values[0] != "a1" || !reflect.DeepEqual(chunks.ToSlice(), want) {
		t.Fatal("mutating a chunk changed the source or subsequent results")
	}
}

func TestChunkByBoundaries(t *testing.T) {
	for _, tc := range []struct {
		input []int
		want  [][]int
	}{
		{nil, [][]int{}},
		{[]int{0}, [][]int{{0}}},
		{[]int{0, 0, 0}, [][]int{{0, 0, 0}}},
		{[]int{0, 1, 0}, [][]int{{0}, {1}, {0}}},
	} {
		got := gchain.From(tc.input).ChunkBy(func(n int) int { return n }).ToSlice()
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("ChunkBy(%v)=%v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestWindowAgainstSlice(t *testing.T) {
	values := []int{0, 1, 2, 3, 4, 5, 6, 7}
	for n := 0; n <= len(values); n++ {
		for size := 1; size <= 9; size++ {
			for step := 1; step <= 9; step++ {
				want := [][]int{}
				for start := 0; start+size <= n; start += step {
					want = append(want, values[start:start+size])
				}
				got := gchain.From(values[:n]).Window(size, step).ToSlice()
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("n=%d Window(%d,%d)=%v, want %v", n, size, step, got, want)
				}
			}
		}
	}
}

func TestWindowOwnershipAndEarlyStop(t *testing.T) {
	values := []int{1, 2, 3, 4, 5, 6}
	reads := 0
	windows := gchain.FromSeq(slices.Values(values)).
		Tap(func(int) { reads++ }).
		Window(3, 1)
	if reads != 0 {
		t.Fatal("Window ran before consumption")
	}
	var got [][]int
	windows.Take(2).ForEach(func(window []int) {
		got = append(got, slices.Clone(window))
		window[1] = -1
	})
	if !reflect.DeepEqual(got, [][]int{{1, 2, 3}, {2, 3, 4}}) || reads != 4 {
		t.Fatalf("got %v after %d reads", got, reads)
	}
	replay := windows.ToSlice()
	replay[0][2] = -1
	if values[2] != 3 || replay[1][1] != 3 || replay[2][0] != 3 {
		t.Fatalf("windows share storage: %v", replay)
	}
}

func TestWindowSourceGrowsAfterConstruction(t *testing.T) {
	values := map[int]int{1: 1, 2: 2}
	windows := gchain.FromMap(values).Values().Window(2, 2)
	values[3], values[4] = 3, 4

	got := windows.ToSlice()
	if len(got) != 2 {
		t.Fatalf("got %v, want two windows", got)
	}
	all := slices.Concat(got...)
	slices.Sort(all)
	if !slices.Equal(all, []int{1, 2, 3, 4}) {
		t.Fatalf("unexpected windows: %v", got)
	}
}

func TestWindowLargeArguments(t *testing.T) {
	values := []int{1, 2, 3}
	chain := gchain.From(values)
	for _, source := range []gchain.Chain[int]{
		chain,
		chain.Filter(func(n int) bool { return n > 0 }),
		gchain.FromSeq(slices.Values(values)),
	} {
		if got := source.Window(math.MaxInt, 1).Count(); got != 0 {
			t.Fatalf("oversize window count=%d", got)
		}
	}
	if got := chain.Window(2, math.MaxInt).ToSlice(); !reflect.DeepEqual(got, [][]int{{1, 2}}) {
		t.Fatalf("large step windows=%v", got)
	}
}
