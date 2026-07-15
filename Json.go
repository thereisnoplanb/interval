package interval

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

func (this intervalOrdered[T]) MarshalJSON() ([]byte, error) {

	var builder strings.Builder

	if !this.isNotEmpty || this.from == nil || this.from.isOpen {
		builder.WriteByte('(')
	} else {
		builder.WriteByte('[')
	}

	if this.isNotEmpty {
		if this.from == nil {
			builder.WriteString("-inf")
		} else {
			raw, err := json.Marshal(this.from.value)
			if err != nil {
				return nil, err
			}
			builder.Write(raw)
		}

		builder.WriteByte(',')

		if this.to == nil {
			builder.WriteString("+inf")
		} else {
			raw, err := json.Marshal(this.to.value)
			if err != nil {
				return nil, err
			}
			builder.Write(raw)
		}
	}

	if !this.isNotEmpty || this.to == nil || this.to.isOpen {
		builder.WriteByte(')')
	} else {
		builder.WriteByte(']')
	}

	return json.Marshal(builder.String())
}

func (this *intervalOrdered[T]) UnmarshalJSON(data []byte) error {
	var interval string
	if err := json.Unmarshal(data, &interval); err != nil {
		return err
	}

	interval = strings.TrimSpace(interval)

	if len(interval) < 2 {
		return fmt.Errorf("invalid interval: %q", interval)
	}

	if interval == "()" {
		this.from = nil
		this.to = nil
		this.isNotEmpty = false
		return nil
	}

	leftBracket := interval[0]
	rightBracket := interval[len(interval)-1]

	if !strings.ContainsRune("([", rune(leftBracket)) ||
		!strings.ContainsRune(")]", rune(rightBracket)) {
		return fmt.Errorf("invalid interval brackets: %q", interval)
	}

	intervalBody := interval[1 : len(interval)-1]
	intervalParts := strings.Split(intervalBody, ",")
	if len(intervalParts) != 2 {
		return fmt.Errorf("invalid interval body: %q", interval)
	}

	fromStr := strings.TrimSpace(intervalParts[0])
	toStr := strings.TrimSpace(intervalParts[1])

	var from *endpoint[T]
	if fromStr != "-inf" {
		var value T
		if err := json.Unmarshal([]byte(fromStr), &value); err != nil {
			return fmt.Errorf("invalid from value: %w", err)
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
			return fmt.Errorf("invalid to value: %w", err)
		}
		to = &endpoint[T]{
			value:  value,
			isOpen: rightBracket == ')',
		}
	}

	if from != nil && to != nil {
		if from.value > to.value {
			return errors.New("from value is greater than to value")
		} else if from.value == to.value && (from.isOpen || to.isOpen) {
			return errors.New("improper interval type for equal endpoints")
		}
	}

	this.from = from
	this.to = to
	this.isNotEmpty = true

	return nil
}

func (this intervalComparable[T]) MarshalJSON() ([]byte, error) {

	var builder strings.Builder

	if !this.isNotEmpty || this.from == nil || this.from.isOpen {
		builder.WriteByte('(')
	} else {
		builder.WriteByte('[')
	}

	if this.isNotEmpty {
		if this.from == nil {
			builder.WriteString("-inf")
		} else {
			raw, err := json.Marshal(this.from.value)
			if err != nil {
				return nil, err
			}
			builder.Write(raw)
		}

		builder.WriteByte(',')

		if this.to == nil {
			builder.WriteString("+inf")
		} else {
			raw, err := json.Marshal(this.to.value)
			if err != nil {
				return nil, err
			}
			builder.Write(raw)
		}
	}

	if !this.isNotEmpty || this.to == nil || this.to.isOpen {
		builder.WriteByte(')')
	} else {
		builder.WriteByte(']')
	}

	return json.Marshal(builder.String())
}

func (this *intervalComparable[T]) UnmarshalJSON(data []byte) error {
	var interval string
	if err := json.Unmarshal(data, &interval); err != nil {
		return err
	}

	interval = strings.TrimSpace(interval)

	if len(interval) < 2 {
		return fmt.Errorf("invalid interval: %q", interval)
	}

	if interval == "()" {
		this.from = nil
		this.to = nil
		this.isNotEmpty = false
		return nil
	}

	leftBracket := interval[0]
	rightBracket := interval[len(interval)-1]

	if !strings.ContainsRune("([", rune(leftBracket)) ||
		!strings.ContainsRune(")]", rune(rightBracket)) {
		return fmt.Errorf("invalid interval brackets: %q", interval)
	}

	intervalBody := interval[1 : len(interval)-1]
	intervalParts := strings.Split(intervalBody, ",")
	if len(intervalParts) != 2 {
		return fmt.Errorf("invalid interval body: %q", interval)
	}

	fromStr := strings.TrimSpace(intervalParts[0])
	toStr := strings.TrimSpace(intervalParts[1])

	var from *endpoint[T]
	if fromStr != "-inf" {
		var value T
		if err := json.Unmarshal([]byte(fromStr), &value); err != nil {
			return fmt.Errorf("invalid from value: %w", err)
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
			return fmt.Errorf("invalid to value: %w", err)
		}
		to = &endpoint[T]{
			value:  value,
			isOpen: rightBracket == ')',
		}
	}

	if from != nil && to != nil {
		if from.value.Compare(to.value) > 0 {
			return errors.New("from value is greater than to value")
		} else if from.value.Compare(to.value) == 0 && (from.isOpen || to.isOpen) {
			return errors.New("improper interval type for equal endpoints")
		}
	}

	this.from = from
	this.to = to
	this.isNotEmpty = true

	return nil
}
