package interval

// Returns the merged interval of this interval and another interval if they overlap, along with a boolean indicating whether the merge was successful (i.e., whether the intervals overlap).
// If the intervals do not overlap, returns an empty interval and false.
//
// # Parameters
//
//	other Interval[T]
//
// The other interval to merge with.
//
// # Returns
//
//	merged Interval[T]
//	success bool
//
// The merged interval and a boolean indicating whether the merge was successful.
func (this intervalOrdered[T]) Merge(other Interval[T]) (Interval[T], bool) {
	if this.Overlaps(other) {
		return intervalOrdered[T]{
			from:       minEndpoint(this.from, other.From(), leftEndpoint),
			to:         maxEndpoint(this.to, other.To(), rightEndpoint),
			isNotEmpty: true,
		}, true
	}
	return Empty[T](), false
}

// Returns the merged interval of this interval and another interval if they overlap, along with a boolean indicating whether the merge was successful (i.e., whether the intervals overlap).
// If the intervals do not overlap, returns an empty interval and false.
//
// # Parameters
//
//	other Interval[T]
//
// The other interval to merge with.
//
// # Returns
//
//	merged Interval[T]
//	success bool
//
// The merged interval and a boolean indicating whether the merge was successful.
func (this intervalComparable[T]) Merge(other Interval[T]) (Interval[T], bool) {
	if this.Overlaps(other) {
		return intervalComparable[T]{
			from:       minEndpointComparable(this.from, other.From(), leftEndpoint),
			to:         maxEndpointComparable(this.to, other.To(), rightEndpoint),
			isNotEmpty: true,
		}, true
	}
	return EmptyComparable[T](), false
}
