package gchain

import "cmp"

// Last 返回最后一个元素，空 sequence 返回零值和 false。
func (c Chain[T]) Last() (T, bool) {
	var last T
	ok := false
	for value := range c.Seq() {
		last, ok = value, true
	}
	return last, ok
}

// FindLast 返回最后一个匹配 f 的元素，没有匹配时返回零值和 false。
func (c Chain[T]) FindLast(f func(T) bool) (T, bool) {
	if f == nil {
		panic("gchain: nil FindLast function")
	}
	return c.Filter(f).Last()
}

// Nth 返回从 0 开始的第 n 个元素，超出范围返回零值和 false，负索引会 panic。
func (c Chain[T]) Nth(n int) (T, bool) {
	if n < 0 {
		panic("gchain: negative Nth index")
	}
	return c.Drop(n).First()
}

// Single 仅在恰有一个元素时返回该元素和 true，最多消费两个元素。
func (c Chain[T]) Single() (T, bool) {
	var single T
	ok := false
	for value := range c.Seq() {
		if ok {
			var zero T
			return zero, false
		}
		single, ok = value, true
	}
	return single, ok
}

// MinBy 按 cmp.Compare 的顺序返回 key 最小的第一个元素，空 sequence 返回零值和 false。
func (c Chain[T]) MinBy[K cmp.Ordered](key func(T) K) (T, bool) {
	if key == nil {
		panic("gchain: nil MinBy function")
	}
	return c.extremeBy(key, -1)
}

// MaxBy 按 cmp.Compare 的顺序返回 key 最大的第一个元素，空 sequence 返回零值和 false。
func (c Chain[T]) MaxBy[K cmp.Ordered](key func(T) K) (T, bool) {
	if key == nil {
		panic("gchain: nil MaxBy function")
	}
	return c.extremeBy(key, 1)
}

func (c Chain[T]) extremeBy[K cmp.Ordered](key func(T) K, order int) (T, bool) {
	var best T
	var bestKey K
	ok := false
	for value := range c.Seq() {
		k := key(value)
		if !ok || cmp.Compare(k, bestKey) == order {
			best, bestKey, ok = value, k, true
		}
	}
	return best, ok
}
