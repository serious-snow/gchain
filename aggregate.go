package gchain

// ReduceBy 按 key 累积元素，每个新 key 只调用一次 initial。
// reduce 按消费顺序执行，不保存各组的原始元素。
func (c Chain[T]) ReduceBy[K comparable, U any](key func(T) K, initial func() U, reduce func(U, T) U) map[K]U {
	if key == nil || initial == nil || reduce == nil {
		panic("gchain: nil ReduceBy function")
	}

	result := make(map[K]U)
	for value := range c.Seq() {
		k := key(value)
		acc, ok := result[k]
		if !ok {
			acc = initial()
		}
		result[k] = reduce(acc, value)
	}
	return result
}

// ToMapWith 使用 f 产出 key-value pair，重复 key 时按消费顺序调用 merge(已有值, 新值)。
func (c Chain[T]) ToMapWith[K comparable, V any](f func(T) (K, V), merge func(V, V) V) map[K]V {
	if f == nil {
		panic("gchain: nil ToMapWith function")
	}

	return FromSeq2(func(yield func(K, V) bool) {
		c.Seq()(func(value T) bool {
			return yield(f(value))
		})
	}).ToMapWith(merge)
}

// ToMapWith 收集为 Go map，仅在 key 重复时调用 merge(已有值, 新值)。
func (p Pairs[K, V]) ToMapWith(merge func(V, V) V) map[K]V {
	if merge == nil {
		panic("gchain: nil ToMapWith function")
	}

	result := make(map[K]V)
	for k, value := range p.Seq2() {
		if previous, ok := result[k]; ok {
			value = merge(previous, value)
		}
		result[k] = value
	}
	return result
}

// Partition 一次遍历将元素分为匹配和不匹配两个 slice，各自保留消费顺序。
func (c Chain[T]) Partition(predicate func(T) bool) (matched, unmatched []T) {
	if predicate == nil {
		panic("gchain: nil Partition function")
	}

	matched, unmatched = []T{}, []T{}
	for value := range c.Seq() {
		if predicate(value) {
			matched = append(matched, value)
		} else {
			unmatched = append(unmatched, value)
		}
	}
	return matched, unmatched
}
