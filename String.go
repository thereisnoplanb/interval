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
func (this intervalOrdered[T]) String() string {

	if !this.isNotEmpty {
		return "∅"
	}

	var b strings.Builder

	if this.from == nil {
		b.WriteString("(-∞, ")
	} else {
		if this.from.isOpen {
			b.WriteByte('(')
		} else {
			b.WriteByte('[')
		}
		fmt.Fprintf(&b, "%v, ", this.from.value)
	}

	if this.to == nil {
		b.WriteString("+∞)")
	} else {
		fmt.Fprintf(&b, "%v", this.to.value)
		if this.to.isOpen {
			b.WriteByte(')')
		} else {
			b.WriteByte(']')
		}
	}

	return b.String()
}

// Returns a string representation of the interval.
// If the interval is empty, returns "∅". Otherwise, returns a string in the form of "(left, right)",
// where left and right are the lower and upper endpoints of the interval, respectively.
// If left is nil, it is represented as "-∞".
// If right is nil, it is represented as "+∞".
// The brackets around left and right indicate whether the endpoints are excluded or included: "(" for excluded and "[" for included.
func (this intervalComparable[T]) String() string {

	if !this.isNotEmpty {
		return "∅"
	}

	var b strings.Builder

	if this.from == nil {
		b.WriteString("(-∞, ")
	} else {
		if this.from.isOpen {
			b.WriteByte('(')
		} else {
			b.WriteByte('[')
		}
		fmt.Fprintf(&b, "%v, ", this.from.value)
	}

	if this.to == nil {
		b.WriteString("+∞)")
	} else {
		fmt.Fprintf(&b, "%v", this.to.value)
		if this.to.isOpen {
			b.WriteByte(')')
		} else {
			b.WriteByte(']')
		}
	}

	return b.String()
}
