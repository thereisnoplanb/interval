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
func (this intervalOrdered[T]) Complement() []Interval[T] {
	if !this.isNotEmpty {
		return []Interval[T]{
			intervalOrdered[T]{
				from:       nil,
				to:         nil,
				isNotEmpty: true,
			},
		}
	}
	if this.From() == nil && this.To() == nil {
		return []Interval[T]{
			intervalOrdered[T]{
				from:       nil,
				to:         nil,
				isNotEmpty: false,
			},
		}
	}
	if this.From() == nil {
		return []Interval[T]{
			intervalOrdered[T]{
				from: &endpoint[T]{
					value:  this.to.value,
					isOpen: !this.to.isOpen,
				},
				to:         nil,
				isNotEmpty: true,
			},
		}
	}
	if this.To() == nil {
		return []Interval[T]{
			intervalOrdered[T]{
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
		intervalOrdered[T]{
			from: nil,
			to: &endpoint[T]{
				value:  this.from.value,
				isOpen: !this.from.isOpen,
			},
			isNotEmpty: true,
		},
		intervalOrdered[T]{
			from: &endpoint[T]{
				value:  this.to.value,
				isOpen: !this.to.isOpen,
			},
			to:         nil,
			isNotEmpty: true,
		},
	}
}

// Returns the complement of this interval, which is the set of all values that are not in this interval.
// The complement of an interval can be empty, a single interval, or two intervals, depending on the values of the endpoints.
// For example, the complement of the interval (a, b) is the union of the intervals (-∞, a] and [b, ∞).
//
// result = thisᶜ
//
// # Returns
//
//	complement []Interval[T]
//
// The complement of this interval, which may be empty, a single interval, or two intervals depending on the values of the endpoints.
func (this intervalComparable[T]) Complement() []Interval[T] {
	if !this.isNotEmpty {
		return []Interval[T]{
			intervalComparable[T]{
				from:       nil,
				to:         nil,
				isNotEmpty: true,
			},
		}
	}
	if this.From() == nil && this.To() == nil {
		return []Interval[T]{
			intervalComparable[T]{
				from:       nil,
				to:         nil,
				isNotEmpty: false,
			},
		}
	}
	if this.From() == nil {
		return []Interval[T]{
			intervalComparable[T]{
				from: &endpoint[T]{
					value:  this.to.value,
					isOpen: !this.to.isOpen,
				},
				to:         nil,
				isNotEmpty: true,
			},
		}
	}
	if this.To() == nil {
		return []Interval[T]{
			intervalComparable[T]{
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
		intervalComparable[T]{
			from: nil,
			to: &endpoint[T]{
				value:  this.from.value,
				isOpen: !this.from.isOpen,
			},
			isNotEmpty: true,
		},
		intervalComparable[T]{
			from: &endpoint[T]{
				value:  this.to.value,
				isOpen: !this.to.isOpen,
			},
			to:         nil,
			isNotEmpty: true,
		},
	}
}
