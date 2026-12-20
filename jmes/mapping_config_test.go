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
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/hasura/goenvconf"
	"github.com/pb33f/go-yaml"
	"github.com/relychan/gotransform/transformtypes"
)

func TestFieldMappingEntryConfig_Type(t *testing.T) {
	config := FieldMappingEntryConfig{}
	if config.Type() != FieldMappingTypeField {
		t.Errorf("expected type to be %s, got: %s", FieldMappingTypeField, config.Type())
	}
}

func TestFieldMappingEntryConfig_IsZero(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		config := FieldMappingEntryConfig{}
		if !config.IsZero() {
			t.Error("expected IsZero to return true for zero value")
		}
	})

	t.Run("with path", func(t *testing.T) {
		path := "name"
		config := FieldMappingEntryConfig{Path: &path}
		if config.IsZero() {
			t.Error("expected IsZero to return false when path is set")
		}
	})

	t.Run("with default", func(t *testing.T) {
		defaultVal := goenvconf.NewEnvAny("", "test")
		config := FieldMappingEntryConfig{Default: &defaultVal}
		if config.IsZero() {
			t.Error("expected IsZero to return false when default is set")
		}
	})
}

func TestFieldMappingEntryConfig_Equal(t *testing.T) {
	t.Run("equal configs", func(t *testing.T) {
		path := "name"
		defaultVal := goenvconf.NewEnvAny("", "test")
		config1 := FieldMappingEntryConfig{Path: &path, Default: &defaultVal}
		config2 := FieldMappingEntryConfig{Path: &path, Default: &defaultVal}
		if !config1.Equal(config2) {
			t.Error("expected configs to be equal")
		}
	})

	t.Run("different paths", func(t *testing.T) {
		path1 := "name"
		path2 := "title"
		config1 := FieldMappingEntryConfig{Path: &path1}
		config2 := FieldMappingEntryConfig{Path: &path2}
		if config1.Equal(config2) {
			t.Error("expected configs to be different")
		}
	})
}

func TestFieldMappingEntryConfig_EvaluateEntry(t *testing.T) {
	t.Run("evaluate with path", func(t *testing.T) {
		path := "name"
		config := FieldMappingEntryConfig{Path: &path}

		entry, err := config.EvaluateEntryEnv()
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if entry.Path == nil {
			t.Fatal("expected compiled path, got nil")
		}

		result, err := entry.Path.Search(map[string]any{"name": "x"})
		if err != nil {
			t.Fatalf("expected compiled path to evaluate without error, got: %v", err)
		}

		if result != "x" {
			t.Errorf("expected compiled path to return 'x', got: %v", result)
		}
	})

	t.Run("evaluate with default", func(t *testing.T) {
		path := "name"
		defaultVal := goenvconf.NewEnvAny("", "default")
		config := FieldMappingEntryConfig{Path: &path, Default: &defaultVal}

		entry, err := config.EvaluateEntryEnv()
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if entry.Default != "default" {
			t.Errorf("expected default to be 'default', got: %v", entry.Default)
		}
	})

	t.Run("error with empty config", func(t *testing.T) {
		config := FieldMappingEntryConfig{}

		_, err := config.EvaluateEntryEnv()
		if err == nil {
			t.Fatal("expected error for empty config, got nil")
		}

		if err != ErrFieldMappingEntryRequired {
			t.Errorf("expected error to be ErrFieldMappingEntryRequired, got: %v", err)
		}
	})
}

func TestFieldMappingObjectConfig_Type(t *testing.T) {
	config := FieldMappingObjectConfig{}
	if config.Type() != FieldMappingTypeObject {
		t.Errorf("expected type to be %s, got: %s", FieldMappingTypeObject, config.Type())
	}
}

func TestFieldMappingObjectConfig_IsZero(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		config := FieldMappingObjectConfig{}
		if !config.IsZero() {
			t.Error("expected IsZero to return true for zero value")
		}
	})

	t.Run("with properties", func(t *testing.T) {
		path := "name"
		config := FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{
				"field": NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &path}),
			},
		}
		if config.IsZero() {
			t.Error("expected IsZero to return false when properties are set")
		}
	})
}

