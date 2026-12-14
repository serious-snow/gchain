package gchain_test

import (
	"slices"
	"testing"

	"github.com/serious-snow/gchain"
)

var (
	benchmarkSliceSink   []int
	benchmarkMapSink     map[int]int
	benchmarkGroupsSink  map[int][]int
	benchmarkWindowsSink [][]int
)

func BenchmarkChainToSliceFromSlice(b *testing.B) {
	values := benchmarkInts(1024)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkSliceSink = gchain.From(values).ToSlice()
	}
}

func BenchmarkChainToSliceAfterFilter(b *testing.B) {
	values := benchmarkInts(1024)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkSliceSink = gchain.From(values).
			Filter(func(value int) bool {
				return value%2 == 0
			}).
			ToSlice()
	}
}

func BenchmarkChainToMapFromSlice(b *testing.B) {
	values := benchmarkInts(1024)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkMapSink = gchain.From(values).ToMap(func(value int) (int, int) {
			return value, value * 2
		})
	}
}

func BenchmarkPairsToMapFromMap(b *testing.B) {
	values := benchmarkIntMap(1024)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkMapSink = gchain.FromMap(values).ToMap()
	}
}

func BenchmarkGroupByToMap(b *testing.B) {
	values := benchmarkInts(1024)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkGroupsSink = gchain.From(values).
			GroupBy(func(value int) int {
				return value % 16
			}).
			ToMap()
	}
}

func BenchmarkKeyedSum(b *testing.B) {
	values := benchmarkInts(1024)
	key := func(n int) int { return n % 16 }
	sum := func(acc, n int) int { return acc + n }

	b.Run("ReduceBy", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchmarkMapSink = gchain.From(values).ReduceBy(key, func() int { return 0 }, sum)
		}
	})
	b.Run("GroupByMapValues", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			benchmarkMapSink = gchain.From(values).GroupBy(key).
				MapValues(func(group []int) int {
					return gchain.From(group).Reduce(0, sum)
				}).ToMap()
		}
	})
}

func BenchmarkWindow(b *testing.B) {
	values := benchmarkInts(4096)
	source := gchain.From(values)
	unknown := gchain.FromSeq(slices.Values(values))

	for _, tc := range []struct {
		name   string
		chunks gchain.Chunks[int]
	}{
		{"Chunk", source.Chunk(128)},
		{"Adjacent", source.Window(128, 128)},
		{"Gapped", source.Window(128, 192)},
		{"Overlapping", source.Window(128, 64)},
		{"FromSeq", unknown.Window(128, 128)},
		{"TakeOne", source.Window(128, 128).Take(1)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchmarkWindowsSink = tc.chunks.ToSlice()
			}
		})
	}
}

func BenchmarkReverseToSlice(b *testing.B) {
	values := benchmarkInts(1024)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkSliceSink = gchain.From(values).
			Reverse().
			ToSlice()
	}
}

func benchmarkInts(count int) []int {
	values := make([]int, count)
	for index := range values {
		values[index] = index
	}
	return values
}

func benchmarkIntMap(count int) map[int]int {
	values := make(map[int]int, count)
	for index := 0; index < count; index++ {
		values[index] = index
	}
	return values
}
