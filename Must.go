package interval

import "cmp"

func MustOpen[T cmp.Ordered](from, to T) Interval[T] {
	interval, err := NewOpen(from, to)
	if err != nil {
		panic(err)
	}
	return interval
}

func MustClosed[T cmp.Ordered](from, to T) Interval[T] {
	interval, err := NewClosed(from, to)
	if err != nil {
		panic(err)
	}
	return interval
}

func MustLeftOpen[T cmp.Ordered](from, to T) Interval[T] {
	interval, err := NewLeftOpen(from, to)
	if err != nil {
		panic(err)
	}
	return interval
}

func MustRightOpen[T cmp.Ordered](from, to T) Interval[T] {
	interval, err := NewRightOpen(from, to)
	if err != nil {
		panic(err)
	}
	return interval
}
