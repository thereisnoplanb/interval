package ranges

import (
	"reflect"
	"testing"
)

func TestRange_String(t *testing.T) {
	tests := []struct {
		name string
		r    Range[int]
		want string
	}{
		{
			name: "Open",
			r:    MustNewRangeOpen(1, 4),
			want: "(1, 4)",
		},
		{
			name: "Closed",
			r:    MustNewRangeClosed(1, 4),
			want: "[1, 4]",
		},
		{
			name: "Open",
			r:    MustNewRangeLeftOpen(1, 4),
			want: "(1, 4]",
		},
		{
			name: "Open",
			r:    MustNewRangeRightOpen(1, 4),
			want: "[1, 4)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.String(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Range.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRange_StringFloat64(t *testing.T) {
	tests := []struct {
		name string
		r    Range[float64]
		want string
	}{
		{
			name: "Open",
			r:    MustNewRangeOpen(1.1, 4.1),
			want: "(1.1, 4.1)",
		},
		{
			name: "Closed",
			r:    MustNewRangeClosed(1.1, 4.1),
			want: "[1.1, 4.1]",
		},
		{
			name: "Open",
			r:    MustNewRangeLeftOpen(1.1, 4.1),
			want: "(1.1, 4.1]",
		},
		{
			name: "Open",
			r:    MustNewRangeRightOpen(1.1, 4.1),
			want: "[1.1, 4.1)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.String(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Range.String() = %v, want %v", got, tt.want)
			}
		})
	}
}
