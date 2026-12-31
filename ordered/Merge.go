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
func (this Interval[T]) Merge(other Interval[T]) (Interval[T], bool) {
	if this.Overlaps(other) {
		return Interval[T]{
			from:       minEndpoint(this.from, other.from, leftEndpoint),
			to:         maxEndpoint(this.to, other.to, rightEndpoint),
			isNotEmpty: true,
		}, true
	}
	return Empty[T](), false
}
