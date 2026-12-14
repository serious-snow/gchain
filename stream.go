package gchain

import "iter"

// FlatMapSeq 按消费顺序展开 iterator。nil iterator 视为空，早停会终止内外两层迭代。
func (c Chain[T]) FlatMapSeq[U any](f func(T) iter.Seq[U]) Chain[U] {
	if f == nil {
		panic("gchain: nil FlatMapSeq function")
	}

	return FromSeq(func(yield func(U) bool) {
		for value := range c.Seq() {
			seq := f(value)
			if seq == nil {
				continue
			}
			for mapped := range seq {
				if !yield(mapped) {
					return
				}
			}
		}
	})
}

// Scan 从 zero 开始逐步累积，只产出每次调用 f 后的结果。
// zero 和累积结果按值传递，不深拷贝其中的引用。
func (c Chain[T]) Scan[U any](zero U, f func(U, T) U) Chain[U] {
	if f == nil {
		panic("gchain: nil Scan function")
	}

	return Chain[U]{
		size: c.size,
		seq: func(yield func(U) bool) {
			acc := zero
			for value := range c.Seq() {
				acc = f(acc, value)
				if !yield(acc) {
					return
				}
			}
		},
	}
}

// Tap 在元素传给下游之前调用 f，不改变元素或顺序。
func (c Chain[T]) Tap(f func(T)) Chain[T] {
	if f == nil {
		panic("gchain: nil Tap function")
	}

	return c.Map(func(value T) T {
		f(value)
		return value
	})
}
