package interval

import (
	"fmt"

	"github.com/thereisnoplanb/interval/internal/bound"
	"github.com/thereisnoplanb/utilities"
)

type comparable[T any] interface {
	Compare(T) int
}

type Interval[T comparable[T]] struct {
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
	return interval.from.Value.Compare(interval.to.Value) == 0 && interval.from.Type == bound.Open && interval.to.Type == bound.Open
}

func (interval Interval[T]) String() string {
	return fmt.Sprintf("%c%v, %v%c", utilities.Ternary(interval.from.Type == bound.Open, '(', '['), interval.from.Value, interval.to.Value, utilities.Ternary(interval.to.Type == bound.Open, ')', ']'))
}

func (interval Interval[T]) Contains(value T) bool {
	return ((interval.from.Type == bound.Closed && interval.from.Value.Compare(value) == 0) || interval.from.Value.Compare(value) < 0) &&
		((interval.to.Type == bound.Closed && interval.to.Value.Compare(value) == 0) || value.Compare(interval.to.Value) < 0)
}

func (interval Interval[T]) Overlaps(other Interval[T]) bool {
	return ((interval.from.Value.Compare(other.to.Value) == 0 && interval.from.Type == bound.Closed && other.to.Type == bound.Closed) || interval.from.Value.Compare(other.to.Value) < 0) &&
		((interval.to.Value.Compare(other.from.Value) == 0 && interval.from.Type == bound.Closed && other.to.Type == bound.Closed) || interval.to.Value.Compare(other.from.Value) > 0)
}

func (interval Interval[T]) Intersect(other Interval[T]) *Interval[T] {
	if !interval.Overlaps(other) {
		return nil
	}
	return &Interval[T]{
		from: bound.Bound[T]{
			Value: utilities.Ternary(interval.from.Value.Compare(other.from.Value) < 0, other.from.Value, interval.from.Value),
			Type:  utilities.Ternary(interval.from.Value.Compare(other.from.Value) < 0, other.from.Type, interval.from.Type),
		},
		to: bound.Bound[T]{
			Value: utilities.Ternary(interval.to.Value.Compare(other.to.Value) < 0, interval.to.Value, other.to.Value),
			Type:  utilities.Ternary(interval.to.Value.Compare(other.to.Value) < 0, interval.to.Type, other.to.Type),
		},
	}
}

// func (r RangeComparable[T]) Union(other RangeComparable[T]) SetComparable[T] {
// 	if r.Overlaps(other) {
// 		return SetComparable[T]{RangeComparable[T]{
// 			from: Bound[T]{
// 				Value: utilities.Ternary(r.from.Value.Compare(other.from.Value) < 0, r.from.Value, other.from.Value),
// 				Type:  utilities.Ternary(r.from.Value.Compare(other.from.Value) < 0, r.from.Type, other.from.Type),
// 			},
// 			to: Bound[T]{
// 				Value: utilities.Ternary(r.to.Value.Compare(other.to.Value) < 0, other.to.Value, r.to.Value),
// 				Type:  utilities.Ternary(r.to.Value.Compare(other.to.Value) < 0, other.to.Type, r.to.Type),
// 			},
// 		}}
// 	}
// 	if r.to.Value.Compare(other.from.Value) == 0 && r.to.Type != other.from.Type {
// 		return SetComparable[T]{RangeComparable[T]{
// 			from: Bound[T]{
// 				Value: r.from.Value,
// 				Type:  r.from.Type,
// 			},
// 			to: Bound[T]{
// 				Value: other.to.Value,
// 				Type:  other.to.Type,
// 			},
// 		}}
// 	}
// 	if r.from.Value.Compare(other.to.Value) == 0 && r.from.Type != other.to.Type {
// 		return SetComparable[T]{RangeComparable[T]{
// 			from: Bound[T]{
// 				Value: other.from.Value,
// 				Type:  other.from.Type,
// 			},
// 			to: Bound[T]{
// 				Value: r.to.Value,
// 				Type:  r.to.Type,
// 			},
// 		}}
// 	}
// 	if r.from.Value.Compare(other.from.Value) < 0 {
// 		return SetComparable[T]{r, other}
// 	}
// 	return SetComparable[T]{other, r}
// }

// type SetComparable[T comparable[T]] []RangeComparable[T]

// func NewSetComparable[T comparable[T]](ranges ...RangeComparable[T]) SetComparable[T] {
// 	var set SetComparable[T] = ranges

// 	return set
// }

//func (set Set[T]) normalize()

// func (set Set[T]) sort() {
// 	sort.Slice(set, func(i, j int) bool {
// 		return set[j].from < set[i].from
// 	})
// }
