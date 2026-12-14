package gchain_test

import (
	"slices"
	"testing"

	"github.com/serious-snow/gchain"
)

func TestSetOperationsOrderAndReplay(t *testing.T) {
	left := gchain.From([]string{"b1", "a1", "a2", "c1", "b2", "d1", "d2"})
	right := gchain.From([]string{"c2", "e1", "b3", "e2", "f1"})
	key := func(s string) byte { return s[0] }
	var empty gchain.Chain[string]
	for _, tc := range []struct {
		name  string
		chain gchain.Chain[string]
		want  []string
	}{
		{"union", left.UnionBy(right, key), []string{"b1", "a1", "c1", "d1", "e1", "f1"}},
		{"intersect", left.IntersectBy(right, key), []string{"b1", "c1"}},
		{"except", left.ExceptBy(right, key), []string{"a1", "d1"}},
		{"adjacent", left.DistinctUntilChangedBy(key), []string{"b1", "a1", "c1", "b2", "d1"}},
		{"union empty left", empty.UnionBy(right, key), []string{"c2", "e1", "b3", "f1"}},
		{"intersect empty right", left.IntersectBy(empty, key), nil},
		{"except empty right", left.ExceptBy(empty, key), []string{"b1", "a1", "c1", "d1"}},
		{"except all", left.ExceptBy(left, key), nil},
		{"adjacent empty", empty.DistinctUntilChangedBy(key), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 2 {
				if got := tc.chain.ToSlice(); !slices.Equal(got, tc.want) {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestSetConsumption(t *testing.T) {
	var reads []int
	record := func(n int) { reads = append(reads, n) }
	left := gchain.From([]int{1, 2, 2, 3, 4, 5}).Tap(record)
	right := gchain.From([]int{13, 12, 12}).Tap(record)
	key := func(n int) int { return n % 10 }

	for _, tc := range []struct {
		name        string
		chain       gchain.Chain[int]
		want, reads []int
	}{
		{"union stops on left", left.UnionBy(right, key).Take(2), []int{1, 2}, []int{1, 2}},
		{"intersect exhausts keys", left.IntersectBy(right, key), []int{2, 3}, []int{13, 12, 12, 1, 2, 2, 3}},
		{"intersect stops on left", left.IntersectBy(right, key).Take(1), []int{2}, []int{13, 12, 12, 1, 2}},
		{"intersect skips left", left.IntersectBy(gchain.Chain[int]{}, key), nil, nil},
		{"except stops on left", left.ExceptBy(right, key).Take(1), []int{1}, []int{13, 12, 12, 1}},
		{"no index if unused", left.ExceptBy(right, key).Take(0), nil, nil},
		{"adjacent stops", left.DistinctUntilChangedBy(key).Take(3), []int{1, 2, 3}, []int{1, 2, 2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if len(reads) != 0 {
				t.Fatalf("premature reads: %v", reads)
			}
			got := tc.chain.ToSlice()
			if !slices.Equal(got, tc.want) || !slices.Equal(reads, tc.reads) {
				t.Fatalf("got %v after reads %v, want %v after %v", got, reads, tc.want, tc.reads)
			}
			reads = nil
		})
	}
}

func TestDistinctUntilChangedByZeroKey(t *testing.T) {
	got := gchain.From([]int{0, 0, 1, 0, 0}).
		DistinctUntilChangedBy(func(n int) int { return n }).
		ToSlice()
	if !slices.Equal(got, []int{0, 1, 0}) {
		t.Fatalf("DistinctUntilChangedBy()=%v", got)
	}
}
