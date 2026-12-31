# interval

A Go library for working with mathematical intervals over ordered and comparable types.

## Features

- Bounded and unbounded intervals (left, right, or fully unbounded)
- Open, closed, and half-open endpoints
- Empty and singleton (degenerate) intervals
- Full set of interval operations: `Contains`, `Equal`, `Overlaps`, `Intersect`, `Union`, `Subtract`, `Merge`
- String representation and parsing
- JSON serialization / deserialization
- Two flavors: built-in ordered types (`cmp.Ordered`) and custom comparable types

## Installation

```sh
go get github.com/thereisnoplanb/interval
```

## Concepts

### Endpoint types

An endpoint is either **open** (excludes the boundary value) or **closed** (includes it).

| Constructor     | Notation | Meaning                    |
|-----------------|----------|----------------------------|
| `Open(value)`   | `(`/`)`  | Boundary value is excluded |
| `Closed(value)` | `[`/`]`  | Boundary value is included |

### Interval types

| String form | Meaning                                |
|-------------|----------------------------------------|
| `∅` / `()`  | Empty interval                         |
| `[a, b]`    | Closed — includes both endpoints       |
| `(a, b)`    | Open — excludes both endpoints         |
| `[a, b)`    | Half-open — includes `a`, excludes `b` |
| `(a, b]`    | Half-open — excludes `a`, includes `b` |
| `(-∞, b)`   | Left-unbounded, excludes `b`           |
| `(-∞, b]`   | Left-unbounded, includes `b`           |
| `(a, +∞)`   | Right-unbounded, excludes `a`          |
| `[a, +∞)`   | Right-unbounded, includes `a`          |
| `(-∞, +∞)`  | Unbounded — all values                 |

## Usage

### Constructors for `cmp.Ordered` types

These work with any type satisfying `cmp.Ordered` (`int`, `float64`, `string`, …).

```go
import "github.com/thereisnoplanb/interval"

// Bounded interval [1, 5)
i, err := interval.New(interval.Closed(1), interval.Open(5))

// Bounded interval — panics on invalid input
i := interval.Must(interval.Closed(1), interval.Open(5))

// Singleton [3, 3], degenerated interval containing a single value
i := interval.Singleton(3)

// Left-unbounded, right closed (-∞, 10]
i := interval.LeftUnbounded(interval.Closed(10))

// Right-unbounded, left open (-10, +∞)
i := interval.RightUnbounded(interval.Open(-10))

// Unbounded (-∞, +∞)
i := interval.Unbounded[int]()

// Empty ∅
i := interval.Empty[int]()
```

### Constructors for custom comparable types

These work with any type implementing the `comparable[T]` interface, including `time.Time`:

```go
type comparable[T any] interface {
	Compare(other T) int
}
```

Then use the `*Comparable` variants:

```go
import "github.com/thereisnoplanb/interval"

// Bounded interval [a, b)
i, err := interval.NewComparable(interval.Closed(a), interval.Open(b))

// Bounded interval — panics on invalid input
i := interval.MustComparable(interval.Closed(a), interval.Open(b))

// Singleton [a, a], degenerated interval containing a single value
i := interval.SingletonComparable(a)

// Left-unbounded, right closed (-∞, a]
i := interval.LeftUnboundedComparable(interval.Closed(a))

// Right-unbounded, left open (b, +∞)
i := interval.RightUnboundedComparable(interval.Open(b))

// Unbounded (-∞, +∞)
i := interval.UnboundedComparable[ComparableType]()

// Empty ∅
i := interval.EmptyComparable[ComparableType]()
```

### Operations

All operations are available through the `Interval[T]` interface.

#### `Contains`

Returns `true` if the value is inside the interval.

```go
i := interval.Must(interval.Closed(1), interval.Open(5))
i.Contains(3)  // true
i.Contains(5)  // false — endpoint is open
i.Contains(1)  // true  — endpoint is closed
```

#### `Equal`

Returns `true` if two intervals have exactly the same endpoints and openness.

```go
a := interval.Must(interval.Closed(1), interval.Open(5))
b := interval.Must(interval.Closed(1), interval.Open(5))
a.Equal(b)  // true
```

#### `Overlaps`

Returns `true` if the intervals share at least one common point.

```go
a := interval.Must(interval.Closed(1), interval.Open(5))
b := interval.Must(interval.Closed(3), interval.Closed(8))
a.Overlaps(b)  // true
```

#### `Intersect`

Returns the intersection of two intervals, or an empty interval if they do not overlap.

```go
a := interval.Must(interval.Closed(1), interval.Open(5))
b := interval.Must(interval.Closed(3), interval.Closed(8))
c := a.Intersect(b)  // [3, 5)
```

