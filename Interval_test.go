package interval

import (
	"reflect"
	"testing"
)

func TestRange_String(t *testing.T) {
	tests := []struct {
		name string
		r    Interval[int]
		want string
	}{
		{
			name: "Open",
			r:    MustOpen(1, 4),
			want: "(1, 4)",
		},
		{
			name: "Closed",
			r:    MustClosed(1, 4),
			want: "[1, 4]",
		},
		{
			name: "Open",
			r:    MustLeftOpen(1, 4),
			want: "(1, 4]",
		},
		{
			name: "Open",
			r:    MustRightOpen(1, 4),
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
		r    Interval[float64]
		want string
	}{
		{
			name: "Open",
			r:    MustOpen(1.1, 4.1),
			want: "(1.1, 4.1)",
		},
		{
			name: "Closed",
			r:    MustClosed(1.1, 4.1),
			want: "[1.1, 4.1]",
		},
		{
			name: "Open",
			r:    MustLeftOpen(1.1, 4.1),
			want: "(1.1, 4.1]",
		},
		{
			name: "Open",
			r:    MustRightOpen(1.1, 4.1),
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
