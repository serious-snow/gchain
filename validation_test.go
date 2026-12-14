package gchain_test

import (
	"testing"

	"github.com/serious-snow/gchain"
)

func TestInvalidOperationArguments(t *testing.T) {
	chain := gchain.From([]int{1})
	key := func(n int) int { return n }
	pair := func(n int) (int, int) { return n, n }
	initial := func() int { return 0 }
	add := func(a, b int) int { return a + b }
	for name, run := range map[string]func(){
		"ReduceBy key":           func() { chain.ReduceBy[int, int](nil, initial, add) },
		"ReduceBy initial":       func() { chain.ReduceBy(key, nil, add) },
		"ReduceBy reduce":        func() { chain.ReduceBy(key, initial, nil) },
		"ToMapWith mapper":       func() { chain.ToMapWith[int, int](nil, add) },
		"ToMapWith merge":        func() { chain.ToMapWith(pair, nil) },
		"Pairs.ToMapWith":        func() { chain.Enumerate().ToMapWith(nil) },
		"Partition":              func() { chain.Partition(nil) },
		"FlatMapSeq":             func() { chain.FlatMapSeq[int](nil) },
		"Scan":                   func() { chain.Scan(0, nil) },
		"Tap":                    func() { chain.Tap(nil) },
		"ChunkBy":                func() { chain.ChunkBy[int](nil) },
		"Window size zero":       func() { chain.Window(0, 1) },
		"Window size negative":   func() { chain.Window(-1, 1) },
		"Window step zero":       func() { chain.Window(1, 0) },
		"Window step negative":   func() { chain.Window(1, -1) },
		"FindLast":               func() { chain.FindLast(nil) },
		"Nth negative":           func() { chain.Nth(-1) },
		"MinBy":                  func() { chain.MinBy[int](nil) },
		"MaxBy":                  func() { chain.MaxBy[int](nil) },
		"UnionBy":                func() { chain.UnionBy[int](chain, nil) },
		"IntersectBy":            func() { chain.IntersectBy[int](chain, nil) },
		"ExceptBy":               func() { chain.ExceptBy[int](chain, nil) },
		"DistinctUntilChangedBy": func() { chain.DistinctUntilChangedBy[int](nil) },
	} {
		t.Run(name, func(t *testing.T) {
			mustPanic(t, run)
		})
	}
}