func TestFieldMappingObjectConfig_Equal(t *testing.T) {
	t.Run("equal configs", func(t *testing.T) {
		path := "name"
		config1 := FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{
				"field": NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &path}),
			},
		}
		config2 := FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{
				"field": NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &path}),
			},
		}
		if !config1.Equal(config2) {
			t.Error("expected configs to be equal")
		}
	})

	t.Run("different properties", func(t *testing.T) {
		path1 := "name"
		path2 := "title"
		config1 := FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{
				"field": NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &path1}),
			},
		}
		config2 := FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{
				"field": NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &path2}),
			},
		}
		if config1.Equal(config2) {
			t.Error("expected configs to be different")
		}
	})
}

func TestFieldMappingObjectConfig_Evaluate(t *testing.T) {
	t.Run("evaluate simple object", func(t *testing.T) {
		namePath := "name"
		agePath := "age"
		config := FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{
				"userName": NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &namePath}),
				"userAge":  NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &agePath}),
			},
		}

		mapping, err := config.EvaluateEnv()
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if mapping.IsZero() {
			t.Error("expected mapping to be non-zero")
		}

		obj, ok := mapping.FieldMappingInterface.(FieldMappingObject)
		if !ok {
			t.Fatalf("expected mapping to be FieldMappingObject, got: %T", mapping.FieldMappingInterface)
		}

		if len(obj.Properties) != 2 {
			t.Errorf("expected 2 properties, got: %d", len(obj.Properties))
		}
	})

	t.Run("error with nil config", func(t *testing.T) {
		config := FieldMappingObjectConfig{}

		_, err := config.EvaluateEnv()
		if err == nil {
			t.Fatal("expected error for nil config, got nil")
		}

		if err != ErrFieldMappingObjectRequired {
			t.Errorf("expected error to be ErrFieldMappingObjectRequired, got: %v", err)
		}
	})

	t.Run("error with nil field mapping", func(t *testing.T) {
		config := FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{
				"field": {},
			},
		}

		_, err := config.EvaluateEnv()
		if err == nil {
			t.Fatal("expected error for nil field mapping, got nil")
		}
	})
}

func TestFieldMappingEntryStringConfig_Type(t *testing.T) {
	config := FieldMappingEntryStringConfig{}
	if config.Type() != FieldMappingTypeField {
		t.Errorf("expected type to be %s, got: %s", FieldMappingTypeField, config.Type())
	}
}

func TestFieldMappingEntryStringConfig_IsZero(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		config := FieldMappingEntryStringConfig{}
		if !config.IsZero() {
			t.Error("expected IsZero to return true for zero value")
		}
	})

	t.Run("with path", func(t *testing.T) {
		path := "name"
		config := FieldMappingEntryStringConfig{Path: &path}
		if config.IsZero() {
			t.Error("expected IsZero to return false when path is set")
		}
	})
}

func TestFieldMappingEntryStringConfig_EvaluateString(t *testing.T) {
	t.Run("evaluate with path", func(t *testing.T) {
		path := "name"
		config := FieldMappingEntryStringConfig{Path: &path}

		entry, err := config.EvaluateString(goenvconf.GetOSEnv)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if entry.Path == nil {
			t.Fatalf("expected path to be compiled for %q, got: %v", path, entry.Path)
		}

		result, err := entry.Path.Search(map[string]any{
			"name": "alice",
		})
		if err != nil {
			t.Fatalf("expected compiled path search to succeed, got: %v", err)
		}

		if result != "alice" {
			t.Errorf("expected compiled path to select %q, got: %v", "alice", result)
		}
	})

	t.Run("evaluate with default", func(t *testing.T) {
		path := "name"
		defaultVal := goenvconf.NewEnvString("", "default")
		config := FieldMappingEntryStringConfig{Path: &path, Default: &defaultVal}

		entry, err := config.EvaluateString(goenvconf.GetOSEnv)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if entry.Default == nil || *entry.Default != "default" {
			t.Errorf("expected default to be 'default', got: %v", entry.Default)
		}
	})

	t.Run("error with empty config", func(t *testing.T) {
		config := FieldMappingEntryStringConfig{}

		_, err := config.EvaluateString(goenvconf.GetOSEnv)
		if err == nil {
			t.Fatal("expected error for empty config, got nil")
		}

		if err != ErrFieldMappingEntryRequired {
			t.Errorf("expected error to be ErrFieldMappingEntryRequired, got: %v", err)
		}
	})
}

