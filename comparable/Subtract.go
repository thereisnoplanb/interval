package interval

// Returns the difference between this interval and another interval, which may be empty, a single interval, or two intervals.
//
// result = this \ other
//
// # Parameters
//
//	other Interval[T]
//
// The other interval to subtract from this interval.
//
// # Returns
//
//	difference []Interval[T]
//
// The difference between this interval and the other interval. The result may be empty, a single interval, or two intervals
// depending on the relationship between the two intervals.
func (this Interval[T]) Subtract(other Interval[T]) []Interval[T] {
	if !this.Overlaps(other) {
		return []Interval[T]{this}
	}
	var result []Interval[T]
	if this.from != nil &&
		(other.from == nil ||
			this.from.value.Compare(other.from.value) < 0 ||
			(this.from.value.Compare(other.from.value) == 0 && !this.from.isOpen && other.from.isOpen)) {
		result = append(result, Interval[T]{
			from:       this.from,
			to:         other.from,
			isNotEmpty: true,
		})
	}
	if this.to != nil &&
		(other.to == nil ||
			this.to.value.Compare(other.to.value) > 0 ||
			(this.to.value.Compare(other.to.value) == 0 && !this.to.isOpen && other.to.isOpen)) {
		result = append(result, Interval[T]{
			from:       other.to,
			to:         this.to,
			isNotEmpty: true,
		})
	}
	return result
}
