package interval

// Checks if the interval contains the given value.
//
// # Parameters
//
//	value T
//
// The value to check for containment.
//
// # Returns
//
//	contains bool
//
// Returns true if the interval contains the value, false otherwise.
func (this intervalOrdered[T]) Contains(value T) bool {
	return this.isNotEmpty &&
		(this.from == nil || (value > this.from.value || (value == this.from.value && !this.from.isOpen))) &&
		(this.to == nil || (value < this.to.value || (value == this.to.value && !this.to.isOpen)))
}

// Checks if the interval contains the given value.
//
// # Parameters
//
//	value T
//
// The value to check for containment.
//
// # Returns
//
//	contains bool
//
// Returns true if the interval contains the value, false otherwise.
func (this intervalComparable[T]) Contains(value T) bool {
	return this.isNotEmpty &&
		(this.from == nil || (value.Compare(this.from.value) > 0 || (value.Compare(this.from.value) == 0 && !this.from.isOpen))) &&
		(this.to == nil || (value.Compare(this.to.value) < 0 || (value.Compare(this.to.value) == 0 && !this.to.isOpen)))
}
