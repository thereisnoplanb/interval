package interval

import (
	"errors"

	"github.com/thereisnoplanb/interval/internal/bound"
)

func newInterval[T comparable[T]](from T, fromBoundType bound.BoundType, to T, toBoundType bound.BoundType) (r Interval[T], err error) {
	if from.Compare(to) > 0 {
		err = errors.New("from is greater than to")
	} else if from.Compare(to) == 0 && fromBoundType != toBoundType {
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

func NewOpen[T comparable[T]](from, to T) (Interval[T], error) {
	return newInterval(from, bound.Open, to, bound.Open)
}

func NewClosed[T comparable[T]](from, to T) (Interval[T], error) {
	return newInterval(from, bound.Closed, to, bound.Closed)
}

func NewRightOpen[T comparable[T]](from, to T) (Interval[T], error) {
	return newInterval(from, bound.Closed, to, bound.Open)
}

func NewLeftOpen[T comparable[T]](from, to T) (Interval[T], error) {
	return newInterval(from, bound.Open, to, bound.Closed)
}
