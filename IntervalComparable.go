package interval

type comparable[T any] interface {
	Compare(other T) int
}

// intervalComparable represents an interval of values of type T, where T is an ordered type.
type intervalComparable[T comparable[T]] struct {
	from       *endpoint[T]
	to         *endpoint[T]
	isNotEmpty bool
}

func (this intervalComparable[T]) From() *endpoint[T] {
	return this.from
}

func (this intervalComparable[T]) To() *endpoint[T] {
	return this.to
}

func (this intervalComparable[T]) IsNotEmpty() bool {
	return this.isNotEmpty
}

func maxEndpointComparable[T comparable[T]](first, second *endpoint[T], side endpointSide) *endpoint[T] {
	return selectEndpoint(first, second, side, true, func(first, second T) bool { return first.Compare(second) < 0 }, func(first, second T) bool { return first.Compare(second) == 0 })
}

func minEndpointComparable[T comparable[T]](first, second *endpoint[T], side endpointSide) *endpoint[T] {
	return selectEndpoint(first, second, side, false, func(first, second T) bool { return first.Compare(second) < 0 }, func(first, second T) bool { return first.Compare(second) == 0 })
}
