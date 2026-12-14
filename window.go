package gchain

// ChunkBy 按连续相同的 key 分块。除最后一块外，确定边界需要预读下一块的首个元素。
func (c Chain[T]) ChunkBy[K comparable](key func(T) K) Chunks[T] {
	if key == nil {
		panic("gchain: nil ChunkBy function")
	}

	return Chunks[T]{
		size: c.size.asUpperBound(),
		seq: func(yield func([]T) bool) {
			var chunk []T
			var previous K
			for value := range c.Seq() {
				k := key(value)
				if len(chunk) > 0 && k != previous {
					if !yield(chunk) {
						return
					}
					chunk = nil
				}
				chunk = append(chunk, value)
				previous = k
			}
			if len(chunk) > 0 {
				yield(chunk)
			}
		},
	}
}

// Window 从第一个元素开始，每隔 step 个元素产出一个长度为 size 的独立窗口。
// size 和 step 必须为正数，不足一个窗口的尾部会被丢弃。
func (c Chain[T]) Window(size, step int) Chunks[T] {
	if size <= 0 || step <= 0 {
		panic("gchain: non-positive Window size or step")
	}

	hint := c.size.window(size, step)
	return Chunks[T]{
		size: hint,
		seq: func(yield func([]T) bool) {
			var window []T
			preallocations := hint.exactCapacity()
			skip := 0
			c.Seq()(func(value T) bool {
				if skip > 0 {
					skip--
					return true
				}
				// 首个元素到达后才预分配。数量提示只控制容量，不限制实际窗口数。
				if window == nil && preallocations > 0 {
					window = make([]T, 0, size)
					preallocations--
				}
				window = append(window, value)
				if len(window) < size {
					return true
				}

				current := window
				if step < size {
					// 下游可以修改当前窗口，因此必须在 yield 前复制重叠部分。
					window = make([]T, size-step, size)
					copy(window, current[step:])
				} else {
					window = nil
					skip = step - size
				}
				return yield(current)
			})
		},
	}
}