func TestFieldMappingConfig_UnmarshalJSON(t *testing.T) {
	t.Run("unmarshal field type", func(t *testing.T) {
		jsonData := `{"type": "field", "path": "name"}`

		var config FieldMappingConfig
		err := json.Unmarshal([]byte(jsonData), &config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if config.Type() != FieldMappingTypeField {
			t.Errorf("expected type to be %s, got: %s", FieldMappingTypeField, config.Type())
		}

		entry, ok := config.FieldMappingConfigInterface.(*FieldMappingEntryConfig)
		if !ok {
			t.Fatalf("expected config to be FieldMappingEntryConfig, got: %T", config.FieldMappingConfigInterface)
		}

		if entry.Path == nil || *entry.Path != "name" {
			t.Errorf("expected path to be 'name', got: %v", entry.Path)
		}
	})

	t.Run("unmarshal object type", func(t *testing.T) {
		jsonData := `{"type": "object", "properties": {"field": {"type": "field", "path": "name"}}}`

		var config FieldMappingConfig
		err := json.Unmarshal([]byte(jsonData), &config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if config.Type() != FieldMappingTypeObject {
			t.Errorf("expected type to be %s, got: %s", FieldMappingTypeObject, config.Type())
		}
	})

	t.Run("error with unsupported type", func(t *testing.T) {
		jsonData := `{"type": "unsupported"}`

		var config FieldMappingConfig
		err := json.Unmarshal([]byte(jsonData), &config)
		if err == nil {
			t.Fatal("expected error for unsupported type, got nil")
		}
	})
}

func TestFieldMappingConfig_UnmarshalYAML(t *testing.T) {
	t.Run("unmarshal field type", func(t *testing.T) {
		yamlData := `
type: field
path: name
`

		var config FieldMappingConfig
		err := yaml.Unmarshal([]byte(yamlData), &config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if config.Type() != FieldMappingTypeField {
			t.Errorf("expected type to be %s, got: %s", FieldMappingTypeField, config.Type())
		}
	})

	t.Run("unmarshal object type", func(t *testing.T) {
		yamlData := `
type: object
properties:
  field:
    type: field
    path: name
`

		var config FieldMappingConfig
		err := yaml.Unmarshal([]byte(yamlData), &config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if config.Type() != FieldMappingTypeObject {
			t.Errorf("expected type to be %s, got: %s", FieldMappingTypeObject, config.Type())
		}
	})
}

func TestFieldMappingConfig_Marshal(t *testing.T) {
	t.Run("nil inner encodes as null", func(t *testing.T) {
		data, err := json.Marshal(FieldMappingConfig{})
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if string(data) != "null" {
			t.Errorf("expected null, got: %s", data)
		}
	})

	t.Run("string entry includes type", func(t *testing.T) {
		path := "name"
		config := NewFieldMappingConfig(&FieldMappingEntryStringConfig{Path: &path})

		data, err := json.Marshal(config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		expected := `{"path":"name","type":"field"}`
		if string(data) != expected {
			t.Errorf("expected %s, got: %s", expected, data)
		}

		yamlData, err := yaml.Marshal(config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		var decoded FieldMappingConfig
		if err := yaml.Unmarshal(yamlData, &decoded); err != nil {
			t.Fatalf("failed to decode YAML %s: %v", yamlData, err)
		}

		entry, ok := decoded.Interface().(*FieldMappingEntryConfig)
		if !ok || entry.Path == nil || *entry.Path != path {
			t.Errorf("unexpected decoded value: %#v", decoded.Interface())
		}
	})
}

func TestFieldMappingConfig_MissingType(t *testing.T) {
	for _, tc := range []struct{ Name, JSON, YAML string }{
		{Name: "absent", JSON: `{"path":"x"}`, YAML: "path: x\n"},
		{Name: "empty", JSON: `{"type":"","path":"x"}`, YAML: "type: ''\npath: x\n"},
	} {
		t.Run(tc.Name, func(t *testing.T) {
			var config FieldMappingConfig

			err := json.Unmarshal([]byte(tc.JSON), &config)
			if !errors.Is(err, ErrFieldMappingTypeRequired) {
				t.Errorf("JSON: expected ErrFieldMappingTypeRequired, got: %v", err)
			}

			err = yaml.Unmarshal([]byte(tc.YAML), &config)
			if !errors.Is(err, ErrFieldMappingTypeRequired) {
				t.Errorf("YAML: expected ErrFieldMappingTypeRequired, got: %v", err)
			}
		})
	}
}

func TestCompileJMESPath_InvalidExpression(t *testing.T) {
	path := "authors[*.name"

	_, err := FieldMappingEntryConfig{Path: &path}.EvaluateEntry(goenvconf.GetOSEnv)
	if !errors.Is(err, ErrInvalidJMESPath) || !strings.Contains(err.Error(), `"authors[*.name"`) {
		t.Errorf("entry: expected ErrInvalidJMESPath naming the expression, got: %v", err)
	}

	_, err = FieldMappingEntryStringConfig{Path: &path}.EvaluateString(goenvconf.GetOSEnv)
	if !errors.Is(err, ErrInvalidJMESPath) || !strings.Contains(err.Error(), `"authors[*.name"`) {
		t.Errorf("string entry: expected ErrInvalidJMESPath naming the expression, got: %v", err)
	}

	var config FieldMappingConfig

	err = json.Unmarshal([]byte(`{
		"type": "object",
		"properties": {
			"author": {
				"type": "object",
				"properties": {
					"names": { "type": "field", "path": "authors[*.name" }
				}
			}
		}
	}`), &config)
	if err != nil {
		t.Fatalf("failed to decode config: %v", err)
	}

	_, err = config.Evaluate(goenvconf.GetOSEnv)
	if !errors.Is(err, ErrInvalidJMESPath) || !strings.HasPrefix(err.Error(), `author: names: invalid JMESPath expression "authors[*.name"`) {
		t.Errorf("object: expected the error to name the property path and expression, got: %v", err)
	}
}

func TestFieldMappingObjectConfig_Evaluate_ErrorOrderIsStable(t *testing.T) {
	invalid := "["
	properties := map[string]FieldMappingConfig{}

	for _, key := range []string{"e", "c", "a", "d", "b"} {
		properties[key] = NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &invalid})
	}

	config := FieldMappingObjectConfig{Properties: properties}

	// Map iteration order is random, so repeat to catch an unsorted loop.
	for range 50 {
		_, err := config.Evaluate(goenvconf.GetOSEnv)
		if err == nil || !strings.HasPrefix(err.Error(), "a: ") {
			t.Fatalf("expected the error of property 'a', got: %v", err)
		}
	}
}

func TestFieldMappingEntryStringConfig_Evaluate(t *testing.T) {
	t.Setenv("GOTRANSFORM_TEST_DEFAULT_NAME", "from-env")

	path := "name"
	defaultValue := goenvconf.NewEnvString("GOTRANSFORM_TEST_DEFAULT_NAME", "fallback")
	config := FieldMappingEntryStringConfig{Path: &path, Default: &defaultValue}

	for name, evaluate := range map[string]func() (FieldMapping, error){
		"Evaluate":    func() (FieldMapping, error) { return config.Evaluate(goenvconf.GetOSEnv) },
		"EvaluateEnv": config.EvaluateEnv,
	} {
		t.Run(name, func(t *testing.T) {
			mapping, err := evaluate()
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			found, err := mapping.Evaluate(map[string]any{"name": "alice"})
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			if value, ok := found.(*string); !ok || *value != "alice" {
				t.Errorf("expected alice, got: %#v", found)
			}

			missing, err := mapping.Evaluate(map[string]any{})
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			if value, ok := missing.(*string); !ok || *value != "from-env" {
				t.Errorf("expected the default from the environment, got: %#v", missing)
			}

			_, err = mapping.Evaluate(map[string]any{"name": 1})
			if !errors.Is(err, ErrFieldMappingEntryMalformed) {
				t.Errorf("expected ErrFieldMappingEntryMalformed for a non-string value, got: %v", err)
			}
		})
	}
}

func TestFieldMappingEntryStringConfig_Equal(t *testing.T) {
	path := "name"
	otherPath := "other"
	defaultValue := goenvconf.NewEnvStringValue("x")

	base := FieldMappingEntryStringConfig{Path: &path, Default: &defaultValue}

	if !base.Equal(FieldMappingEntryStringConfig{Path: &path, Default: &defaultValue}) {
		t.Error("expected equal configs to be equal")
	}

	if base.Equal(FieldMappingEntryStringConfig{Path: &otherPath, Default: &defaultValue}) {
		t.Error("expected configs with different paths to differ")
	}

	if base.Equal(FieldMappingEntryStringConfig{Path: &path}) {
		t.Error("expected configs with different defaults to differ")
	}
}

func TestFieldMappingConfigTypes_ConfigTypeMatchesKey(t *testing.T) {
	for key, newConfig := range fieldMappingConfigTypes {
		if got := newConfig().Type(); got != key {
			t.Errorf("registry entry %q creates a config of type %q", key, got)
		}
	}
}

func TestFieldMappingConfig_Equal_Configs(t *testing.T) {
	path := "a"
	otherPath := "b"
	samePath := "a"

	entry := NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &path})
	stringEntry := NewFieldMappingConfig(&FieldMappingEntryStringConfig{Path: &path})

	testCases := []struct {
		Name     string
		X, Y     FieldMappingConfig
		Expected bool
	}{
		{Name: "same entry", X: entry, Y: NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &samePath}), Expected: true},
		{Name: "different entry path", X: entry, Y: NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &otherPath})},
		{Name: "same string entry", X: stringEntry, Y: NewFieldMappingConfig(&FieldMappingEntryStringConfig{Path: &samePath}), Expected: true},
		{Name: "entry and string entry", X: entry, Y: stringEntry},
		{Name: "same object", X: NewFieldMappingConfig(&FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{"x": entry},
		}), Y: NewFieldMappingConfig(&FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{"x": NewFieldMappingConfig(&FieldMappingEntryConfig{Path: &samePath})},
		}), Expected: true},
		{Name: "different object", X: NewFieldMappingConfig(&FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{"x": entry},
		}), Y: NewFieldMappingConfig(&FieldMappingObjectConfig{
			Properties: map[string]FieldMappingConfig{"y": entry},
		})},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			if got := tc.X.Equal(tc.Y); got != tc.Expected {
				t.Errorf("expected %t, got %t", tc.Expected, got)
			}
		})
	}
}

