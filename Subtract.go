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
func (this intervalOrdered[T]) Subtract(other Interval[T]) []Interval[T] {
	if !this.Overlaps(other) {
		return []Interval[T]{this}
	}
	var result []Interval[T]
	if this.From() != nil && (other.From() == nil || this.From().value < other.From().value || (this.From().value == other.From().value && !this.From().isOpen && other.From().isOpen)) {
		result = append(result, intervalOrdered[T]{
			from:       this.From(),
			to:         other.From(),
			isNotEmpty: true,
		})
	}
	if this.To() != nil && (other.To() == nil || this.To().value > other.To().value || (this.To().value == other.To().value && !this.To().isOpen && other.To().isOpen)) {
		result = append(result, intervalOrdered[T]{
			from:       other.To(),
			to:         this.To(),
			isNotEmpty: true,
		})
	}
	return result
}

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
func (this intervalComparable[T]) Subtract(other Interval[T]) []Interval[T] {
	if !this.Overlaps(other) {
		return []Interval[T]{this}
	}
	var result []Interval[T]
	if this.From() != nil && (other.From() == nil || this.From().value.Compare(other.From().value) < 0 || (this.From().value.Compare(other.From().value) == 0 && !this.From().isOpen && other.From().isOpen)) {
		result = append(result, intervalComparable[T]{
			from:       this.From(),
			to:         other.From(),
			isNotEmpty: true,
		})
	}
	if this.To() != nil && (other.To() == nil || this.To().value.Compare(other.To().value) > 0 || (this.To().value.Compare(other.To().value) == 0 && !this.To().isOpen && other.To().isOpen)) {
		result = append(result, intervalComparable[T]{
			from:       other.To(),
			to:         this.To(),
			isNotEmpty: true,
		})
	}
	return result
}
