package ranges

import (
	"cmp"
	"errors"
	"fmt"
)

type BoundType int

const Open BoundType = 1
const Closed BoundType = 2

type Bound[T any] struct {
	Value T
	Type  BoundType
}

type Range[T cmp.Ordered] struct {
	from Bound[T]
	to   Bound[T]
}

func (r Range[T]) From() T {
	return r.from.Value
}

func (r Range[T]) To() T {
	return r.to.Value
}

func (r Range[T]) IsEmpty() bool {
	return r.from.Value == r.to.Value && r.from.Type == Open && r.to.Type == Open
}

func newRange[T cmp.Ordered](from T, fromBoundType BoundType, to T, toBoundType BoundType) (r Range[T], err error) {
	if from > to {
		err = errors.New("from is greater than to")
	} else if from == to && fromBoundType != toBoundType {
		err = errors.New("improper bound")
	}
	return Range[T]{
		from: Bound[T]{
			Value: from,
			Type:  fromBoundType,
		},
		to: Bound[T]{
			Value: to,
			Type:  toBoundType,
		},
	}, err
}

// func newRange[T cmp.Ordered](from, to T, fromBound Bound) (Range[T], error) {
// 	if from > to {
// 		return Range[T]{}, errors.New("from is greater than to")
// 	}
// 	if from == to && bound != Closed {
// 		return Range[T]{}, errors.New("improper bound")
// 	}
// 	return Range[T]{
// 		from:         from,
// 		to:           to,
// 		containsFrom: bound == Closed || bound == RightOpen,
// 		containsTo:   bound == Closed || bound == LeftOpen,
// 	}, nil
// }

func NewRangeOpen[T cmp.Ordered](from, to T) (Range[T], error) {
	return newRange(from, Open, to, Open)
}

func NewRangeClosed[T cmp.Ordered](from, to T) (Range[T], error) {
	return newRange(from, Closed, to, Closed)
}

func NewRangeRightOpen[T cmp.Ordered](from, to T) (Range[T], error) {
	return newRange(from, Closed, to, Open)
}

func NewRangeLeftOpen[T cmp.Ordered](from, to T) (Range[T], error) {
	return newRange(from, Open, to, Closed)
}

func MustNewRangeOpen[T cmp.Ordered](from, to T) Range[T] {
	r, err := NewRangeOpen(from, to)
	if err != nil {
		panic(err)
	}
	return r
}

func MustNewRangeClosed[T cmp.Ordered](from, to T) Range[T] {
	r, err := NewRangeClosed(from, to)
	if err != nil {
		panic(err)
	}
	return r
}

func MustNewRangeLeftOpen[T cmp.Ordered](from, to T) Range[T] {
	r, err := NewRangeLeftOpen(from, to)
	if err != nil {
		panic(err)
	}
	return r
}

func MustNewRangeRightOpen[T cmp.Ordered](from, to T) Range[T] {
	r, err := NewRangeRightOpen(from, to)
	if err != nil {
		panic(err)
	}
	return r
}

func tenary[T any](condition bool, true T, false T) T {
	if condition {
		return true
	}
	return false
}

func (r Range[T]) String() string {
	return fmt.Sprintf("%c%v, %v%c", tenary(r.from.Type == Open, '(', '['), r.from.Value, r.to.Value, tenary(r.to.Type == Open, ')', ']'))
}

func (r Range[T]) Contains(value T) bool {
	return ((r.from.Type == Closed && r.from.Value == value) || r.from.Value < value) &&
		((r.to.Type == Closed && r.to.Value == value) || value < r.to.Value)
}

func (r Range[T]) Overlaps(other Range[T]) bool {
	return ((r.from.Value == other.to.Value && r.from.Type == Closed && other.to.Type == Closed) || r.from.Value < other.to.Value) &&
		((r.to.Value == other.from.Value && r.from.Type == Closed && other.to.Type == Closed) || r.to.Value > other.from.Value)
}

func (r Range[T]) Intersect(other Range[T]) *Range[T] {
	if !r.Overlaps(other) {
		return nil
	}
	return &Range[T]{
		from: Bound[T]{
			Value: max(r.from.Value, other.from.Value),
			Type:  tenary(r.from.Value < other.from.Value, other.from.Type, r.from.Type),
		},
		to: Bound[T]{
			Value: min(r.to.Value, other.to.Value),
			Type:  tenary(r.to.Value < other.to.Value, r.to.Type, other.to.Type),
		},
	}
}

func (r Range[T]) Union(other Range[T]) Set[T] {
	if r.Overlaps(other) {
		return Set[T]{Range[T]{
			from: Bound[T]{
				Value: min(r.from.Value, other.from.Value),
				Type:  tenary(r.from.Value < other.from.Value, r.from.Type, other.from.Type),
			},
			to: Bound[T]{
				Value: max(r.to.Value, other.to.Value),
				Type:  tenary(r.to.Value < other.to.Value, other.to.Type, r.to.Type),
			},
		}}
	}
	if r.to.Value == other.from.Value && r.to.Type != other.from.Type {
		return Set[T]{Range[T]{
			from: Bound[T]{
				Value: r.from.Value,
				Type:  r.from.Type,
			},
			to: Bound[T]{
				Value: other.to.Value,
				Type:  other.to.Type,
			},
		}}
	}
	if r.from.Value == other.to.Value && r.from.Type != other.to.Type {
		return Set[T]{Range[T]{
			from: Bound[T]{
				Value: other.from.Value,
				Type:  other.from.Type,
			},
			to: Bound[T]{
				Value: r.to.Value,
				Type:  r.to.Type,
			},
		}}
	}
	if r.from.Value < other.from.Value {
		return Set[T]{r, other}
	}
	return Set[T]{other, r}
}

type Set[T cmp.Ordered] []Range[T]

func NewSet[T cmp.Ordered](ranges ...Range[T]) Set[T] {
	var set Set[T] = ranges

	return set
}

//func (set Set[T]) normalize()

// func (set Set[T]) sort() {
// 	sort.Slice(set, func(i, j int) bool {
// 		return set[j].from < set[i].from
// 	})
// }
