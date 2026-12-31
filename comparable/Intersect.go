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
func (this Interval[T]) Intersect(other Interval[T]) Interval[T] {
	if this.isNotEmpty && other.isNotEmpty {
		from := maxEndpoint(this.from, other.from, leftEndpoint)
		to := minEndpoint(this.to, other.to, rightEndpoint)
		if from == nil || to == nil ||
			from.value.Compare(to.value) < 0 ||
			(from.value.Compare(to.value) == 0 && !from.isOpen && !to.isOpen) {
			return Interval[T]{
				from:       from,
				to:         to,
				isNotEmpty: true,
			}
		}
	}
	return Empty[T]()
}
