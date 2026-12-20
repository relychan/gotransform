// Copyright 2026 RelyChan Pte. Ltd
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package jmes

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/jmespath-community/go-jmespath"
	"github.com/relychan/goutils"
)

// FieldMappingType represents a field mapping type enum.
type FieldMappingType string

const (
	// FieldMappingTypeField maps a single value, looked up with a JMESPath expression or taken from a default.
	FieldMappingTypeField FieldMappingType = "field"
	// FieldMappingTypeObject maps an object whose properties are field mappings themselves.
	FieldMappingTypeObject FieldMappingType = "object"
)

var (
	// ErrFieldMappingTypeRequired occurs when a field mapping config has no type.
	ErrFieldMappingTypeRequired = errors.New("field mapping type is required")
	// ErrUnsupportedFieldMappingType occurs when the type of a field mapping config is not supported.
	ErrUnsupportedFieldMappingType = errors.New("unsupported field mapping type")
	// ErrFieldMappingEntryMalformed occurs when the value found for a string field mapping is not a string.
	ErrFieldMappingEntryMalformed = errors.New("field mapping entry is malformed")
	// ErrFieldMappingEntryRequired occurs when a field mapping has neither a path nor a default value,
	// or when a property of an object mapping is empty.
	ErrFieldMappingEntryRequired = errors.New("field mapping entry must not be empty")
	// ErrFieldMappingObjectRequired occurs when an object mapping config has no properties.
	ErrFieldMappingObjectRequired = errors.New("field mapping object must not be null")
	// ErrInvalidJMESPath occurs when the path of a field mapping is not a valid JMESPath expression.
	ErrInvalidJMESPath = errors.New("invalid JMESPath expression")
)

// FieldMappingInterface abstracts a field mapping interface.
type FieldMappingInterface interface {
	goutils.IsZeroer

	Type() FieldMappingType
	Evaluate(data any) (any, error)
}

// FieldMapping is a wrapper of a field mapping interface to evaluate data.
type FieldMapping struct {
	FieldMappingInterface
}

// NewFieldMapping creates a new field mapping instance.
func NewFieldMapping(inner FieldMappingInterface) FieldMapping {
	return FieldMapping{FieldMappingInterface: inner}
}

// Interface returns the inner field mapping interface.
func (fm FieldMapping) Interface() FieldMappingInterface { //nolint:ireturn
	return fm.FieldMappingInterface
}

// IsZero checks if the field mapping is empty or zero-valued.
func (fm FieldMapping) IsZero() bool {
	return fm.FieldMappingInterface == nil || fm.FieldMappingInterface.IsZero()
}

// FieldMappingEntry is the entry to lookup field values with the specified JMES path.
type FieldMappingEntry struct {
	// Path is a JMESPath expression to find a value in the input data.
	Path jmespath.JMESPath
	// Default value to be used when no value is found when looking up the value using the path.
	Default any
}

var _ FieldMappingInterface = (*FieldMappingEntry)(nil)

// Type returns type of the field mapping entry.
func (FieldMappingEntry) Type() FieldMappingType {
	return FieldMappingTypeField
}

// IsZero checks if the field mapping entry is empty (zero-valued).
func (fm FieldMappingEntry) IsZero() bool {
	return fm.Path == nil && fm.Default == nil
}

// Evaluate validates and transforms data with the specified JMES path.
func (fm FieldMappingEntry) Evaluate(data any) (any, error) {
	if fm.Path != nil {
		result, err := fm.Path.Search(data)
		if err != nil {
			return nil, fmt.Errorf("failed to evaluate mapping entry: %w", err)
		}

		if result != nil {
			return result, nil
		}
	}

	// Copy so that callers mutating the result cannot change the default of later evaluations.
	return goutils.Clone(fm.Default), nil
}

// FieldMappingObject is the entry to lookup object values with the specified JMES path.
type FieldMappingObject struct {
	Properties map[string]FieldMapping `json:"properties" yaml:"properties"`
}

var _ FieldMappingInterface = (*FieldMappingObject)(nil)

// Type returns type of the field mapping entry.
func (FieldMappingObject) Type() FieldMappingType {
	return FieldMappingTypeObject
}

// IsZero checks if the field mapping object is empty.
func (fm FieldMappingObject) IsZero() bool {
	return len(fm.Properties) == 0
}

// Equal checks if this instance equals the target value.
func (fm FieldMappingObject) Equal(target FieldMappingObject) bool {
	return goutils.EqualMap(fm.Properties, target.Properties, false)
}

// Evaluate validates and transforms data with the specified JMES path.
func (fm FieldMappingObject) Evaluate(data any) (any, error) {
	result := make(map[string]any)

	for key, field := range fm.Properties {
		if field.FieldMappingInterface == nil {
			return nil, fmt.Errorf("%s: %w", key, ErrFieldMappingEntryRequired)
		}

		value, err := field.Evaluate(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}

		result[key] = value
	}

	return result, nil
}

// FieldMappingEntryString is the entry to lookup string values with the specified JMES path.
type FieldMappingEntryString struct {
	// Path is a JMESPath expression to find a value in the input data.
	Path jmespath.JMESPath
	// Default value to be used when no value is found when looking up the value using the path.
	Default *string
}

var _ FieldMappingInterface = (*FieldMappingEntryString)(nil)

// Type returns type of the field mapping entry string.
func (FieldMappingEntryString) Type() FieldMappingType {
	return FieldMappingTypeField
}

// IsZero checks if the field mapping entry string is empty or zero-valued.
func (fm FieldMappingEntryString) IsZero() bool {
	return fm.Path == nil && fm.Default == nil
}

// Evaluate validates and transforms data with the specified JMES path, returning any value.
func (fm FieldMappingEntryString) Evaluate(data any) (any, error) {
	return fm.EvaluateString(data)
}

// EvaluateString validates and transforms data with the specified JMES path, returning string value explicitly.
func (fm FieldMappingEntryString) EvaluateString(data any) (*string, error) {
	if fm.Path != nil {
		result, err := fm.evaluateStringFromPath(data)
		if err != nil {
			return nil, err
		}

		if result != nil {
			return result, nil
		}
	}

	if fm.Default != nil {
		// Return a new pointer so that callers cannot overwrite the default.
		value := *fm.Default

		return &value, nil
	}

	return nil, nil
}

func (fm FieldMappingEntryString) evaluateStringFromPath(data any) (*string, error) {
	var result any

	if fm.Path != nil {
		var err error

		result, err = fm.Path.Search(data)
		if err != nil {
			return nil, fmt.Errorf("failed to evaluate mapping entry string: %w", err)
		}
	} else {
		result = data
	}

	if result == nil {
		return nil, nil
	}

	if str, ok := result.(string); ok {
		return &str, nil
	}

	return nil, fmt.Errorf(
		"%w, expected a string, got %s",
		ErrFieldMappingEntryMalformed,
		reflect.TypeOf(result),
	)
}
