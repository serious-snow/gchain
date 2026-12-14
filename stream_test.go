package gchain_test

import (
	"iter"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/serious-snow/gchain"
)

func TestFlatMapSeqNestedStop(t *testing.T) {
	var outer, inner int
	chain := gchain.From([]int{0, 1, 2, 3}).FlatMapSeq(func(n int) iter.Seq[int] {
		outer++
		if n == 0 {
			return nil
		}
		return func(yield func(int) bool) {
			for i := range 3 {
				inner++
				if !yield(10*n + i) {
					return
				}
			}
		}
	})
	if outer != 0 || inner != 0 {
		t.Fatal("FlatMapSeq executed before consumption")
	}
	got := chain.Take(4).ToSlice()
	if !slices.Equal(got, []int{10, 11, 12, 20}) || outer != 3 || inner != 4 {
		t.Fatalf("got %v, outer=%d, inner=%d", got, outer, inner)
	}
}

func TestFlatMapSeqReplay(t *testing.T) {
	chain := gchain.From([]string{"a b", " ", "c"}).FlatMapSeq(strings.FieldsSeq)
	for range 2 {
		if got := chain.ToSlice(); !slices.Equal(got, []string{"a", "b", "c"}) {
			t.Fatalf("FlatMapSeq()=%v", got)
		}
	}
}

func TestScanAndTap(t *testing.T) {
	var seen []int
	calls := 0
	chain := gchain.From([]int{1, 2, 3}).
		Tap(func(n int) { seen = append(seen, n) }).
		Scan("x", func(acc string, n int) string {
			calls++
			return acc + strconv.Itoa(n)
		})
	if len(seen) != 0 || calls != 0 {
		t.Fatal("Scan or Tap ran before consumption")
	}
	if got := chain.Take(2).ToSlice(); !slices.Equal(got, []string{"x1", "x12"}) ||
		!slices.Equal(seen, []int{1, 2}) || calls != 2 {
		t.Fatalf("Take(2)=%v, seen=%v, calls=%d", got, seen, calls)
	}
	if got := chain.ToSlice(); !slices.Equal(got, []string{"x1", "x12", "x123"}) ||
		!slices.Equal(seen, []int{1, 2, 1, 2, 3}) || calls != 5 {
		t.Fatalf("replay=%v, seen=%v, calls=%d", got, seen, calls)
	}
}

func TestEmptyStream(t *testing.T) {
	var empty gchain.Chain[int]
	got := empty.Tap(func(int) { t.Fatal("unexpected tap") }).
		Scan(42, func(a, b int) int { return a + b }).
		FlatMapSeq(func(n int) iter.Seq[int] { return slices.Values([]int{n}) }).
		ToSlice()
	if len(got) != 0 {
		t.Fatalf("empty Scan must not emit the seed: %v", got)
	}
}
