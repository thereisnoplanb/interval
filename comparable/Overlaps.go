package interval

// Checks if the interval overlaps with another interval.
//
// # Parameters
//
//	other Interval[T]
//
// The other interval to check for overlap.
//
// # Returns
//
//	overlaps bool
//
// Returns true if the intervals overlap, false otherwise.
func (this Interval[T]) Overlaps(other Interval[T]) bool {
	return this.isNotEmpty && other.isNotEmpty &&
		(this.from == nil || other.to == nil ||
			(this.from.value.Compare(other.to.value) < 0 ||
				(this.from.value.Compare(other.to.value) == 0 && !(this.from.isOpen || other.to.isOpen)))) &&
		(this.to == nil || other.from == nil ||
			(this.to.value.Compare(other.from.value) > 0 ||
				(this.to.value.Compare(other.from.value) == 0 && !(this.to.isOpen || other.from.isOpen))))
}
