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
	"reflect"
	"testing"

	"github.com/jmespath-community/go-jmespath"
	"github.com/relychan/goutils"
)

func TestFieldMappingEntry_Type(t *testing.T) {
	entry := FieldMappingEntry{}
	if entry.Type() != FieldMappingTypeField {
		t.Errorf("expected type to be %s, got: %s", FieldMappingTypeField, entry.Type())
	}
}

func TestFieldMappingEntry_IsZero(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		entry := FieldMappingEntry{}
		if !entry.IsZero() {
			t.Error("expected IsZero to return true for zero value")
		}
	})

	t.Run("with path", func(t *testing.T) {
		path := jmespath.MustCompile("data.name")
		entry := FieldMappingEntry{Path: path}
		if entry.IsZero() {
			t.Error("expected IsZero to return false when path is set")
		}
	})

	t.Run("with default value", func(t *testing.T) {
		entry := FieldMappingEntry{Default: "default"}
		if entry.IsZero() {
			t.Error("expected IsZero to return false when default is set")
		}
	})
}

func TestFieldMappingEntry_Evaluate(t *testing.T) {
	t.Run("evaluate with path", func(t *testing.T) {
		path := jmespath.MustCompile("name")
		entry := FieldMappingEntry{Path: path}
		data := map[string]any{"name": "John"}

		result, err := entry.Evaluate(data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if result != "John" {
			t.Errorf("expected result to be 'John', got: %v", result)
		}
	})

	t.Run("evaluate with nested path", func(t *testing.T) {
		path := jmespath.MustCompile("user.name")
		entry := FieldMappingEntry{Path: path}
		data := map[string]any{
			"user": map[string]any{
				"name": "Jane",
			},
		}

		result, err := entry.Evaluate(data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if result != "Jane" {
			t.Errorf("expected result to be 'Jane', got: %v", result)
		}
	})

	t.Run("evaluate with array path", func(t *testing.T) {
		path := jmespath.MustCompile("users[*].name")
		entry := FieldMappingEntry{Path: path}
		data := map[string]any{
			"users": []map[string]any{
				{"name": "Alice"},
				{"name": "Bob"},
			},
		}

		result, err := entry.Evaluate(data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		expected := []any{"Alice", "Bob"}
		if !goutils.DeepEqual(result, expected, false) {
			t.Errorf("expected result to be %v, got: %v", expected, result)
		}
	})

	t.Run("evaluate with default when path not found", func(t *testing.T) {
		path := jmespath.MustCompile("nonexistent")
		entry := FieldMappingEntry{Path: path, Default: "default_value"}
		data := map[string]any{"name": "John"}

		result, err := entry.Evaluate(data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if result != "default_value" {
			t.Errorf("expected result to be 'default_value', got: %v", result)
		}
	})

	t.Run("evaluate with default when path is nil", func(t *testing.T) {
		entry := FieldMappingEntry{Default: "default_value"}
		data := map[string]any{"name": "John"}

		result, err := entry.Evaluate(data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if result != "default_value" {
			t.Errorf("expected result to be 'default_value', got: %v", result)
		}
	})
}

func TestFieldMappingObject_Type(t *testing.T) {
	obj := FieldMappingObject{}
	if obj.Type() != FieldMappingTypeObject {
		t.Errorf("expected type to be %s, got: %s", FieldMappingTypeObject, obj.Type())
	}
}

func TestFieldMappingObject_IsZero(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		obj := FieldMappingObject{}
		if !obj.IsZero() {
			t.Error("expected IsZero to return true for zero value")
		}
	})

	t.Run("with properties", func(t *testing.T) {
		path := jmespath.MustCompile("name")
		obj := FieldMappingObject{
			Properties: map[string]FieldMapping{
				"field": NewFieldMapping(&FieldMappingEntry{Path: path}),
			},
		}
		if obj.IsZero() {
			t.Error("expected IsZero to return false when properties are set")
		}
	})
}

func TestFieldMappingObject_Equal(t *testing.T) {
	t.Run("equal objects", func(t *testing.T) {
		path := jmespath.MustCompile("name")
		obj1 := FieldMappingObject{
			Properties: map[string]FieldMapping{
				"field": NewFieldMapping(&FieldMappingEntry{Path: path}),
			},
		}
		obj2 := FieldMappingObject{
			Properties: map[string]FieldMapping{
				"field": NewFieldMapping(&FieldMappingEntry{Path: path}),
			},
		}
		if !obj1.Equal(obj2) {
			t.Error("expected objects to be equal")
		}
	})

	t.Run("different properties", func(t *testing.T) {
		path1 := jmespath.MustCompile("name")
		path2 := jmespath.MustCompile("title")
		obj1 := FieldMappingObject{
			Properties: map[string]FieldMapping{
				"field": NewFieldMapping(&FieldMappingEntry{Path: path1}),
			},
		}
		obj2 := FieldMappingObject{
			Properties: map[string]FieldMapping{
				"field": NewFieldMapping(&FieldMappingEntry{Path: path2}),
			},
		}
		if obj1.Equal(obj2) {
			t.Error("expected objects to be different")
		}
	})
}

func TestFieldMappingObject_Evaluate(t *testing.T) {
	t.Run("evaluate simple object", func(t *testing.T) {
		namePath := jmespath.MustCompile("name")
		agePath := jmespath.MustCompile("age")
		obj := FieldMappingObject{
			Properties: map[string]FieldMapping{
				"userName": NewFieldMapping(&FieldMappingEntry{Path: namePath}),
				"userAge":  NewFieldMapping(&FieldMappingEntry{Path: agePath}),
			},
		}
		data := map[string]any{
			"name": "John",
			"age":  30,
		}

		result, err := obj.Evaluate(data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		resultMap, ok := result.(map[string]any)
		if !ok {
			t.Fatalf("expected result to be map[string]any, got: %T", result)
		}

		if resultMap["userName"] != "John" {
			t.Errorf("expected userName to be 'John', got: %v", resultMap["userName"])
		}

		if resultMap["userAge"] != 30 {
			t.Errorf("expected userAge to be 30, got: %v", resultMap["userAge"])
		}
	})

	t.Run("evaluate nested object", func(t *testing.T) {
		userNamePath := jmespath.MustCompile("user.name")
		userEmailPath := jmespath.MustCompile("user.email")
		innerObj := FieldMappingObject{
			Properties: map[string]FieldMapping{
				"name":  NewFieldMapping(&FieldMappingEntry{Path: userNamePath}),
				"email": NewFieldMapping(&FieldMappingEntry{Path: userEmailPath}),
			},
		}

		data := map[string]any{
			"user": map[string]any{
				"name":  "Jane",
				"email": "jane@example.com",
			},
		}

		result, err := innerObj.Evaluate(data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		resultMap, ok := result.(map[string]any)
		if !ok {
			t.Fatalf("expected result to be map[string]any, got: %T", result)
		}

		if resultMap["name"] != "Jane" {
			t.Errorf("expected name to be 'Jane', got: %v", resultMap["name"])
		}

		if resultMap["email"] != "jane@example.com" {
			t.Errorf("expected email to be 'jane@example.com', got: %v", resultMap["email"])
		}
	})

	t.Run("error with nil field mapping", func(t *testing.T) {
		obj := FieldMappingObject{
			Properties: map[string]FieldMapping{
				"field": {},
			},
		}
		data := map[string]any{"name": "John"}

		result, err := obj.Evaluate(data)
		if !errors.Is(err, ErrFieldMappingEntryRequired) {
			t.Fatalf("expected ErrFieldMappingEntryRequired, got: %v", err)
		}

		if result != nil {
			t.Errorf("expected result to be nil, got: %v", result)
		}
	})
}

func TestFieldMappingEntryString_Type(t *testing.T) {
	entry := FieldMappingEntryString{}
	if entry.Type() != FieldMappingTypeField {
		t.Errorf("expected type to be %s, got: %s", FieldMappingTypeField, entry.Type())
	}
}

func TestFieldMappingEntryString_IsZero(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		entry := FieldMappingEntryString{}
		if !entry.IsZero() {
			t.Error("expected IsZero to return true for zero value")
		}
	})

	t.Run("with path", func(t *testing.T) {
		path := jmespath.MustCompile("data.name")
		entry := FieldMappingEntryString{Path: path}
		if entry.IsZero() {
			t.Error("expected IsZero to return false when path is set")
		}
	})

	t.Run("with default", func(t *testing.T) {
		defaultVal := "default"
		entry := FieldMappingEntryString{Default: &defaultVal}
		if entry.IsZero() {
			t.Error("expected IsZero to return false when default is set")
		}
	})
}

func TestFieldMappingEntryString_EvaluateString(t *testing.T) {
	t.Run("evaluate with path", func(t *testing.T) {
		path := jmespath.MustCompile("name")
		entry := FieldMappingEntryString{Path: path}
		data := map[string]any{"name": "John"}

		result, err := entry.EvaluateString(data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if result == nil || *result != "John" {
			t.Errorf("expected result to be 'John', got: %v", result)
		}
	})

	t.Run("evaluate with default", func(t *testing.T) {
		path := jmespath.MustCompile("nonexistent")
		defaultVal := "default"
		entry := FieldMappingEntryString{Path: path, Default: &defaultVal}
		data := map[string]any{"name": "John"}

		result, err := entry.EvaluateString(data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if result == nil || *result != "default" {
			t.Errorf("expected result to be 'default', got: %v", result)
		}
	})

	t.Run("error with non-string value", func(t *testing.T) {
		path := jmespath.MustCompile("age")
		entry := FieldMappingEntryString{Path: path}
		data := map[string]any{"age": 30}

		_, err := entry.EvaluateString(data)
		if err == nil {
			t.Fatal("expected error for non-string value, got nil")
		}
	})
}

func TestFieldMapping_IsZero(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		fm := FieldMapping{}
		if !fm.IsZero() {
			t.Error("expected IsZero to return true for zero value")
		}
	})

	t.Run("non-zero value", func(t *testing.T) {
		path := jmespath.MustCompile("name")
		fm := NewFieldMapping(&FieldMappingEntry{Path: path})
		if fm.IsZero() {
			t.Error("expected IsZero to return false for non-zero value")
		}
	})
}

func TestFieldMappingEntry_Evaluate_DefaultIsNotAliased(t *testing.T) {
	entry := FieldMappingEntry{
		Path: jmespath.MustCompile("missing"),
		Default: map[string]any{
			"nested": map[string]any{"key": "orig"},
			"list":   []any{"a", map[string]any{"key": "orig"}},
			"typed":  []string{"orig"},
		},
	}

	first, err := entry.Evaluate(map[string]any{})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	firstMap := first.(map[string]any)
	firstMap["added"] = true
	firstMap["nested"].(map[string]any)["key"] = "mutated"
	firstMap["list"].([]any)[0] = "mutated"
	firstMap["list"].([]any)[1].(map[string]any)["key"] = "mutated"
	firstMap["typed"].([]string)[0] = "mutated"

	second, err := entry.Evaluate(map[string]any{})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	expected := map[string]any{
		"nested": map[string]any{"key": "orig"},
		"list":   []any{"a", map[string]any{"key": "orig"}},
		"typed":  []string{"orig"},
	}

	if !reflect.DeepEqual(expected, second) {
		t.Errorf("default was mutated through a previous result: %v", second)
	}
}

func TestFieldMappingEntryString_EvaluateString_DefaultIsNotAliased(t *testing.T) {
	defaultValue := "orig"
	entry := FieldMappingEntryString{Default: &defaultValue}

	first, err := entry.EvaluateString(nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	*first = "mutated"

	second, err := entry.EvaluateString(nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if *second != "orig" || defaultValue != "orig" {
		t.Errorf("default was mutated through a previous result: %s", *second)
	}
}
