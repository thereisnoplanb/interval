package interval

import "cmp"

// intervalOrdered represents an interval of values of type T, where T is an ordered type.
type intervalOrdered[T cmp.Ordered] struct {
	from       *endpoint[T]
	to         *endpoint[T]
	isNotEmpty bool
}

func (this intervalOrdered[T]) From() *endpoint[T] {
	return this.from
}

func (this intervalOrdered[T]) To() *endpoint[T] {
	return this.to
}

func (this intervalOrdered[T]) IsNotEmpty() bool {
	return this.isNotEmpty
}

func maxEndpoint[T cmp.Ordered](endpoint *endpoint[T], endpoints ...*endpoint[T]) *endpoint[T] {
	for _, e := range endpoints {
		if e != nil && (e.value > endpoint.value || (e.value == endpoint.value && !e.isOpen && endpoint.isOpen)) {
			endpoint = e
		}
	}
	return endpoint
}

func minEndpoint[T cmp.Ordered](endpoint *endpoint[T], endpoints ...*endpoint[T]) *endpoint[T] {
	for _, e := range endpoints {
		if e != nil && (e.value < endpoint.value || (e.value == endpoint.value && !e.isOpen && endpoint.isOpen)) {
			endpoint = e
		}
	}
	return endpoint
}
