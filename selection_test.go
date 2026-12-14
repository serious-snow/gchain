package gchain_test

import (
	"math"
	"testing"

	"github.com/serious-snow/gchain"
)

func TestSelection(t *testing.T) {
	chain := gchain.From([]int{5, 2, 6, 0})
	if v, ok := chain.Last(); v != 0 || !ok {
		t.Fatalf("Last()=(%d,%t)", v, ok)
	}
	if v, ok := chain.FindLast(func(n int) bool { return n > 1 }); v != 6 || !ok {
		t.Fatalf("FindLast()=(%d,%t)", v, ok)
	}
	if v, ok := chain.FindLast(func(n int) bool { return n < 0 }); v != 0 || ok {
		t.Fatalf("no match: FindLast()=(%d,%t)", v, ok)
	}
	if v, ok := chain.Drop(3).Single(); v != 0 || !ok {
		t.Fatalf("Single()=(%d,%t)", v, ok)
	}
}

func TestSelectionEarlyStop(t *testing.T) {
	reads := 0
	chain := gchain.From([]int{5, 6, 7, 8}).Tap(func(int) { reads++ })
	for _, tc := range []struct {
		index, want, reads int
		ok                 bool
	}{
		{0, 5, 1, true},
		{2, 7, 3, true},
		{3, 8, 4, true},
		{4, 0, 4, false},
		{math.MaxInt, 0, 4, false},
	} {
		reads = 0
		v, ok := chain.Nth(tc.index)
		if v != tc.want || ok != tc.ok || reads != tc.reads {
			t.Fatalf("Nth(%d)=(%d,%t), reads=%d", tc.index, v, ok, reads)
		}
	}
	reads = 0
	if v, ok := chain.Single(); v != 0 || ok || reads != 2 {
		t.Fatalf("Single()=(%d,%t), reads=%d", v, ok, reads)
	}
}

func TestExtremaFirstTie(t *testing.T) {
	chain := gchain.From([]string{"aa", "b", "ccc", "d", "eee"})
	calls := 0
	key := func(s string) int { calls++; return len(s) }
	if got, ok := chain.MinBy(key); !ok || got != "b" || calls != 5 {
		t.Fatalf("MinBy()=(%q,%t), calls=%d", got, ok, calls)
	}
	calls = 0
	if got, ok := chain.MaxBy(key); !ok || got != "ccc" || calls != 5 {
		t.Fatalf("MaxBy()=(%q,%t), calls=%d", got, ok, calls)
	}
}

func TestExtremaNaN(t *testing.T) {
	chain := gchain.From([]float64{1, math.NaN(), 2})
	key := func(n float64) float64 { return n }
	if got, ok := chain.MinBy(key); !ok || !math.IsNaN(got) {
		t.Fatalf("MinBy()=(%v,%t)", got, ok)
	}
	if got, ok := chain.MaxBy(key); !ok || got != 2 {
		t.Fatalf("MaxBy()=(%v,%t)", got, ok)
	}
}

func TestEmptySelection(t *testing.T) {
	var empty gchain.Chain[int]
	key := func(n int) int { return n }
	check := func(value int, ok bool) {
		t.Helper()
		if value != 0 || ok {
			t.Fatalf("got (%d,%t), want (0,false)", value, ok)
		}
	}
	check(empty.Last())
	check(empty.FindLast(func(int) bool { return true }))
	check(empty.Nth(0))
	check(empty.Single())
	check(empty.MinBy(key))
	check(empty.MaxBy(key))
}
