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
func (this Interval[T]) Equal(other Interval[T]) bool {
	return (!this.isNotEmpty && !other.isNotEmpty) ||
		(this.isNotEmpty && other.isNotEmpty &&
			((this.from == nil && other.from == nil) ||
				(this.from != nil && other.from != nil &&
					this.from.value.Compare(other.from.value) == 0 && this.from.isOpen == other.from.isOpen)) &&
			((this.to == nil && other.to == nil) ||
				(this.to != nil && other.to != nil &&
					this.to.value.Compare(other.to.value) == 0 && this.to.isOpen == other.to.isOpen)))
}
