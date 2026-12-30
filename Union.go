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
func (this intervalOrdered[T]) Union(other Interval[T]) []Interval[T] {
	if !this.isNotEmpty && !other.IsNotEmpty() {
		return []Interval[T]{
			Empty[T](),
		}
	}
	if this.Overlaps(other) {
		return []Interval[T]{
			intervalOrdered[T]{
				from:       minEndpoint(this.from, other.From(), leftEndpoint),
				to:         maxEndpoint(this.to, other.To(), rightEndpoint),
				isNotEmpty: true,
			},
		}
	}
	return []Interval[T]{this, other}
}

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
func (this intervalComparable[T]) Union(other Interval[T]) []Interval[T] {
	if !this.isNotEmpty && !other.IsNotEmpty() {
		return []Interval[T]{
			EmptyComparable[T](),
		}
	}
	if this.Overlaps(other) {
		return []Interval[T]{
			intervalComparable[T]{
				from:       minEndpointComparable(this.from, other.From(), leftEndpoint),
				to:         maxEndpointComparable(this.to, other.To(), rightEndpoint),
				isNotEmpty: true,
			},
		}
	}
	return []Interval[T]{this, other}
}
