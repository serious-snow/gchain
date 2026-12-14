package gchain

// UnionBy 先左后右按 key 取并集，保留首次出现的元素。
func (c Chain[T]) UnionBy[K comparable](other Chain[T], key func(T) K) Chain[T] {
	if key == nil {
		panic("gchain: nil UnionBy function")
	}
	return c.Concat(other).DistinctBy(key)
}

// IntersectBy 先收集右侧 key，再按左侧顺序产出每个共有 key 的第一个元素。
func (c Chain[T]) IntersectBy[K comparable](other Chain[T], key func(T) K) Chain[T] {
	if key == nil {
		panic("gchain: nil IntersectBy function")
	}

	return Chain[T]{
		size: c.size.asUpperBound(),
		seq: func(yield func(T) bool) {
			remaining := other.keySet(key)
			if len(remaining) == 0 {
				return
			}
			for value := range c.Seq() {
				k := key(value)
				if _, ok := remaining[k]; !ok {
					continue
				}
				delete(remaining, k)
				if !yield(value) || len(remaining) == 0 {
					return
				}
			}
		},
	}
}

// ExceptBy 先收集右侧 key，再按左侧顺序产出每个仅在左侧出现的 key 的第一个元素。
func (c Chain[T]) ExceptBy[K comparable](other Chain[T], key func(T) K) Chain[T] {
	if key == nil {
		panic("gchain: nil ExceptBy function")
	}

	return Chain[T]{
		size: c.size.asUpperBound(),
		seq: func(yield func(T) bool) {
			seen := other.keySet(key)
			for value := range c.Seq() {
				k := key(value)
				if _, ok := seen[k]; ok {
					continue
				}
				seen[k] = struct{}{}
				if !yield(value) {
					return
				}
			}
		},
	}
}

func (c Chain[T]) keySet[K comparable](key func(T) K) map[K]struct{} {
	keys := make(map[K]struct{})
	for value := range c.Seq() {
		keys[key(value)] = struct{}{}
	}
	return keys
}

// DistinctUntilChangedBy 只保留连续相同 key 的首个元素，不记录全部历史 key。
func (c Chain[T]) DistinctUntilChangedBy[K comparable](key func(T) K) Chain[T] {
	if key == nil {
		panic("gchain: nil DistinctUntilChangedBy function")
	}

	return Chain[T]{
		size: c.size.asUpperBound(),
		seq: func(yield func(T) bool) {
			var previous K
			havePrevious := false
			for value := range c.Seq() {
				k := key(value)
				if havePrevious && previous == k {
					continue
				}
				previous, havePrevious = k, true
				if !yield(value) {
					return
				}
			}
		},
	}
}
