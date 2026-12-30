package interval

import (
	"reflect"
	"testing"
)

func TestRange2_String(t *testing.T) {
	x := Must(Closed(1), Closed(3))
	y := Must(Open(1), Open(3))
	z := x.Intersect(y)
	println(z.String())
}

// func TestRange2_String(t *testing.T) {
// 	tests := []struct {
// 		name     string
// 		interval IInterval[int]
// 		want     string
// 	}{
// 		{
// 			name:     "Open",
// 			interval: Must(1, 4, IntervalType.Open),
// 			want:     "(1, 4)",
// 		},
// 		{
// 			name:     "Closed",
// 			interval: Must(1, 4, IntervalType.Closed),
// 			want:     "[1, 4]",
// 		},
// 		{
// 			name:     "LeftOpen",
// 			interval: Must(1, 4, IntervalType.RightClosed),
// 			want:     "(1, 4]",
// 		},
// 		{
// 			name:     "RightOpen",
// 			interval: Must(1, 4, IntervalType.LeftClosed),
// 			want:     "[1, 4)",
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := tt.interval.String(); !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Range.String() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestRange2_StringFloat64(t *testing.T) {
// 	tests := []struct {
// 		name     string
// 		interval IInterval[float64]
// 		want     string
// 	}{
// 		{
// 			name:     "Open",
// 			interval: Must(1.1, 4.1, IntervalType.Open),
// 			want:     "(1.1, 4.1)",
// 		},
// 		{
// 			name:     "Closed",
// 			interval: Must(1.1, 4.1, IntervalType.Closed),
// 			want:     "[1.1, 4.1]",
// 		},
// 		{
// 			name:     "LeftOpen",
// 			interval: Must(1.1, 4.1, IntervalType.RightClosed),
// 			want:     "(1.1, 4.1]",
// 		},
// 		{
// 			name:     "RightOpen",
// 			interval: Must(1.1, 4.1, IntervalType.LeftClosed),
// 			want:     "[1.1, 4.1)",
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := tt.interval.String(); !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Range.String() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestRange2_ContainsInt(t *testing.T) {
// 	type args struct {
// 		value int
// 	}
// 	tests := []struct {
// 		name     string
// 		interval IInterval[int]
// 		args     args
// 		want     bool
// 	}{
// 		{
// 			name:     "Open - not contains",
// 			interval: Must(1, 4, IntervalType.Open),
// 			args: args{
// 				value: 0,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Open - not contains left bound",
// 			interval: Must(1, 4, IntervalType.Open),
// 			args: args{
// 				value: 1,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Open - contains",
// 			interval: Must(1, 4, IntervalType.Open),
// 			args: args{
// 				value: 2,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "Open - not contains right bound",
// 			interval: Must(1, 4, IntervalType.Open),
// 			args: args{
// 				value: 4,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Open - not contains",
// 			interval: Must(1, 4, IntervalType.Open),
// 			args: args{
// 				value: 5,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Closed - not contains",
// 			interval: Must(1, 4, IntervalType.Closed),
// 			args: args{
// 				value: 0,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Closed - contains left bound",
// 			interval: Must(1, 4, IntervalType.Closed),
// 			args: args{
// 				value: 1,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "Closed - contains",
// 			interval: Must(1, 4, IntervalType.Closed),
// 			args: args{
// 				value: 2,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "Closed - contains right bound",
// 			interval: Must(1, 4, IntervalType.Closed),
// 			args: args{
// 				value: 4,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "Closed - not contains",
// 			interval: Must(1, 4, IntervalType.Closed),
// 			args: args{
// 				value: 5,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "LeftOpen - not contains",
// 			interval: Must(1, 4, IntervalType.RightClosed),
// 			args: args{
// 				value: 0,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "LeftOpen - not contains",
// 			interval: Must(1, 4, IntervalType.RightClosed),
// 			args: args{
// 				value: 1,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "LeftOpen - contains",
// 			interval: Must(1, 4, IntervalType.RightClosed),
// 			args: args{
// 				value: 2,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "LeftOpen - contains",
// 			interval: Must(1, 4, IntervalType.RightClosed),
// 			args: args{
// 				value: 4,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "LeftOpen - not contains",
// 			interval: Must(1, 4, IntervalType.RightClosed),
// 			args: args{
// 				value: 5,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "RightOpen - not contains",
// 			interval: Must(1, 4, IntervalType.LeftClosed),
// 			args: args{
// 				value: 0,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "RightOpen - contains left bound",
// 			interval: Must(1, 4, IntervalType.LeftClosed),
// 			args: args{
// 				value: 1,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "RightOpen - contains",
// 			interval: Must(1, 4, IntervalType.LeftClosed),
// 			args: args{
// 				value: 2,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "RightOpen - not contains right bound",
// 			interval: Must(1, 4, IntervalType.LeftClosed),
// 			args: args{
// 				value: 4,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "RightOpen - not contains",
// 			interval: Must(1, 4, IntervalType.LeftClosed),
// 			args: args{
// 				value: 5,
// 			},
// 			want: false,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := tt.interval.Contains(tt.args.value); !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Range.Contains() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestRange2_ContainsFloat64(t *testing.T) {
// 	type args struct {
// 		value float64
// 	}
// 	tests := []struct {
// 		name     string
// 		interval IInterval[float64]
// 		args     args
// 		want     bool
// 	}{
// 		{
// 			name:     "Open - not contains",
// 			interval: Must(1.0, 4.0, IntervalType.Open),
// 			args: args{
// 				value: 0,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Open - not contains left bound",
// 			interval: Must(1.0, 4.0, IntervalType.Open),
// 			args: args{
// 				value: 1,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Open - contains",
// 			interval: Must(1.0, 4.0, IntervalType.Open),
// 			args: args{
// 				value: 2,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "Open - not contains right bound",
// 			interval: Must(1.0, 4.0, IntervalType.Open),
// 			args: args{
// 				value: 4,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Open - not contains",
// 			interval: Must(1.0, 4.0, IntervalType.Open),
// 			args: args{
// 				value: 5,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Closed - not contains",
// 			interval: Must(1.0, 4.0, IntervalType.Closed),
// 			args: args{
// 				value: 0,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "Closed - contains left bound",
// 			interval: Must(1.0, 4.0, IntervalType.Closed),
// 			args: args{
// 				value: 1,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "Closed - contains",
// 			interval: Must(1.0, 4.0, IntervalType.Closed),
// 			args: args{
// 				value: 2,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "Closed - contains right bound",
// 			interval: Must(1.0, 4.0, IntervalType.Closed),
// 			args: args{
// 				value: 4,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "Closed - not contains",
// 			interval: Must(1.0, 4.0, IntervalType.Closed),
// 			args: args{
// 				value: 5,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "LeftOpen - not contains",
// 			interval: Must(1.0, 4.0, IntervalType.RightClosed),
// 			args: args{
// 				value: 0,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "LeftOpen - not contains",
// 			interval: Must(1.0, 4.0, IntervalType.RightClosed),
// 			args: args{
// 				value: 1,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "LeftOpen - contains",
// 			interval: Must(1.0, 4.0, IntervalType.RightClosed),
// 			args: args{
// 				value: 2,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "LeftOpen - contains",
// 			interval: Must(1.0, 4.0, IntervalType.RightClosed),
// 			args: args{
// 				value: 4,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "LeftOpen - not contains",
// 			interval: Must(1.0, 4.0, IntervalType.RightClosed),
// 			args: args{
// 				value: 5,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "RightOpen - not contains",
// 			interval: Must(1.0, 4.0, IntervalType.LeftClosed),
// 			args: args{
// 				value: 0,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "RightOpen - contains left bound",
// 			interval: Must(1.0, 4.0, IntervalType.LeftClosed),
// 			args: args{
// 				value: 1,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "RightOpen - contains",
// 			interval: Must(1.0, 4.0, IntervalType.LeftClosed),
// 			args: args{
// 				value: 2,
// 			},
// 			want: true,
// 		},
// 		{
// 			name:     "RightOpen - not contains right bound",
// 			interval: Must(1.0, 4.0, IntervalType.LeftClosed),
// 			args: args{
// 				value: 4,
// 			},
// 			want: false,
// 		},
// 		{
// 			name:     "RightOpen - not contains",
// 			interval: Must(1.0, 4.0, IntervalType.LeftClosed),
// 			args: args{
// 				value: 5,
// 			},
// 			want: false,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if got := tt.interval.Contains(tt.args.value); !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Range.Contains() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

func TestInterval_Contains(t *testing.T) {
	tests := []struct {
		name  string
		this  Interval[int]
		value int
		want  bool
	}{
		{
			name:  "Empty interval does not contain any value",
			this:  Empty[int](),
			value: 0,
			want:  false,
		},
		{
			name:  "Infinite interval contains any value",
			this:  Unbounded[int](),
			value: 0,
			want:  true,
		},
		{
			name:  "Interval [1, 3) contains 1",
			this:  Must(Closed(1), Open(3)),
			value: 1,
			want:  true,
		},
		{
			name:  "Interval [1, 3) contains 2",
			this:  Must(Closed(1), Open(3)),
			value: 2,
			want:  true,
		},
		{
			name:  "Interval [1, 3) does not contain 3",
			this:  Must(Closed(1), Open(3)),
			value: 3,
			want:  false,
		},
		{
			name:  "Interval [1, 3) does not contain 4",
			this:  Must(Closed(1), Open(3)),
			value: 4,
			want:  false,
		},
		{
			name:  "Interval [1, 3) does not contain 0",
			this:  Must(Closed(1), Open(3)),
			value: 0,
			want:  false,
		},
		{
			name:  "Interval (1, 3] does not contain 1",
			this:  Must(Open(1), Closed(3)),
			value: 1,
			want:  false,
		},
		{
			name:  "Interval (1, 3] contains 2",
			this:  Must(Open(1), Closed(3)),
			value: 2,
			want:  true,
		},
		{
			name:  "Interval (1, 3] contains 3",
			this:  Must(Open(1), Closed(3)),
			value: 3,
			want:  true,
		},
		{
			name:  "Interval (1, 3] does not contain 4",
			this:  Must(Open(1), Closed(3)),
			value: 4,
			want:  false,
		},
		{
			name:  "Interval (1, 3] does not contain 0",
			this:  Must(Open(1), Closed(3)),
			value: 0,
			want:  false,
		},
		{
			name:  "Interval (1, 3) does not contain 1",
			this:  Must(Open(1), Open(3)),
			value: 1,
			want:  false,
		},
		{
			name:  "Interval (1, 3) contains 2",
			this:  Must(Open(1), Open(3)),
			value: 2,
			want:  true,
		},
		{
			name:  "Interval (1, 3) does not contain 3",
			this:  Must(Open(1), Open(3)),
			value: 3,
			want:  false,
		},
		{
			name:  "Interval (1, 3) does not contain 4",
			this:  Must(Open(1), Open(3)),
			value: 4,
			want:  false,
		},
		{
			name:  "Interval (1, 3) does not contain 0",
			this:  Must(Open(1), Open(3)),
			value: 0,
			want:  false,
		},
		{
			name:  "Interval [1, 3] contains 1",
			this:  Must(Closed(1), Closed(3)),
			value: 1,
			want:  true,
		},
		{
			name:  "Interval [1, 3] contains 2",
			this:  Must(Closed(1), Closed(3)),
			value: 2,
			want:  true,
		},
		{
			name:  "Interval [1, 3] contains 3",
			this:  Must(Closed(1), Closed(3)),
			value: 3,
			want:  true,
		},
		{
			name:  "Interval [1, 3] does not contain 4",
			this:  Must(Closed(1), Closed(3)),
			value: 4,
			want:  false,
		},
		{
			name:  "Interval [1, 3] does not contain 0",
			this:  Must(Closed(1), Closed(3)),
			value: 0,
			want:  false,
		},
		{
			name:  "Interval (-∞, 0] contains -1",
			this:  LeftUnbounded(Closed(0)),
			value: -1,
			want:  true,
		},
		{
			name:  "Interval (-∞, 0] contains 0",
			this:  LeftUnbounded(Closed(0)),
			value: 0,
			want:  true,
		},
		{
			name:  "Interval (-∞, 0] does not contain 1",
			this:  LeftUnbounded(Closed(0)),
			value: 1,
			want:  false,
		},
		{
			name:  "Interval [0, +∞) contains 0",
			this:  RightUnbounded(Closed(0)),
			value: 0,
			want:  true,
		},
		{
			name:  "Interval [0, +∞) contains 1",
			this:  RightUnbounded(Closed(0)),
			value: 1,
			want:  true,
		},
		{
			name:  "Interval [0, +∞) does not contain -1",
			this:  RightUnbounded(Closed(0)),
			value: -1,
			want:  false,
		},
		{
			name:  "Interval (-∞, 0) contains -1",
			this:  LeftUnbounded(Open(0)),
			value: -1,
			want:  true,
		},
		{
			name:  "Interval (-∞, 0) does not contain 0",
			this:  LeftUnbounded(Open(0)),
			value: 0,
			want:  false,
		},
		{
			name:  "Interval (-∞, 0) does not contain 1",
			this:  LeftUnbounded(Open(0)),
			value: 1,
			want:  false,
		},
		{
			name:  "Interval (0, +∞) does not contain 0",
			this:  RightUnbounded(Open(0)),
			value: 0,
			want:  false,
		},
		{
			name:  "Interval (0, +∞) contains 1",
			this:  RightUnbounded(Open(0)),
			value: 1,
			want:  true,
		},
		{
			name:  "Interval (0, +∞) does not contain -1",
			this:  RightUnbounded(Open(0)),
			value: -1,
			want:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.this.Contains(tt.value)
			if got != tt.want {
				t.Errorf("Contains() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInterval_String(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		this Interval[int]
		want string
	}{
		{
			name: "Empty interval",
			this: Empty[int](),
			want: "∅",
		},
		{
			name: "Infinite interval",
			this: Unbounded[int](),
			want: "(-∞, +∞)",
		},
		{
			name: "Interval [1, 3)",
			this: Must(Closed(1), Open(3)),
			want: "[1, 3)",
		},
		{
			name: "Interval (1, 3]",
			this: Must(Open(1), Closed(3)),
			want: "(1, 3]",
		},
		{
			name: "Interval (1, 3)",
			this: Must(Open(1), Open(3)),
			want: "(1, 3)",
		},
		{
			name: "Interval [1, 3]",
			this: Must(Closed(1), Closed(3)),
			want: "[1, 3]",
		},
		{
			name: "Interval (-∞, 0]",
			this: LeftUnbounded(Closed(0)),
			want: "(-∞, 0]",
		},
		{
			name: "Interval [0, +∞)",
			this: RightUnbounded(Closed(0)),
			want: "[0, +∞)",
		},
		{
			name: "Interval (-∞, 0)",
			this: LeftUnbounded(Open(0)),
			want: "(-∞, 0)",
		},
		{
			name: "Interval (0, +∞)",
			this: RightUnbounded(Open(0)),
			want: "(0, +∞)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.this.String()
			if got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}

// func TestInterval_Overlaps(t *testing.T) {
// 	tests := []struct {
// 		name string // description of this test case
// 		// Named input parameters for target function.
// 		this  Interval[int]
// 		other Interval[int]
// 		want  bool
// 	}{
// 		{
// 			name:  "Empty interval does not overlap with any interval",
// 			this:  Empty[int](),
// 			other: Must(endpoint.Closed(1), endpoint.Closed(3)),
// 			want:  false,
// 		},
// 		{
// 			name:  "Infinite interval overlaps with any interval",
// 			this:  Infinite[int](),
// 			other: Must(endpoint.Closed(1), endpoint.Closed(3)),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [1, 3) overlaps with [2, 4)",
// 			this:  Must(endpoint.Closed(1), endpoint.Open(3)),
// 			other: Must(endpoint.Closed(2), endpoint.Open(4)),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [1, 3) does not overlap with [3, 5)",
// 			this:  Must(endpoint.Closed(1), endpoint.Open(3)),
// 			other: Must(endpoint.Closed(3), endpoint.Open(5)),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval [1, 3) does not overlap with [4, 6)",
// 			this:  Must(endpoint.Closed(1), endpoint.Open(3)),
// 			other: Must(endpoint.Closed(4), endpoint.Open(6)),
// 			want:  false,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got := tt.this.Overlaps(tt.other)
// 			if got != tt.want {
// 				t.Errorf("Overlaps() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

func TestInterval_Intersect(t *testing.T) {
	tests := []struct {
		name  string // description of this test case
		this  Interval[int]
		other Interval[int]
		want  Interval[int]
	}{
		{
			name:  "Empty interval intersect with empty interval is empty",
			this:  Empty[int](),
			other: Empty[int](),
			want:  Empty[int](),
		},
		{
			name:  "Empty interval intersect with non-empty interval is empty",
			this:  Empty[int](),
			other: Must(Closed(1), Closed(3)),
			want:  Empty[int](),
		},
		{
			name:  "Empty interval intersect with infinite interval is empty",
			this:  Empty[int](),
			other: Unbounded[int](),
			want:  Empty[int](),
		},
		{
			name:  "Non-empty interval intersect with empty interval is empty",
			this:  Must(Closed(1), Closed(3)),
			other: Empty[int](),
			want:  Empty[int](),
		},
		{
			name:  "Non-empty interval intersect with infinite interval is this interval",
			this:  Must(Closed(1), Closed(3)),
			other: Unbounded[int](),
			want:  Must(Closed(1), Closed(3)),
		},
		{
			name:  "Non-empty interval intersect with itself is itself",
			this:  Must(Closed(1), Closed(3)),
			other: Must(Closed(1), Closed(3)),
			want:  Must(Closed(1), Closed(3)),
		},
		{
			name:  "Non-empty interval intersect with non-overlapping interval is empty",
			this:  Must(Closed(1), Closed(3)),
			other: Must(Closed(4), Closed(6)),
			want:  Empty[int](),
		},
		{
			name:  "Non-empty interval intersect with touching interval is one element interval",
			this:  Must(Closed(1), Closed(3)),
			other: Must(Closed(3), Closed(5)),
			want:  Must(Closed(3), Closed(3)),
		},
		{
			name:  "Non-empty interval intersect with touching interval is zero element interval (1)",
			this:  Must(Closed(1), Closed(3)),
			other: Must(Open(3), Closed(5)),
			want:  Empty[int](),
		},
		{
			name:  "Non-empty interval intersect with touching interval is zero element interval (2)",
			this:  Must(Closed(1), Open(3)),
			other: Must(Closed(3), Closed(5)),
			want:  Empty[int](),
		},
		{
			name:  "Non-empty interval intersect with touching interval is zero element interval (3)",
			this:  Must(Closed(1), Open(3)),
			other: Must(Open(3), Closed(5)),
			want:  Empty[int](),
		},
		{
			name:  "Infinite interval intersect with infinite interval is infinite",
			this:  Unbounded[int](),
			other: Unbounded[int](),
			want:  Unbounded[int](),
		},
		{
			name:  "Interval [1, 3] intersect with [2, 4] is [2, 3]",
			this:  Must(Closed(1), Closed(3)),
			other: Must(Closed(2), Closed(4)),
			want:  Must(Closed(2), Closed(3)),
		},
		{
			name:  "Interval [1, 3] intersect with [2, 4) is [2, 3]",
			this:  Must(Closed(1), Closed(3)),
			other: Must(Closed(2), Open(4)),
			want:  Must(Closed(2), Closed(3)),
		},
		{
			name:  "Interval [1, 3] intersect with (2, 4) is (2, 3]",
			this:  Must(Closed(1), Closed(3)),
			other: Must(Open(2), Open(4)),
			want:  Must(Open(2), Closed(3)),
		},
		{
			name:  "Interval [1, 3] intersect with (2, 4] is (2, 3]",
			this:  Must(Closed(1), Closed(3)),
			other: Must(Open(2), Closed(4)),
			want:  Must(Open(2), Closed(3)),
		},
		{
			name:  "Interval [1, 3) intersect with [2, 4] is [2, 3)",
			this:  Must(Closed(1), Open(3)),
			other: Must(Closed(2), Closed(4)),
			want:  Must(Closed(2), Open(3)),
		},
		{
			name:  "Interval [1, 3) intersect with [2, 4) is [2, 3)",
			this:  Must(Closed(1), Open(3)),
			other: Must(Closed(2), Open(4)),
			want:  Must(Closed(2), Open(3)),
		},
		{
			name:  "Interval [1, 3) intersect with (2, 4) is (2, 3)",
			this:  Must(Closed(1), Open(3)),
			other: Must(Open(2), Open(4)),
			want:  Must(Open(2), Open(3)),
		},
		{
			name:  "Interval [1, 3) intersect with (2, 4] is (2, 3)",
			this:  Must(Closed(1), Open(3)),
			other: Must(Open(2), Closed(4)),
			want:  Must(Open(2), Open(3)),
		},
		{
			name:  "Interval (1, 3] intersect with [2, 4] is [2, 3]",
			this:  Must(Open(1), Closed(3)),
			other: Must(Closed(2), Closed(4)),
			want:  Must(Closed(2), Closed(3)),
		},
		{
			name:  "Interval (1, 3] intersect with [2, 4) is [2, 3]",
			this:  Must(Open(1), Closed(3)),
			other: Must(Closed(2), Open(4)),
			want:  Must(Closed(2), Closed(3)),
		},
		{
			name:  "Interval (1, 3] intersect with (2, 4) is (2, 3]",
			this:  Must(Open(1), Closed(3)),
			other: Must(Open(2), Open(4)),
			want:  Must(Open(2), Closed(3)),
		},
		{
			name:  "Interval (1, 3] intersect with (2, 4] is (2, 3]",
			this:  Must(Open(1), Closed(3)),
			other: Must(Open(2), Closed(4)),
			want:  Must(Open(2), Closed(3)),
		},
		{
			name:  "Interval (1, 3) intersect with [2, 4] is [2, 3)",
			this:  Must(Open(1), Open(3)),
			other: Must(Closed(2), Closed(4)),
			want:  Must(Closed(2), Open(3)),
		},
		{
			name:  "Interval (1, 3) intersect with [2, 4) is [2, 3)",
			this:  Must(Open(1), Open(3)),
			other: Must(Closed(2), Open(4)),
			want:  Must(Closed(2), Open(3)),
		},
		{
			name:  "Interval (1, 3) intersect with (2, 4) is (2, 3)",
			this:  Must(Open(1), Open(3)),
			other: Must(Open(2), Open(4)),
			want:  Must(Open(2), Open(3)),
		},
		{
			name:  "Interval (1, 3) intersect with (2, 4] is (2, 3)",
			this:  Must(Open(1), Open(3)),
			other: Must(Open(2), Closed(4)),
			want:  Must(Open(2), Open(3)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.this.Intersect(tt.other)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Intersect() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInterval_Overlaps(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		this  Interval[int]
		other Interval[int]
		want  bool
	}{
		// {
		// 	name:  "Empty interval overlaps with empty interval is false",
		// 	this:  Empty[int](),
		// 	other: Empty[int](),
		// 	want:  false,
		// },
		// {
		// 	name:  "Empty interval overlaps with non-empty interval is false",
		// 	this:  Empty[int](),
		// 	other: Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	want:  false,
		// },
		// {
		// 	name:  "Empty interval overlaps with infinite interval is false",
		// 	this:  Empty[int](),
		// 	other: Infinite[int](),
		// 	want:  false,
		// },
		// {
		// 	name:  "Non-empty interval overlaps with empty interval is false",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Empty[int](),
		// 	want:  false,
		// },
		// {
		// 	name:  "Non-empty interval overlaps with infinite interval is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Infinite[int](),
		// 	want:  true,
		// },
		// {
		// 	name:  "Non-empty interval overlaps with itself is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Non-empty interval overlaps with non-overlapping interval is false",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Closed(4), endpoint.Closed(6)),
		// 	want:  false,
		// },
		// {
		// 	name:  "Non-empty interval overlaps with touching interval is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Closed(3), endpoint.Closed(5)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Non-empty interval overlaps with touching interval is false (1)",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Open(3), endpoint.Closed(5)),
		// 	want:  false,
		// },
		// {
		// 	name:  "Non-empty interval overlaps with touching interval is false (2)",
		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Closed(3), endpoint.Closed(5)),
		// 	want:  false,
		// },
		// {
		// 	name:  "Non-empty interval overlaps with touching interval is false (3)",
		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Open(3), endpoint.Closed(5)),
		// 	want:  false,
		// },
		// {
		// 	name:  "Infinite interval overlaps with infinite interval is true",
		// 	this:  Infinite[int](),
		// 	other: Infinite[int](),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval [1, 3] overlaps with [2, 4] is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Closed(2), endpoint.Closed(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval [1, 3] overlaps with [2, 4) is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Closed(2), endpoint.Open(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval [1, 3] overlaps with (2, 4) is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Open(2), endpoint.Open(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval [1, 3] overlaps with (2, 4] is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Open(2), endpoint.Closed(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval [1, 3) overlaps with [2, 4] is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Closed(2), endpoint.Closed(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval [1, 3) overlaps with [2, 4) is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Closed(2), endpoint.Open(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval [1, 3) overlaps with (2, 4) is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Open(2), endpoint.Open(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval [1, 3) overlaps with (2, 4] is true",
		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Open(2), endpoint.Closed(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval (1, 3] overlaps with [2, 4] is true",
		// 	this:  Must(endpoint.Open(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Closed(2), endpoint.Closed(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval (1, 3] overlaps with [2, 4) is true",
		// 	this:  Must(endpoint.Open(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Closed(2), endpoint.Open(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval (1, 3] overlaps with (2, 4) is true",
		// 	this:  Must(endpoint.Open(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Open(2), endpoint.Open(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval (1, 3] overlaps with (2, 4] is true",
		// 	this:  Must(endpoint.Open(1), endpoint.Closed(3)),
		// 	other: Must(endpoint.Open(2), endpoint.Closed(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval (1, 3) overlaps with [2, 4] is true",
		// 	this:  Must(endpoint.Open(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Closed(2), endpoint.Closed(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval (1, 3) overlaps with [2, 4) is true",
		// 	this:  Must(endpoint.Open(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Closed(2), endpoint.Open(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval (1, 3) overlaps with (2, 4) is true",
		// 	this:  Must(endpoint.Open(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Open(2), endpoint.Open(4)),
		// 	want:  true,
		// },
		// {
		// 	name:  "Interval (1, 3) overlaps with (2, 4] is true",
		// 	this:  Must(endpoint.Open(1), endpoint.Open(3)),
		// 	other: Must(endpoint.Open(2), endpoint.Closed(4)),
		// 	want:  true,
		// },
		{
			name:  "Interval (-∞, 3) overlaps with (2, +∞) is true",
			this:  LeftUnbounded(Open(3)),
			other: RightUnbounded(Open(2)),
			want:  true,
		},
		{
			name:  "Interval (-∞, 2) overlaps with (3, +∞) is false",
			this:  LeftUnbounded(Open(2)),
			other: RightUnbounded(Open(3)),
			want:  false,
		},
		{
			name:  "Interval (-∞, 3] overlaps with [2, +∞) is true",
			this:  LeftUnbounded(Closed(3)),
			other: RightUnbounded(Closed(2)),
			want:  true,
		},
		{
			name:  "Interval (-∞, 2] overlaps with [3, +∞) is false",
			this:  LeftUnbounded(Closed(2)),
			other: RightUnbounded(Closed(3)),
			want:  false,
		},
		{
			name:  "Interval (-∞, 3) overlaps with (3, +∞) is false",
			this:  LeftUnbounded(Open(3)),
			other: RightUnbounded(Open(3)),
			want:  false,
		},
		{
			name:  "Interval (-∞, 3] overlaps with [3, +∞) is true",
			this:  LeftUnbounded(Closed(3)),
			other: RightUnbounded(Closed(3)),
			want:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.this.Overlaps(tt.other)
			if got != tt.want {
				t.Errorf("Overlaps() = %v, want %v", got, tt.want)
			}
		})
	}
}
