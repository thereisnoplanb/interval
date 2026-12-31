package interval_test

import (
	"testing"

	interval "github.com/thereisnoplanb/interval/comparable"
)

type comparableInt int

func (value comparableInt) Compare(other comparableInt) int {
	if value < other {
		return -1
	}
	if value > other {
		return 1
	}
	return 0
}

func TestInterval_Intersect(t *testing.T) {

	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		this  interval.Interval[comparableInt]
		other interval.Interval[comparableInt]
		want  interval.Interval[comparableInt]
	}{
		{
			name:  "this contains other",
			this:  interval.Must(interval.Open(comparableInt(1)), interval.Open(comparableInt(9))),
			other: interval.Must(interval.Open(comparableInt(3)), interval.Open(comparableInt(7))),
			want:  interval.Must(interval.Open(comparableInt(3)), interval.Open(comparableInt(7))),
		},
		{
			name:  "this overlaps other on right side",
			this:  interval.Must(interval.Open(comparableInt(1)), interval.Open(comparableInt(5))),
			other: interval.Must(interval.Open(comparableInt(3)), interval.Open(comparableInt(7))),
			want:  interval.Must(interval.Open(comparableInt(3)), interval.Open(comparableInt(5))),
		},
		{
			name:  "this overlaps other on left side",
			this:  interval.Must(interval.Open(comparableInt(3)), interval.Open(comparableInt(7))),
			other: interval.Must(interval.Open(comparableInt(1)), interval.Open(comparableInt(5))),
			want:  interval.Must(interval.Open(comparableInt(3)), interval.Open(comparableInt(5))),
		},
		{
			name:  "no overlap",
			this:  interval.Must(interval.Open(comparableInt(1)), interval.Open(comparableInt(3))),
			other: interval.Must(interval.Open(comparableInt(4)), interval.Open(comparableInt(7))),
			want:  interval.Empty[comparableInt](),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.this.Intersect(tt.other)
			if !got.Equal(tt.want) {
				t.Errorf("Intersect() = %v, want %v", got, tt.want)
			}
		})
	}
}