#### `Union`

Returns a slice of intervals representing the union. If the intervals overlap, the result contains a single merged interval; otherwise it contains both original intervals.

```go
a := interval.Must(interval.Closed(1), interval.Open(5))
b := interval.Must(interval.Closed(3), interval.Closed(8))
u := a.Union(b)  // [ [1, 8] ]

a := interval.Must(interval.Closed(1), interval.Open(3))
b := interval.Must(interval.Closed(5), interval.Closed(8))
u := a.Union(b)  // [ [1, 3), [5, 8] ]
```

#### `Subtract`

Returns the set difference `this \ other` — the parts of `this` that are not covered by `other`. The result is a slice that can contain zero, one, or two intervals depending on the relationship between the two intervals.

| Relationship                 | Result                    |
|------------------------------|---------------------------|
| No overlap                   | `[this]`                  |
| `other` covers all of `this` | `[]` (empty slice)        |
| `other` overlaps left side   | `[right remainder]`       |
| `other` overlaps right side  | `[left remainder]`        |
| `other` is in the middle     | `[left part, right part]` |

```go
a := interval.Must(interval.Closed(1), interval.Closed(10))
b := interval.Must(interval.Closed(3), interval.Closed(7))

// other is in the middle → two intervals
parts := a.Subtract(b)  // [ [1, 3), (7, 10] ]

// no overlap
c := interval.Must(interval.Closed(20), interval.Closed(30))
parts = a.Subtract(c)   // [ [1, 10] ]

// other covers all of a → empty slice
d := interval.Must(interval.Closed(0), interval.Closed(100))
parts = a.Subtract(d)   // []
```

#### `Merge`

Merges two overlapping intervals into one and returns `true`. If they do not overlap, returns an empty interval and `false`.

```go
a := interval.Must(interval.Closed(1), interval.Open(5))
b := interval.Must(interval.Closed(3), interval.Closed(8))
merged, ok := a.Merge(b)  // [1, 8], true

a := interval.Must(interval.Closed(1), interval.Open(3))
b := interval.Must(interval.Closed(5), interval.Closed(8))
merged, ok := a.Merge(b)  // ∅, false
```

#### `String`

Returns a human-readable representation of the interval.

```go
interval.Must(interval.Closed(1), interval.Open(5)).String()  // "[1, 5)"
interval.Empty[int]().String()                                 // "∅"
interval.Unbounded[int]().String()                             // "(-∞, +∞)"
interval.LeftUnbounded(interval.Closed(10)).String()           // "(-∞, 10]"
```

### Parsing

Parse a string into an interval (uses JSON unmarshalling for endpoint values):

```go
// Parse returns an error on invalid input
i, err := interval.Parse[int]("[1,5)")

// MustParse panics on invalid input
i := interval.MustParse[int]("[1,5)")
```

Supported string formats:

| Input                      | Result                  |
|----------------------------|-------------------------|
| `()`                       | Empty interval ∅        |
| `∅`                        | Empty interval ∅        |
| `[1,5]`                    | Closed [1, 5]           |
| `(1,5)`                    | Open (1, 5)             |
| `[1,5)`                    | Half-open [1, 5)        |
| `(1,5]`                    | Half-open (1, 5]        |
| `(-inf,5)`<sup>1</sup>     | Left-unbounded (-∞, 5)  |
| `(-inf,5]`<sup>1</sup>     | Left-unbounded (-∞, 5]  |
| `(1,+inf)`<sup>1</sup>     | Right-unbounded (1, +∞) |
| `[1,+inf)`<sup>1</sup>     | Right-unbounded [1, +∞) |

<sup>1</sup> Instead of `-inf` and `+inf`, you can also use `-∞` and `+∞` respectively.

### JSON serialization

`intervalOrdered[T]` implements `json.Marshaler` and `json.Unmarshaler`, so intervals can be directly used in JSON structures:

```go
type Schedule struct {
    Hours interval.Interval[int] `json:"hours"`
}
```

JSON representation follows the same bracket notation as the string format, e.g. `"[9,17)"`.

## `Interval[T]` interface

```go
type Interval[T any] interface {
    Contains(value T) bool
    Equal(other Interval[T]) bool
    Overlaps(other Interval[T]) bool
    Intersect(other Interval[T]) Interval[T]
    Union(other Interval[T]) []Interval[T]
    Subtract(other Interval[T]) []Interval[T]
    Merge(other Interval[T]) (Interval[T], bool)
    String() string
    From() *endpoint[T]
    To() *endpoint[T]
    IsNotEmpty() bool
}
```

## License

See [LICENSE](LICENSE).
