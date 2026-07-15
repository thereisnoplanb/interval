package interval

// Creates a new interval with the given endpoints.
// Panics if the endpoints are invalid (from is greater than to, or from and to are equal but at least one of them is excluded).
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
func MustComparable[T comparable[T]](from, to endpoint[T]) Interval[T] {
	interval, err := NewComparable(from, to)
	if err != nil {
		panic(err)
	}
	return interval
}
