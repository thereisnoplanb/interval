package interval

// Checks if this interval is equal to another interval.
//
// # Parameters
//
//	other Interval[T]
//
// The other interval to compare with.
//
// # Returns
//
//	equal bool
//
// Returns true if the intervals are equal, false otherwise.
// Two intervals are considered equal if they are both empty,
// or if they have the same endpoints and the same openness/closedness of those endpoints.
func (this intervalOrdered[T]) Equal(other Interval[T]) bool {
	interval, ok := other.(intervalOrdered[T])
	if !ok {
		return false
	}
	return (!this.isNotEmpty && !interval.isNotEmpty) ||
		(this.isNotEmpty != interval.isNotEmpty) ||
		((this.from == nil && interval.from == nil) || (this.from != nil && interval.from != nil && this.from.value == interval.from.value && this.from.isOpen == interval.from.isOpen)) &&
			((this.to == nil && interval.to == nil) || (this.to != nil && interval.to != nil && this.to.value == interval.to.value && this.to.isOpen == interval.to.isOpen))
}

// Checks if this interval is equal to another interval.
//
// # Parameters
//
//	other Interval[T]
//
// The other interval to compare with.
//
// # Returns
//
//	equal bool
//
// Returns true if the intervals are equal, false otherwise.
// Two intervals are considered equal if they are both empty,
// or if they have the same endpoints and the same openness/closedness of those endpoints.
func (this intervalComparable[T]) Equal(other Interval[T]) bool {
	interval, ok := other.(intervalComparable[T])
	if !ok {
		return false
	}
	return (!this.isNotEmpty && !interval.isNotEmpty) ||
		(this.isNotEmpty != interval.isNotEmpty) ||
		((this.from == nil && interval.from == nil) || (this.from != nil && interval.from != nil && this.from.value.Compare(interval.from.value) == 0 && this.from.isOpen == interval.from.isOpen)) &&
			((this.to == nil && interval.to == nil) || (this.to != nil && interval.to != nil && this.to.value.Compare(interval.to.value) == 0 && this.to.isOpen == interval.to.isOpen))
}
