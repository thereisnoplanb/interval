package ranges

import (
	"errors"
	"fmt"
)

type comparable[T any] interface {
	Compare(T) int
}

type RangeComparable[T comparable[T]] struct {
	from Bound[T]
	to   Bound[T]
}

func (r RangeComparable[T]) From() T {
	return r.from.Value
}

func (r RangeComparable[T]) To() T {
	return r.to.Value
}

func (r RangeComparable[T]) IsEmpty() bool {
	return r.from.Value.Compare(r.to.Value) == 0 && r.from.Type == Open && r.to.Type == Open
}

func newRangeComparable[T comparable[T]](from T, fromBoundType BoundType, to T, toBoundType BoundType) (r RangeComparable[T], err error) {
	if from.Compare(to) > 0 {
		err = errors.New("from is greater than to")
	} else if from.Compare(to) == 0 && fromBoundType != toBoundType {
		err = errors.New("improper bound")
	}
	return RangeComparable[T]{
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

func NewRangeComparableOpen[T comparable[T]](from, to T) (RangeComparable[T], error) {
	return newRangeComparable(from, Open, to, Open)
}

func NewRangeComparableClosed[T comparable[T]](from, to T) (RangeComparable[T], error) {
	return newRangeComparable(from, Closed, to, Closed)
}

func NewRangeComparableRightOpen[T comparable[T]](from, to T) (RangeComparable[T], error) {
	return newRangeComparable(from, Closed, to, Open)
}

func NewRangeComparableLeftOpen[T comparable[T]](from, to T) (RangeComparable[T], error) {
	return newRangeComparable(from, Open, to, Closed)
}

func MustNewRangeComparableOpen[T comparable[T]](from, to T) RangeComparable[T] {
	r, err := NewRangeComparableOpen(from, to)
	if err != nil {
		panic(err)
	}
	return r
}

func MustNewRangeComparableClosed[T comparable[T]](from, to T) RangeComparable[T] {
	r, err := NewRangeComparableClosed(from, to)
	if err != nil {
		panic(err)
	}
	return r
}

func MustNewRangeComparableLeftOpen[T comparable[T]](from, to T) RangeComparable[T] {
	r, err := NewRangeComparableLeftOpen(from, to)
	if err != nil {
		panic(err)
	}
	return r
}

func MustNewRangeComparableRightOpen[T comparable[T]](from, to T) RangeComparable[T] {
	r, err := NewRangeComparableRightOpen(from, to)
	if err != nil {
		panic(err)
	}
	return r
}

func (r RangeComparable[T]) String() string {
	return fmt.Sprintf("%c%v, %v%c", tenary(r.from.Type == Open, '(', '['), r.from.Value, r.to.Value, tenary(r.to.Type == Open, ')', ']'))
}

func (r RangeComparable[T]) Contains(value T) bool {
	return ((r.from.Type == Closed && r.from.Value.Compare(value) == 0) || r.from.Value.Compare(value) < 0) &&
		((r.to.Type == Closed && r.to.Value.Compare(value) == 0) || value.Compare(r.to.Value) < 0)
}

func (r RangeComparable[T]) Overlaps(other RangeComparable[T]) bool {
	return ((r.from.Value.Compare(other.to.Value) == 0 && r.from.Type == Closed && other.to.Type == Closed) || r.from.Value.Compare(other.to.Value) < 0) &&
		((r.to.Value.Compare(other.from.Value) == 0 && r.from.Type == Closed && other.to.Type == Closed) || r.to.Value.Compare(other.from.Value) > 0)
}

func (r RangeComparable[T]) Intersect(other RangeComparable[T]) *RangeComparable[T] {
	if !r.Overlaps(other) {
		return nil
	}
	return &RangeComparable[T]{
		from: Bound[T]{
			Value: tenary(r.from.Value.Compare(other.from.Value) < 0, other.from.Value, r.from.Value),
			Type:  tenary(r.from.Value.Compare(other.from.Value) < 0, other.from.Type, r.from.Type),
		},
		to: Bound[T]{
			Value: tenary(r.to.Value.Compare(other.to.Value) < 0, r.to.Value, other.to.Value),
			Type:  tenary(r.to.Value.Compare(other.to.Value) < 0, r.to.Type, other.to.Type),
		},
	}
}

func (r RangeComparable[T]) Union(other RangeComparable[T]) SetComparable[T] {
	if r.Overlaps(other) {
		return SetComparable[T]{RangeComparable[T]{
			from: Bound[T]{
				Value: tenary(r.from.Value.Compare(other.from.Value) < 0, r.from.Value, other.from.Value),
				Type:  tenary(r.from.Value.Compare(other.from.Value) < 0, r.from.Type, other.from.Type),
			},
			to: Bound[T]{
				Value: tenary(r.to.Value.Compare(other.to.Value) < 0, other.to.Value, r.to.Value),
				Type:  tenary(r.to.Value.Compare(other.to.Value) < 0, other.to.Type, r.to.Type),
			},
		}}
	}
	if r.to.Value.Compare(other.from.Value) == 0 && r.to.Type != other.from.Type {
		return SetComparable[T]{RangeComparable[T]{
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
	if r.from.Value.Compare(other.to.Value) == 0 && r.from.Type != other.to.Type {
		return SetComparable[T]{RangeComparable[T]{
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
	if r.from.Value.Compare(other.from.Value) < 0 {
		return SetComparable[T]{r, other}
	}
	return SetComparable[T]{other, r}
}

type SetComparable[T comparable[T]] []RangeComparable[T]

func NewSetComparable[T comparable[T]](ranges ...RangeComparable[T]) SetComparable[T] {
	var set SetComparable[T] = ranges

	return set
}

//func (set Set[T]) normalize()

// func (set Set[T]) sort() {
// 	sort.Slice(set, func(i, j int) bool {
// 		return set[j].from < set[i].from
// 	})
// }
