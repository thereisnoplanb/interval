package interval

type comparable[T any] interface {
	Compare(other T) int
}

// Interval represents an interval of values of type T, where T is an ordered type.
type Interval[T comparable[T]] struct {
	from       *endpoint[T]
	to         *endpoint[T]
	isNotEmpty bool
}

func (this Interval[T]) From() *endpoint[T] {
	return this.from
}

func (this Interval[T]) To() *endpoint[T] {
	return this.to
}

func (this Interval[T]) IsEmpty() bool {
	return !this.isNotEmpty
}

func maxEndpoint[T comparable[T]](first, second *endpoint[T], side endpointSide) *endpoint[T] {
	return selectEndpoint(first, second, side, true, func(first, second T) bool { return first.Compare(second) < 0 }, func(first, second T) bool { return first.Compare(second) == 0 })
}

func minEndpoint[T comparable[T]](first, second *endpoint[T], side endpointSide) *endpoint[T] {
	return selectEndpoint(first, second, side, false, func(first, second T) bool { return first.Compare(second) < 0 }, func(first, second T) bool { return first.Compare(second) == 0 })
}