func TestFieldMappingConfig_UnmarshalJSON_Null(t *testing.T) {
	var config JMESTransformerConfig

	err := json.Unmarshal([]byte(`{"type":"jmespath","template":null}`), &config)
	if err != nil {
		t.Fatalf("expected null to decode like a missing template, got: %v", err)
	}

	if !config.Template.IsZero() {
		t.Errorf("expected an empty template, got: %#v", config.Template)
	}

	if !errors.Is(config.Validate(), transformtypes.ErrTemplateContentRequired) {
		t.Errorf("expected the empty template to fail validation, got: %v", config.Validate())
	}
}

func TestFieldMappingObjectConfig_NilPropertiesRoundTrip(t *testing.T) {
	config := NewFieldMappingConfig(&FieldMappingObjectConfig{})

	for name, roundTrip := range map[string]func() (FieldMappingConfig, error){
		"json": func() (FieldMappingConfig, error) {
			var decoded FieldMappingConfig

			data, err := json.Marshal(config)
			if err == nil {
				err = json.Unmarshal(data, &decoded)
			}

			return decoded, err
		},
		"yaml": func() (FieldMappingConfig, error) {
			var decoded FieldMappingConfig

			data, err := yaml.Marshal(config)
			if err == nil {
				err = yaml.Unmarshal(data, &decoded)
			}

			return decoded, err
		},
	} {
		t.Run(name, func(t *testing.T) {
			decoded, err := roundTrip()
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			// Nil properties are invalid; they must not turn into a valid empty object.
			_, err = decoded.Evaluate(goenvconf.GetOSEnv)
			if !errors.Is(err, ErrFieldMappingObjectRequired) {
				t.Errorf("expected ErrFieldMappingObjectRequired after the round trip, got: %v", err)
			}
		})
	}
}
