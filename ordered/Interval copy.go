package interval

import "cmp"

// Interval represents an interval of values of type T, where T is an ordered type.
type Interval[T cmp.Ordered] struct {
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

func maxEndpoint[T cmp.Ordered](first, second *endpoint[T], side endpointSide) *endpoint[T] {
	return selectEndpoint(first, second, side, true, func(first, second T) bool { return first < second }, func(first, second T) bool { return first == second })
}

func minEndpoint[T cmp.Ordered](first, second *endpoint[T], side endpointSide) *endpoint[T] {
	return selectEndpoint(first, second, side, false, func(first, second T) bool { return first < second }, func(first, second T) bool { return first == second })
}
