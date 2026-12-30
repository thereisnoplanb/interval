package interval

import (
	"testing"
	"time"
)

func testIntersectEqualBoundaries[T any](t *testing.T, closed, leftOpen, rightOpen, bothOpen Interval[T]) {
	t.Helper()
	for _, test := range []struct {
		name  string
		other Interval[T]
	}{
		{
			name:  "left open",
			other: leftOpen,
		},
		{
			name:  "right open",
			other: rightOpen,
		},
		{
			name:  "both open",
			other: bothOpen,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, result := range []Interval[T]{closed.Intersect(test.other), test.other.Intersect(closed)} {
				if !result.Equal(test.other) {
					t.Errorf("Intersect() = %v, want %v", result, test.other)
				}
			}
		})
	}
}

func TestIntersectEqualBoundaries(t *testing.T) {
	t.Run("ordered", func(t *testing.T) {
		testIntersectEqualBoundaries(t,
			Must(Closed(1), Closed(3)),
			Must(Open(1), Closed(3)),
			Must(Closed(1), Open(3)),
			Must(Open(1), Open(3)),
		)
	})
	t.Run("comparable", func(t *testing.T) {
		start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		end := start.Add(24 * time.Hour)
		testIntersectEqualBoundaries(t,
			MustComparable(Closed(start), Closed(end)),
			MustComparable(Open(start), Closed(end)),
			MustComparable(Closed(start), Open(end)),
			MustComparable(Open(start), Open(end)),
		)
	})
}

func testBoundaryOperations[T any](t *testing.T, bounded, leftOpen, rightOpen, unbounded, leftUnbounded, rightUnbounded Interval[T]) {
	t.Helper()
	for _, test := range []struct {
		name         string
		first        Interval[T]
		second       Interval[T]
		intersection Interval[T]
		union        Interval[T]
	}{
		{
			name:         "left open",
			first:        bounded,
			second:       leftOpen,
			intersection: leftOpen,
			union:        bounded,
		},
		{
			name:         "right open",
			first:        bounded,
			second:       rightOpen,
			intersection: rightOpen,
			union:        bounded,
		},
		{
			name:         "unbounded",
			first:        bounded,
			second:       unbounded,
			intersection: bounded,
			union:        unbounded,
		},
		{
			name:         "left unbounded",
			first:        bounded,
			second:       leftUnbounded,
			intersection: bounded,
			union:        leftUnbounded,
		},
		{
			name:         "right unbounded",
			first:        bounded,
			second:       rightUnbounded,
			intersection: bounded,
			union:        rightUnbounded,
		},
		{
			name:         "opposite unbounded",
			first:        leftUnbounded,
			second:       rightUnbounded,
			intersection: bounded,
			union:        unbounded,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, pair := range [][2]Interval[T]{{test.first, test.second}, {test.second, test.first}} {
				if result := pair[0].Intersect(pair[1]); !result.Equal(test.intersection) {
					t.Errorf("Intersect() = %v, want %v", result, test.intersection)
				}
				if result := pair[0].Union(pair[1]); len(result) != 1 || !result[0].Equal(test.union) {
					t.Errorf("Union() = %v, want [%v]", result, test.union)
				}
				if result, ok := pair[0].Merge(pair[1]); !ok || !result.Equal(test.union) {
					t.Errorf("Merge() = %v, %v, want %v, true", result, ok, test.union)
				}
			}
		})
	}
}

func TestBoundaryOperations(t *testing.T) {
	t.Run("ordered", func(t *testing.T) {
		testBoundaryOperations(t,
			Must(Closed(1), Closed(3)), Must(Open(1), Closed(3)), Must(Closed(1), Open(3)),
			Unbounded[int](), LeftUnbounded(Closed(3)), RightUnbounded(Closed(1)),
		)
	})
	t.Run("comparable", func(t *testing.T) {
		start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		end := start.Add(24 * time.Hour)
		testBoundaryOperations(t,
			MustComparable(Closed(start), Closed(end)), MustComparable(Open(start), Closed(end)), MustComparable(Closed(start), Open(end)),
			UnboundedComparable[time.Time](), LeftUnboundedComparable(Closed(end)), RightUnboundedComparable(Closed(start)),
		)
	})
}
