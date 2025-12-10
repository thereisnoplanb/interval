package bound

type BoundType int

const Open BoundType = 1
const Closed BoundType = 2

type Bound[T any] struct {
	Value T
	Type  BoundType
}
