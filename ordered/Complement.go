package interval

// Returns the complement of this interval, which is the set of all values that are not in this interval.
// The complement of an interval can be empty, a single interval, or two intervals depending on the values of the endpoints.
// For example, the complement of the interval (a, b) is the union of the intervals (-∞, a] and [b, ∞).
//
// result = thisᶜ
//
// # Returns
//
//	complement []Interval[T]
//
// The complement of this interval, which may be empty, a single interval, or two intervals depending on the values of the endpoints.
func (this Interval[T]) Complement() []Interval[T] {
	if !this.isNotEmpty {
		return []Interval[T]{
			Interval[T]{
				from:       nil,
				to:         nil,
				isNotEmpty: true,
			},
		}
	}
	if this.from == nil && this.to == nil {
		return []Interval[T]{
			Interval[T]{
				from:       nil,
				to:         nil,
				isNotEmpty: false,
			},
		}
	}
	if this.from == nil {
		return []Interval[T]{
			Interval[T]{
				from: &endpoint[T]{
					value:  this.to.value,
					isOpen: !this.to.isOpen,
				},
				to:         nil,
				isNotEmpty: true,
			},
		}
	}
	if this.to == nil {
		return []Interval[T]{
			Interval[T]{
				from: nil,
				to: &endpoint[T]{
					value:  this.from.value,
					isOpen: !this.from.isOpen,
				},
				isNotEmpty: true,
			},
		}
	}
	return []Interval[T]{
		Interval[T]{
			from: nil,
			to: &endpoint[T]{
				value:  this.from.value,
				isOpen: !this.from.isOpen,
			},
			isNotEmpty: true,
		},
		Interval[T]{
			from: &endpoint[T]{
				value:  this.to.value,
				isOpen: !this.to.isOpen,
			},
			to:         nil,
			isNotEmpty: true,
		},
	}
}
