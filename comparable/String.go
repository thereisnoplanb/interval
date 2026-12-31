package interval

import (
	"fmt"
	"strings"
)

// Returns a string representation of the interval.
// If the interval is empty, returns "∅". Otherwise, returns a string in the form of "(left, right)",
// where left and right are the lower and upper endpoints of the interval, respectively.
// If left is nil, it is represented as "-∞".
// If right is nil, it is represented as "+∞".
// The brackets around left and right indicate whether the endpoints are excluded or included: "(" for excluded and "[" for included.
func (this Interval[T]) String() string {
	if !this.isNotEmpty {
		return "∅"
	}

	var builder strings.Builder

	if this.from == nil {
		builder.WriteString("(-∞, ")
	} else {
		if this.from.isOpen {
			builder.WriteByte('(')
		} else {
			builder.WriteByte('[')
		}
		fmt.Fprintf(&builder, "%v, ", this.from.value)
	}

	if this.to == nil {
		builder.WriteString("+∞)")
	} else {
		fmt.Fprintf(&builder, "%v", this.to.value)
		if this.to.isOpen {
			builder.WriteByte(')')
		} else {
			builder.WriteByte(']')
		}
	}

	return builder.String()
}
