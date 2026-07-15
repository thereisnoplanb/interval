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

func maxEndpointComparable[T comparable[T]](endpoint *endpoint[T], endpoints ...*endpoint[T]) *endpoint[T] {
	for _, e := range endpoints {
		if e != nil && (e.value.Compare(endpoint.value) > 0 || (e.value.Compare(endpoint.value) == 0 && !e.isOpen && endpoint.isOpen)) {
			endpoint = e
		}
	}
	return endpoint
}

func minEndpointComparable[T comparable[T]](endpoint *endpoint[T], endpoints ...*endpoint[T]) *endpoint[T] {
	for _, e := range endpoints {
		if e != nil && (e.value.Compare(endpoint.value) < 0 || (e.value.Compare(endpoint.value) == 0 && !e.isOpen && endpoint.isOpen)) {
			endpoint = e
		}
	}
	return endpoint
}
