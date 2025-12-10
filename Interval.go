package interval

import (
	"cmp"
	"fmt"

	"github.com/thereisnoplanb/interval/internal/bound"
	"github.com/thereisnoplanb/utilities"
)

type Interval[T cmp.Ordered] struct {
	from bound.Bound[T]
	to   bound.Bound[T]
}

func (interval Interval[T]) From() T {
	return interval.from.Value
}

func (interval Interval[T]) To() T {
	return interval.to.Value
}

func (interval Interval[T]) IsEmpty() bool {
	return interval.from.Value == interval.to.Value && interval.from.Type == bound.Open && interval.to.Type == bound.Open
}

func (interval Interval[T]) String() string {
	return fmt.Sprintf("%c%v, %v%c", utilities.Ternary(interval.from.Type == bound.Open, '(', '['), interval.from.Value, interval.to.Value, utilities.Ternary(interval.to.Type == bound.Open, ')', ']'))
}

func (interval Interval[T]) Contains(value T) bool {
	return ((interval.from.Type == bound.Closed && interval.from.Value == value) || interval.from.Value < value) &&
		((interval.to.Type == bound.Closed && interval.to.Value == value) || value < interval.to.Value)
}

func (interval Interval[T]) Overlaps(other Interval[T]) bool {
	return ((interval.from.Value == other.to.Value && interval.from.Type == bound.Closed && other.to.Type == bound.Closed) || interval.from.Value < other.to.Value) &&
		((interval.to.Value == other.from.Value && interval.from.Type == bound.Closed && other.to.Type == bound.Closed) || interval.to.Value > other.from.Value)
}

func (interval Interval[T]) Intersect(other Interval[T]) *Interval[T] {
	if !interval.Overlaps(other) {
		return nil
	}
	return &Interval[T]{
		from: bound.Bound[T]{
			Value: max(interval.from.Value, other.from.Value),
			Type:  utilities.Ternary(interval.from.Value < other.from.Value, other.from.Type, interval.from.Type),
		},
		to: bound.Bound[T]{
			Value: min(interval.to.Value, other.to.Value),
			Type:  utilities.Ternary(interval.to.Value < other.to.Value, interval.to.Type, other.to.Type),
		},
	}
}

// func (interval Interval[T]) Union(other Interval[T]) Set[T] {
// 	if interval.Overlaps(other) {
// 		return Set[T]{Interval[T]{
// 			from: Bound[T]{
// 				Value: min(interval.from.Value, other.from.Value),
// 				Type:  ternary(interval.from.Value < other.from.Value, interval.from.Type, other.from.Type),
// 			},
// 			to: Bound[T]{
// 				Value: max(interval.to.Value, other.to.Value),
// 				Type:  ternary(interval.to.Value < other.to.Value, other.to.Type, interval.to.Type),
// 			},
// 		}}
// 	}
// 	if interval.to.Value == other.from.Value && interval.to.Type != other.from.Type {
// 		return Set[T]{Interval[T]{
// 			from: Bound[T]{
// 				Value: interval.from.Value,
// 				Type:  interval.from.Type,
// 			},
// 			to: Bound[T]{
// 				Value: other.to.Value,
// 				Type:  other.to.Type,
// 			},
// 		}}
// 	}
// 	if interval.from.Value == other.to.Value && interval.from.Type != other.to.Type {
// 		return Set[T]{Interval[T]{
// 			from: Bound[T]{
// 				Value: other.from.Value,
// 				Type:  other.from.Type,
// 			},
// 			to: Bound[T]{
// 				Value: interval.to.Value,
// 				Type:  interval.to.Type,
// 			},
// 		}}
// 	}
// 	if interval.from.Value < other.from.Value {
// 		return Set[T]{interval, other}
// 	}
// 	return Set[T]{other, interval}
// }
