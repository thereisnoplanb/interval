package interval

// Returns the union of this interval with another interval.
// If the intervals overlap, the union is a single interval that covers all values in both intervals.
// If the intervals do not overlap, the union is a slice containing both intervals.
//
// result = this ∪ other
//
// # Parameters
//
//	other Interval[T]
//
// The other interval to union with.
//
// # Returns
//
//	union []Interval[T]
//
// The union of the two intervals.
func (this Interval[T]) Union(other Interval[T]) []Interval[T] {
	if !this.isNotEmpty && !other.isNotEmpty {
		return []Interval[T]{
			Empty[T](),
		}
	}
	if this.Overlaps(other) {
		return []Interval[T]{
			Interval[T]{
				from:       minEndpoint(this.from, other.from, leftEndpoint),
				to:         maxEndpoint(this.to, other.to, rightEndpoint),
				isNotEmpty: true,
			},
		}
	}
	return []Interval[T]{this, other}
}
