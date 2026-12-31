package interval

// import (
// 	"reflect"
// 	"testing"
// 	"time"
// )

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

// func TestIntervalComparable_Contains(t *testing.T) {
// 	tests := []struct {
// 		name  string
// 		this  Interval[time.Time]
// 		value time.Time
// 		want  bool
// 	}{
// 		{
// 			name:  "Empty interval does not contain any value",
// 			this:  EmptyComparable[time.Time](),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Infinite interval contains any value",
// 			this:  UnboundedComparable[time.Time](),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [1, 3) contains 1",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [1, 3) contains 2",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [1, 3) does not contain 3",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval [1, 3) does not contain 4",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2004, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval [1, 3) does not contain 0",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (1, 3] does not contain 1",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (1, 3] contains 2",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval (1, 3] contains 3",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval (1, 3] does not contain 4",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2004, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (1, 3] does not contain 0",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (1, 3) does not contain 1",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (1, 3) contains 2",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval (1, 3) does not contain 3",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (1, 3) does not contain 4",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2004, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (1, 3) does not contain 0",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval [1, 3] contains 1",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [1, 3] contains 2",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2002, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [1, 3] contains 3",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [1, 3] does not contain 4",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2004, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval [1, 3] does not contain 0",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (-∞, 0] contains -1",
// 			this:  LeftUnboundedComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval (-∞, 0] contains 0",
// 			this:  LeftUnboundedComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval (-∞, 0] does not contain 1",
// 			this:  LeftUnboundedComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval [0, +∞) contains 0",
// 			this:  RightUnboundedComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [0, +∞) contains 1",
// 			this:  RightUnboundedComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval [0, +∞) does not contain -1",
// 			this:  RightUnboundedComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (-∞, 0) contains -1",
// 			this:  LeftUnboundedComparable(Open(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval (-∞, 0) does not contain 0",
// 			this:  LeftUnboundedComparable(Open(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (-∞, 0) does not contain 1",
// 			this:  LeftUnboundedComparable(Open(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (0, +∞) does not contain 0",
// 			this:  RightUnboundedComparable(Open(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (0, +∞) contains 1",
// 			this:  RightUnboundedComparable(Open(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval (0, +∞) does not contain -1",
// 			this:  RightUnboundedComparable(Open(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			value: time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC),
// 			want:  false,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got := tt.this.Contains(tt.value)
// 			if got != tt.want {
// 				t.Errorf("Contains() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestIntervalComparable_String(t *testing.T) {
// 	tests := []struct {
// 		name string // description of this test case
// 		this Interval[time.Time]
// 		want string
// 	}{
// 		{
// 			name: "Empty interval",
// 			this: EmptyComparable[time.Time](),
// 			want: "∅",
// 		},
// 		{
// 			name: "Infinite interval",
// 			this: UnboundedComparable[time.Time](),
// 			want: "(-∞, +∞)",
// 		},
// 		{
// 			name: "Interval [1, 3)",
// 			this: MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want: "[2001-01-01 00:00:00 +0000 UTC, 2003-01-03 00:00:00 +0000 UTC)",
// 		},
// 		{
// 			name: "Interval (1, 3]",
// 			this: MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want: "(2001-01-01 00:00:00 +0000 UTC, 2003-01-03 00:00:00 +0000 UTC]",
// 		},
// 		{
// 			name: "Interval (1, 3)",
// 			this: MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want: "(2001-01-01 00:00:00 +0000 UTC, 2003-01-03 00:00:00 +0000 UTC)",
// 		},
// 		{
// 			name: "Interval [1, 3]",
// 			this: MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want: "[2001-01-01 00:00:00 +0000 UTC, 2003-01-03 00:00:00 +0000 UTC]",
// 		},
// 		{
// 			name: "Interval (-∞, 0]",
// 			this: LeftUnboundedComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			want: "(-∞, 2000-01-01 00:00:00 +0000 UTC]",
// 		},
// 		{
// 			name: "Interval [0, +∞)",
// 			this: RightUnboundedComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			want: "[2000-01-01 00:00:00 +0000 UTC, +∞)",
// 		},
// 		{
// 			name: "Interval (-∞, 0)",
// 			this: LeftUnboundedComparable(Open(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			want: "(-∞, 2000-01-01 00:00:00 +0000 UTC)",
// 		},
// 		{
// 			name: "Interval (0, +∞)",
// 			this: RightUnboundedComparable(Open(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			want: "(2000-01-01 00:00:00 +0000 UTC, +∞)",
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got := tt.this.String()
// 			if got != tt.want {
// 				t.Errorf("String() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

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

