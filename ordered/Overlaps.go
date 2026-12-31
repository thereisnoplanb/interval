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
		(this.from == nil || other.to == nil || (this.from.value < other.to.value || (this.from.value == other.to.value && !(this.from.isOpen || other.to.isOpen)))) &&
		(this.to == nil || other.from == nil || (this.to.value > other.from.value || (this.to.value == other.from.value && !(this.to.isOpen || other.from.isOpen))))
}
