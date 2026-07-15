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
func (this intervalOrdered[T]) Overlaps(other Interval[T]) bool {
	return this.isNotEmpty && other.IsNotEmpty() &&
		(this.from == nil || other.To() == nil || (this.from.value < other.To().value || (this.from.value == other.To().value && !(this.from.isOpen || other.To().isOpen)))) &&
		(this.to == nil || other.From() == nil || (this.to.value > other.From().value || (this.to.value == other.From().value && !(this.to.isOpen || other.From().isOpen))))
}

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
func (this intervalComparable[T]) Overlaps(other Interval[T]) bool {
	return this.isNotEmpty && other.IsNotEmpty() &&
		(this.from == nil || other.To() == nil || (this.from.value.Compare(other.To().value) < 0 || (this.from.value.Compare(other.To().value) == 0 && !(this.from.isOpen || other.To().isOpen)))) &&
		(this.to == nil || other.From() == nil || (this.to.value.Compare(other.From().value) > 0 || (this.to.value.Compare(other.From().value) == 0 && !(this.to.isOpen || other.From().isOpen))))
}