// func TestIntervalComparable_Intersect(t *testing.T) {
// 	tests := []struct {
// 		name  string // description of this test case
// 		this  Interval[time.Time]
// 		other Interval[time.Time]
// 		want  Interval[time.Time]
// 	}{
// 		{
// 			name:  "Empty interval intersect with empty interval is empty",
// 			this:  EmptyComparable[time.Time](),
// 			other: EmptyComparable[time.Time](),
// 			want:  EmptyComparable[time.Time](),
// 		},
// 		{
// 			name:  "Empty interval intersect with non-empty interval is empty",
// 			this:  EmptyComparable[time.Time](),
// 			other: MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2000, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want:  EmptyComparable[time.Time](),
// 		},
// 		{
// 			name:  "Empty interval intersect with infinite interval is empty",
// 			this:  EmptyComparable[time.Time](),
// 			other: UnboundedComparable[time.Time](),
// 			want:  EmptyComparable[time.Time](),
// 		},
// 		{
// 			name:  "Non-empty interval intersect with empty interval is empty",
// 			this:  MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: EmptyComparable[time.Time](),
// 			want:  EmptyComparable[time.Time](),
// 		},
// 		{
// 			name:  "Non-empty interval intersect with infinite interval is this interval",
// 			this:  MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: UnboundedComparable[time.Time](),
// 			want:  MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Non-empty interval intersect with itself is itself",
// 			this:  MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Non-empty interval intersect with non-overlapping interval is empty",
// 			this:  MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2004, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2006, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			want:  EmptyComparable[time.Time](),
// 		},
// 		{
// 			name:  "Non-empty interval intersect with touching interval is one element interval",
// 			this:  MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2005, 1, 5, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Non-empty interval intersect with touching interval is zero element interval (1)",
// 			this:  MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2005, 1, 5, 0, 0, 0, 0, time.UTC))),
// 			want:  EmptyComparable[time.Time](),
// 		},
// 		{
// 			name:  "Non-empty interval intersect with touching interval is zero element interval (2)",
// 			this:  MustComparable(Closed(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2005, 1, 5, 0, 0, 0, 0, time.UTC))),
// 			want:  EmptyComparable[time.Time](),
// 		},
// 		{
// 			name:  "Non-empty interval intersect with touching interval is zero element interval (3)",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2005, 1, 5, 0, 0, 0, 0, time.UTC))),
// 			want:  EmptyComparable[time.Time](),
// 		},
// 		{
// 			name:  "Infinite interval intersect with infinite interval is infinite",
// 			this:  UnboundedComparable[time.Time](),
// 			other: UnboundedComparable[time.Time](),
// 			want:  UnboundedComparable[time.Time](),
// 		},
// 		{
// 			name:  "Interval [1, 3] intersect with [2, 4] is [2, 3]",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval [1, 3] intersect with [2, 4) is [2, 3]",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval [1, 3] intersect with (2, 4) is (2, 3]",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval [1, 3] intersect with (2, 4] is (2, 3]",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval [1, 3) intersect with [2, 4] is [2, 3)",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval [1, 3) intersect with [2, 4) is [2, 3)",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval [1, 3) intersect with (2, 4) is (2, 3)",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval [1, 3) intersect with (2, 4] is (2, 3)",
// 			this:  MustComparable(Closed(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval (1, 3] intersect with [2, 4] is [2, 3]",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval (1, 3] intersect with [2, 4) is [2, 3]",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval (1, 3] intersect with (2, 4) is (2, 3]",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval (1, 3] intersect with (2, 4] is (2, 3]",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval (1, 3) intersect with [2, 4] is [2, 3)",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval (1, 3) intersect with [2, 4) is [2, 3)",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval (1, 3) intersect with (2, 4) is (2, 3)",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 		{
// 			name:  "Interval (1, 3) intersect with (2, 4] is (2, 3)",
// 			this:  MustComparable(Open(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Closed(time.Date(2004, 1, 4, 0, 0, 0, 0, time.UTC))),
// 			want:  MustComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC)), Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got := tt.this.Intersect(tt.other)
// 			if !reflect.DeepEqual(got, tt.want) {
// 				t.Errorf("Intersect() = %v, want %v", got, tt.want)
// 			}
// 		})
// 	}
// }

