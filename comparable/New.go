package interval

import "errors"

// Creates a new interval with the given endpoints.
//
// # Parameters
//
//	from endpoint.Endpoint[T]
//
// The lower endpoint of the interval.
//
//	to endpoint.Endpoint[T]
//
// The upper endpoint of the interval.
//
// # Returns
//
//	interval Interval[T]
//
// The created interval.
//
//	err error
//
// Returns an error if the endpoints are invalid (from is greater than to, or from and to are equal but at least one of them is excluded).
func New[T comparable[T]](from, to endpoint[T]) (interval Interval[T], err error) {
	if from.value.Compare(to.value) > 0 {
		return Empty[T](), errors.New("from is greater than to")
	} else if from.value.Compare(to.value) == 0 && (from.isOpen || to.isOpen) {
		return Empty[T](), errors.New("improper interval type for equal endpoints")
	}

	return Interval[T]{
		from:       &from,
		to:         &to,
		isNotEmpty: true,
	}, nil
}

// Creates a new interval that includes all values less than or equal to the given endpoint.
//
// # Parameters
//
//	to endpoint.Endpoint[T]
//
// The upper endpoint of the interval.
//
// # Returns
//
//	interval Interval[T]
//
// The created interval.
func LeftUnbounded[T comparable[T]](to endpoint[T]) Interval[T] {
	return Interval[T]{
		from:       nil,
		to:         &to,
		isNotEmpty: true,
	}
}

// Creates a new interval that includes all values greater than or equal to the given endpoint.
//
// # Parameters
//
//	from endpoint.Endpoint[T]
//
// The lower endpoint of the interval.
//
// # Returns
//
//	interval Interval[T]
//
// The created interval.
func RightUnbounded[T comparable[T]](from endpoint[T]) Interval[T] {
	return Interval[T]{
		from:       &from,
		to:         nil,
		isNotEmpty: true,
	}
}

// Creates a new interval that includes all values.
//
// # Returns
//
//	interval Interval[T]
//
// The created interval.
func Unbounded[T comparable[T]]() Interval[T] {
	return Interval[T]{
		from:       nil,
		to:         nil,
		isNotEmpty: true,
	}
}

// Creates a new interval that includes only the given value.
//
// # Parameters
//
//	value T
//
// The value to include in the interval.
//
// # Returns
//
//	interval Interval[T]
//
// The created interval.
func Singleton[T comparable[T]](value T) Interval[T] {
	return Interval[T]{
		from: &endpoint[T]{
			value:  value,
			isOpen: false,
		},
		to: &endpoint[T]{
			value:  value,
			isOpen: false,
		},
		isNotEmpty: true,
	}
}

// Creates a new empty interval.
//
// # Returns
//
//	interval Interval[T]
//
// The created interval.
func Empty[T comparable[T]]() Interval[T] {
	return Interval[T]{
		from:       nil,
		to:         nil,
		isNotEmpty: false,
	}
}
