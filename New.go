package interval

import (
	"cmp"
	"errors"
)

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
func New[T cmp.Ordered](from, to endpoint[T]) (interval Interval[T], err error) {
	if from.value > to.value {
		return Empty[T](), errors.New("from is greater than to")
	} else if from.value == to.value && (from.isOpen || to.isOpen) {
		return Empty[T](), errors.New("improper interval type for equal endpoints")
	}

	return intervalOrdered[T]{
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
func LeftUnbounded[T cmp.Ordered](to endpoint[T]) Interval[T] {
	return intervalOrdered[T]{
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
func RightUnbounded[T cmp.Ordered](from endpoint[T]) Interval[T] {
	return intervalOrdered[T]{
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
func Unbounded[T cmp.Ordered]() intervalOrdered[T] {
	return intervalOrdered[T]{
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
func Singleton[T cmp.Ordered](value T) Interval[T] {
	return intervalOrdered[T]{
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
func Empty[T cmp.Ordered]() Interval[T] {
	return intervalOrdered[T]{
		from:       nil,
		to:         nil,
		isNotEmpty: false,
	}
}

// import (
// 	"cmp"
// 	"errors"

// 	"github.com/thereisnoplanb/interval/enums/IntervalType"
// )

// func new[T cmp.Ordered](from, to T, intervalType IntervalType.Enum) (IInterval[T], error) {
// 	if from > to {
// 		return Interval[T]{}, errors.New("from is greater than to")
// 	} else if !intervalType.IsDefined() {
// 		return Interval[T]{}, errors.New("invalid interval type")
// 	} else if from == to && intervalType != IntervalType.Closed {
// 		return Interval[T]{}, errors.New("improper interval type for equal bounds")
// 	}
// 	return Interval[T]{
// 		from:         from,
// 		to:           to,
// 		intervalType: intervalType & IntervalType.Closed,
// 	}, nil
// }

// func Open[T cmp.Ordered](from, to T) (IInterval[T], error) {
// 	return new(from, to, IntervalType.Open)
// }

// func Closed[T cmp.Ordered](from, to T) (IInterval[T], error) {
// 	return new(from, to, IntervalType.Closed)
// }

// func LeftClosed[T cmp.Ordered](from, to T) (IInterval[T], error) {
// 	return new(from, to, IntervalType.LeftClosed)
// }

// func RightClosed[T cmp.Ordered](from, to T) (IInterval[T], error) {
// 	return new(from, to, IntervalType.RightClosed)
// }
