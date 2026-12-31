package interval

type endpoint[T any] struct {
	value  T
	isOpen bool
}

type endpointSide uint8

const (
	leftEndpoint endpointSide = iota
	rightEndpoint
)

func selectEndpoint[T any](first, second *endpoint[T], side endpointSide, maximum bool, less, equal func(T, T) bool) *endpoint[T] {
	if first == nil || second == nil {
		if (side == leftEndpoint) != maximum {
			return nil
		}
		if first == nil {
			return second
		}
		return first
	}

	if equal(first.value, second.value) {
		preferOpen := (side == leftEndpoint) == maximum
		if second.isOpen == preferOpen {
			return second
		}
		return first
	}
	if (maximum && less(first.value, second.value)) || (!maximum && less(second.value, first.value)) {
		return second
	}
	return first
}

func (this *endpoint[T]) Value() *T {
	if this != nil {
		value := this.value
		return &value
	}
	return nil
}

func (this *endpoint[T]) IsOpen() bool {
	return this == nil || this.isOpen
}

func Open[T any](value T) endpoint[T] {
	return endpoint[T]{
		value:  value,
		isOpen: true,
	}
}

func Closed[T any](value T) endpoint[T] {
	return endpoint[T]{
		value:  value,
		isOpen: false,
	}
}
