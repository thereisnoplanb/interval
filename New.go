package interval

import (
	"cmp"
	"errors"

	"github.com/thereisnoplanb/interval/internal/bound"
)

func newInterval[T cmp.Ordered](from T, fromBoundType bound.BoundType, to T, toBoundType bound.BoundType) (interval Interval[T], err error) {
	if from > to {
		err = errors.New("from is greater than to")
	} else if from == to && fromBoundType != toBoundType {
		err = errors.New("improper bound")
	}
	return Interval[T]{
		from: bound.Bound[T]{
			Value: from,
			Type:  fromBoundType,
		},
		to: bound.Bound[T]{
			Value: to,
			Type:  toBoundType,
		},
	}, err
}

func NewOpen[T cmp.Ordered](from, to T) (Interval[T], error) {
	return newInterval(from, bound.Open, to, bound.Open)
}

func NewClosed[T cmp.Ordered](from, to T) (Interval[T], error) {
	return newInterval(from, bound.Closed, to, bound.Closed)
}

func NewRightOpen[T cmp.Ordered](from, to T) (Interval[T], error) {
	return newInterval(from, bound.Closed, to, bound.Open)
}

func NewLeftOpen[T cmp.Ordered](from, to T) (Interval[T], error) {
	return newInterval(from, bound.Open, to, bound.Closed)
}
