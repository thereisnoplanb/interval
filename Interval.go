package interval

type Interval[T any] interface {
	// Returns true if the given value is contained in this interval; false otherwise.
	//
	// # Parameters
	//
	//	value T
	//
	// The value to check for containment in this interval.
	//
	// # Returns
	//
	//	contained bool
	//
	// True if the given value is contained in this interval; false otherwise.
	Contains(value T) bool
	// Returns true if this interval is equal to another interval; false otherwise.
	//
	// # Parameters
	//
	//	other Interval[T]
	//
	// The other interval to compare for equality with this interval.
	//
	// # Returns
	//
	//	equal bool
	//
	// True if this interval is equal to the other interval; false otherwise.
	Equal(other Interval[T]) bool
	// Returns true if this interval overlaps with another interval; false otherwise.
	//
	// # Parameters
	//
	//	other Interval[T]
	//
	// The other interval to check for overlap with this interval.
	//
	// # Returns
	//
	//	overlaps bool
	//
	// True if this interval overlaps with the other interval; false otherwise.
	Overlaps(other Interval[T]) bool
	// Returns the intersection of this interval with another interval.
	//
	// result = this ∩ other
	//
	// # Parameters
	//
	//	other Interval[T]
	//
	// The other interval to intersect with this interval.
	//
	// # Returns
	//
	//	intersection Interval[T]
	//
	// The intersection of this interval with the other interval.
	// If the intervals do not overlap, the intersection is an empty interval.
	Intersect(other Interval[T]) Interval[T]
	// Returns the union of this interval with another interval.
	//
	// result = this ∪ other
	//
	// # Parameters
	//
	//	other Interval[T]
	//
	// The other interval to union with this interval.
	//
	// # Returns
	//
	//	union []Interval[T]
	//
	// The union of the two intervals. If the intervals overlap, the union is a single interval that covers all values in both intervals.
	// If the intervals do not overlap, the union is a slice containing both intervals.
	Union(other Interval[T]) []Interval[T]
	// Returns the difference between this interval and another interval.
	//
	// result = this ∖ other
	//
	// # Parameters
	//
	//	other Interval[T]
	//
	// The other interval to subtract from this interval.
	//
	// # Returns
	//
	//	result []Interval[T]
	//
	// The difference between this interval and the other interval.
	Subtract(other Interval[T]) []Interval[T]
	// Returns the result of merging this interval with another interval,
	// and a boolean indicating if the merge was successful.
	//
	// # Parameters
	//
	//	other Interval[T]
	//
	// The other interval to merge with this interval.
	//
	// # Returns
	//
	//	merged Interval[T]
	//	success bool
	//
	// The merged interval and a boolean indicating if the merge was successful (i.e., if the intervals overlap).
	Merge(other Interval[T]) (Interval[T], bool)
	// Returns the complement of this interval, which is the set of all values that are not in this interval.
	//
	// result = thisᶜ
	//
	// # Returns
	//
	//	complement []Interval[T]
	//
	// The complement of this interval, which may be empty, a single interval, or two intervals depending on the values of the endpoints.
	Complement() []Interval[T]
	// Returns a string representation of this interval.
	//
	// # Returns
	//
	//	text string
	//
	// A string representation of this interval.
	String() string
	// Returns the left endpoint of this interval, or nil if the interval is unbounded on the left.
	//
	// # Returns
	//
	//	from *endpoint[T]
	//
	// The left endpoint of this interval, or nil if the interval is unbounded on the left.
	From() *endpoint[T]
	// Returns the right endpoint of this interval, or nil if the interval is unbounded on the right.
	//
	// # Returns
	//
	//	to *endpoint[T]
	//
	// The right endpoint of this interval, or nil if the interval is unbounded on the right.
	To() *endpoint[T]
	// Returns true if this interval is not empty, and false otherwise.
	//
	// # Returns
	//
	//	notEmpty bool
	//
	// True if this interval is not empty; false otherwise.
	IsNotEmpty() bool
}
