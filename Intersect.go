package interval

// Computes the intersection of this interval with another interval.
//
// result = this ∩ other
//
// # Parameters
//
//	other Interval[T]
//
// The other interval to intersect with.
//
// # Returns
//
//	interval Interval[T]
//
// The intersection of the two intervals. If the intervals do not overlap, returns an empty interval.
func (this intervalOrdered[T]) Intersect(other Interval[T]) Interval[T] {
	if this.isNotEmpty && other.IsNotEmpty() {
		from := maxEndpoint(this.from, other.From(), leftEndpoint)
		to := minEndpoint(this.to, other.To(), rightEndpoint)
		if from == nil || to == nil || from.value < to.value || (from.value == to.value && !from.isOpen && !to.isOpen) {
			return intervalOrdered[T]{
				from:       from,
				to:         to,
				isNotEmpty: true,
			}
		}
	}
	return Empty[T]()
}

// Computes the intersection of this interval with another interval.
//
// result = this ∩ other
//
// # Parameters
//
//	other Interval[T]
//
// The other interval to intersect with.
//
// # Returns
//
//	interval Interval[T]
//
// The intersection of the two intervals. If the intervals do not overlap, returns an empty interval.
func (this intervalComparable[T]) Intersect(other Interval[T]) Interval[T] {
	if this.isNotEmpty && other.IsNotEmpty() {
		from := maxEndpointComparable(this.from, other.From(), leftEndpoint)
		to := minEndpointComparable(this.to, other.To(), rightEndpoint)
		if from == nil || to == nil || from.value.Compare(to.value) < 0 || (from.value.Compare(to.value) == 0 && !from.isOpen && !to.isOpen) {
			return intervalComparable[T]{
				from:       from,
				to:         to,
				isNotEmpty: true,
			}
		}
	}
	return EmptyComparable[T]()
}
