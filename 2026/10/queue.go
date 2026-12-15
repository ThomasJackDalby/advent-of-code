package main

type Queue[T any] struct {
	buf   []T
	head  int
	tail  int
	count int
}

func NewQueue[T any](initialCapacity ...int) *Queue[T] {
	capHint := 8
	if len(initialCapacity) > 0 && initialCapacity[0] > 0 {
		capHint = initialCapacity[0]
	}
	return &Queue[T]{
		buf: make([]T, capHint),
	}
}

func (q *Queue[T]) Len() int {
	return q.count
}

func (q *Queue[T]) Enqueue(v T) {
	if q.count == len(q.buf) {
		q.grow()
	}
	q.buf[q.tail] = v
	q.tail = (q.tail + 1) % len(q.buf)
	q.count++
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if q.count == 0 {
		return zero, false
	}
	val := q.buf[q.head]
	q.buf[q.head] = zero // Release pointer references for GC
	q.head = (q.head + 1) % len(q.buf)
	q.count--
	return val, true
}

func (q *Queue[T]) Peek() (T, bool) {
	var zero T
	if q.count == 0 {
		return zero, false
	}
	return q.buf[q.head], true
}

func (q *Queue[T]) grow() {
	oldCap := len(q.buf)
	newCap := oldCap * 2
	if newCap == 0 {
		newCap = 8
	}

	next := make([]T, newCap)
	if q.head < q.tail {
		copy(next, q.buf[q.head:q.tail])
	} else {
		n := copy(next, q.buf[q.head:])
		copy(next[n:], q.buf[:q.tail])
	}

	q.buf = next
	q.head = 0
	q.tail = q.count
}