// func TestIntervalComparable_Overlaps(t *testing.T) {
// 	tests := []struct {
// 		name string // description of this test case
// 		// Named input parameters for target function.
// 		this  Interval[time.Time]
// 		other Interval[time.Time]
// 		want  bool
// 	}{
// 		// {
// 		// 	name:  "Empty interval overlaps with empty interval is false",
// 		// 	this:  Empty[int](),
// 		// 	other: Empty[int](),
// 		// 	want:  false,
// 		// },
// 		// {
// 		// 	name:  "Empty interval overlaps with non-empty interval is false",
// 		// 	this:  Empty[int](),
// 		// 	other: Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	want:  false,
// 		// },
// 		// {
// 		// 	name:  "Empty interval overlaps with infinite interval is false",
// 		// 	this:  Empty[int](),
// 		// 	other: Infinite[int](),
// 		// 	want:  false,
// 		// },
// 		// {
// 		// 	name:  "Non-empty interval overlaps with empty interval is false",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Empty[int](),
// 		// 	want:  false,
// 		// },
// 		// {
// 		// 	name:  "Non-empty interval overlaps with infinite interval is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Infinite[int](),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Non-empty interval overlaps with itself is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Non-empty interval overlaps with non-overlapping interval is false",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Closed(4), endpoint.Closed(6)),
// 		// 	want:  false,
// 		// },
// 		// {
// 		// 	name:  "Non-empty interval overlaps with touching interval is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Closed(3), endpoint.Closed(5)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Non-empty interval overlaps with touching interval is false (1)",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Open(3), endpoint.Closed(5)),
// 		// 	want:  false,
// 		// },
// 		// {
// 		// 	name:  "Non-empty interval overlaps with touching interval is false (2)",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Closed(3), endpoint.Closed(5)),
// 		// 	want:  false,
// 		// },
// 		// {
// 		// 	name:  "Non-empty interval overlaps with touching interval is false (3)",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Open(3), endpoint.Closed(5)),
// 		// 	want:  false,
// 		// },
// 		// {
// 		// 	name:  "Infinite interval overlaps with infinite interval is true",
// 		// 	this:  Infinite[int](),
// 		// 	other: Infinite[int](),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval [1, 3] overlaps with [2, 4] is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Closed(2), endpoint.Closed(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval [1, 3] overlaps with [2, 4) is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Closed(2), endpoint.Open(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval [1, 3] overlaps with (2, 4) is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Open(2), endpoint.Open(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval [1, 3] overlaps with (2, 4] is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Open(2), endpoint.Closed(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval [1, 3) overlaps with [2, 4] is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Closed(2), endpoint.Closed(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval [1, 3) overlaps with [2, 4) is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Closed(2), endpoint.Open(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval [1, 3) overlaps with (2, 4) is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Open(2), endpoint.Open(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval [1, 3) overlaps with (2, 4] is true",
// 		// 	this:  Must(endpoint.Closed(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Open(2), endpoint.Closed(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval (1, 3] overlaps with [2, 4] is true",
// 		// 	this:  Must(endpoint.Open(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Closed(2), endpoint.Closed(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval (1, 3] overlaps with [2, 4) is true",
// 		// 	this:  Must(endpoint.Open(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Closed(2), endpoint.Open(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval (1, 3] overlaps with (2, 4) is true",
// 		// 	this:  Must(endpoint.Open(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Open(2), endpoint.Open(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval (1, 3] overlaps with (2, 4] is true",
// 		// 	this:  Must(endpoint.Open(1), endpoint.Closed(3)),
// 		// 	other: Must(endpoint.Open(2), endpoint.Closed(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval (1, 3) overlaps with [2, 4] is true",
// 		// 	this:  Must(endpoint.Open(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Closed(2), endpoint.Closed(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval (1, 3) overlaps with [2, 4) is true",
// 		// 	this:  Must(endpoint.Open(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Closed(2), endpoint.Open(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval (1, 3) overlaps with (2, 4) is true",
// 		// 	this:  Must(endpoint.Open(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Open(2), endpoint.Open(4)),
// 		// 	want:  true,
// 		// },
// 		// {
// 		// 	name:  "Interval (1, 3) overlaps with (2, 4] is true",
// 		// 	this:  Must(endpoint.Open(1), endpoint.Open(3)),
// 		// 	other: Must(endpoint.Open(2), endpoint.Closed(4)),
// 		// 	want:  true,
// 		// },
// 		{
// 			name:  "Interval (-∞, 3) overlaps with (2, +∞) is true",
// 			this:  LeftUnboundedComparable(Open(time.Date(2003, 1, 1, 0, 0, 0, 0, time.UTC))),
// 			other: RightUnboundedComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC))),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval (-∞, 2) overlaps with (3, +∞) is false",
// 			this:  LeftUnboundedComparable(Open(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC))),
// 			other: RightUnboundedComparable(Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (-∞, 3] overlaps with [2, +∞) is true",
// 			this:  LeftUnboundedComparable(Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: RightUnboundedComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC))),
// 			want:  true,
// 		},
// 		{
// 			name:  "Interval (-∞, 2] overlaps with [3, +∞) is false",
// 			this:  LeftUnboundedComparable(Closed(time.Date(2002, 1, 2, 0, 0, 0, 0, time.UTC))),
// 			other: RightUnboundedComparable(Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (-∞, 3) overlaps with (3, +∞) is false",
// 			this:  LeftUnboundedComparable(Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: RightUnboundedComparable(Open(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want:  false,
// 		},
// 		{
// 			name:  "Interval (-∞, 3] overlaps with [3, +∞) is true",
// 			this:  LeftUnboundedComparable(Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			other: RightUnboundedComparable(Closed(time.Date(2003, 1, 3, 0, 0, 0, 0, time.UTC))),
// 			want:  true,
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
