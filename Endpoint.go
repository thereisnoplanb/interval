package interval

type endpoint[T any] struct {
	value  T
	isOpen bool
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
