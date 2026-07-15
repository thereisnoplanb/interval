package interval

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

func Parse[T cmp.Ordered](value string) (Interval[T], error) {

	value = strings.TrimSpace(value)

	if len(value) < 2 {
		return nil, fmt.Errorf("invalid interval: %q", value)
	}

	if value == "()" || value == "∅" {
		return Empty[T](), nil
	}

	leftBracket := value[0]
	rightBracket := value[len(value)-1]

	if !strings.ContainsRune("([", rune(leftBracket)) ||
		!strings.ContainsRune(")]", rune(rightBracket)) {
		return nil, fmt.Errorf("invalid interval brackets: %q", value)
	}

	intervalBody := value[1 : len(value)-1]
	intervalParts := strings.Split(intervalBody, ",")
	if len(intervalParts) != 2 {
		return nil, fmt.Errorf("invalid interval body: %q", value)
	}

	fromStr := strings.TrimSpace(intervalParts[0])
	toStr := strings.TrimSpace(intervalParts[1])

	var from *endpoint[T]
	if fromStr != "-inf" && fromStr != "-∞" {
		var value T
		if err := json.Unmarshal([]byte(fromStr), &value); err != nil {
			return nil, fmt.Errorf("invalid from value: %w", err)
		}
		from = &endpoint[T]{
			value:  value,
			isOpen: leftBracket == '(',
		}
	}

	var to *endpoint[T]
	if toStr != "+inf" && toStr != "+∞" {
		var value T
		if err := json.Unmarshal([]byte(toStr), &value); err != nil {
			return nil, fmt.Errorf("invalid to value: %w", err)
		}
		to = &endpoint[T]{
			value:  value,
			isOpen: rightBracket == ')',
		}
	}

	if from != nil && to != nil {
		if from.value > to.value {
			return nil, errors.New("from value is greater than to value")
		} else if from.value == to.value && (from.isOpen || to.isOpen) {
			return nil, errors.New("improper interval type for equal endpoints")
		}
	}

	return intervalOrdered[T]{
		from:       from,
		to:         to,
		isNotEmpty: false,
	}, nil
}

func MustParse[T cmp.Ordered](str string) Interval[T] {
	interval, err := Parse[T](str)
	if err != nil {
		panic(err)
	}
	return interval
}

func ParseComparable[T comparable[T]](str string) (interval Interval[T], err error) {

	if len(str) < 2 {
		return nil, fmt.Errorf("invalid interval: %q", str)
	}

	if str == "()" || str == "∅" {
		return EmptyComparable[T](), nil
	}

	leftBracket := str[0]
	rightBracket := str[len(str)-1]

	if !strings.ContainsRune("([", rune(leftBracket)) ||
		!strings.ContainsRune(")]", rune(rightBracket)) {
		return nil, fmt.Errorf("invalid interval brackets: %q", str)
	}

	intervalBody := str[1 : len(str)-1]
	intervalParts := strings.Split(intervalBody, ",")
	if len(intervalParts) != 2 {
		return nil, fmt.Errorf("invalid interval body: %q", str)
	}

	fromStr := strings.TrimSpace(intervalParts[0])
	toStr := strings.TrimSpace(intervalParts[1])

	var from *endpoint[T]
	if fromStr != "-inf" {
		var value T
		if err := json.Unmarshal([]byte(fromStr), &value); err != nil {
			return nil, fmt.Errorf("invalid from value: %w", err)
		}
		from = &endpoint[T]{
			value:  value,
			isOpen: leftBracket == '(',
		}
	}

	var to *endpoint[T]
	if toStr != "+inf" {
		var value T
		if err := json.Unmarshal([]byte(toStr), &value); err != nil {
			return nil, fmt.Errorf("invalid to value: %w", err)
		}
		to = &endpoint[T]{
			value:  value,
			isOpen: rightBracket == ')',
		}
	}

	if from != nil && to != nil {
		if from.value.Compare(to.value) > 0 {
			return nil, errors.New("from value is greater than to value")
		} else if from.value.Compare(to.value) == 0 && (from.isOpen || to.isOpen) {
			return nil, errors.New("improper interval type for equal endpoints")
		}
	}

	return intervalComparable[T]{
		from:       from,
		to:         to,
		isNotEmpty: false,
	}, nil
}

func MustParseComparable[T comparable[T]](str string) Interval[T] {
	interval, err := ParseComparable[T](str)
	if err != nil {
		panic(err)
	}
	return interval
}
