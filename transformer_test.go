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

package gotransform

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/hasura/goenvconf"
	"github.com/pb33f/go-yaml"
	"github.com/relychan/gotransform/transformtypes"
)

func TestTransformerJSON(t *testing.T) {
	testCases := []struct {
		File     string
		Input    any
		Expected any
	}{
		{
			File: "testdata/jmes.json",
			Input: map[string]any{
				"authors": []map[string]any{
					{
						"name": "Anna",
					},
					{
						"name": "Tom",
					},
				},
			},
			Expected: map[string]any{
				"foo": "bar",
				"author": map[string]any{
					"names": []any{"Anna", "Tom"},
				},
			},
		},
		{
			File: "testdata/gotmpl.json",
			Input: map[string]any{
				"hello": "Hello world",
			},
			Expected: "<h1>Hello world</h1>",
		},
	}

	transformers := []TemplateTransformer{}

	for _, tc := range testCases {
		t.Run(tc.File, func(t *testing.T) {
			rawBytes, err := os.ReadFile(tc.File)
			if err != nil {
				t.Fatalf("failed to read file: %s", err)
			}

			var config TemplateTransformerConfig

			err = json.Unmarshal(rawBytes, &config)
			if err != nil {
				t.Fatalf("failed to decode JSON: %s", err)
			}

			transformer, err := NewTransformerFromConfig("test", config, goenvconf.GetOSEnv)
			if err != nil {
				t.Fatal(err)
			}

			result, err := transformer.Transform(t.Context(), tc.Input)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(tc.Expected, result) {
				t.Fatalf("not equal, expected: %v, got: %v", tc.Expected, result)
			}

			transformers = append(transformers, transformer)
		})
	}
}

func TestTransformerYAML(t *testing.T) {
	testCases := []struct {
		File     string
		Input    any
		Expected any
	}{
		{
			File: "testdata/jmes.yaml",
			Input: map[string]any{
				"data": map[string]any{
					"authors": []string{"Jon", "Tony"},
				},
			},
			Expected: []string{"Jon", "Tony"},
		},
		{
			File: "testdata/gotmpl.yaml",
			Input: map[string]any{
				"data": map[string]any{
					"authors": []string{"Jon", "Tony"},
				},
			},
			Expected: map[string]any{
				"hello": "Jon",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.File, func(t *testing.T) {
			rawBytes, err := os.ReadFile(tc.File)
			if err != nil {
				t.Fatalf("failed to read file: %s", err)
			}

			var config TemplateTransformerConfig

			err = yaml.Unmarshal(rawBytes, &config)
			if err != nil {
				t.Fatalf("failed to decode YAML: %s", err)
			}

			transformer, err := NewTransformerFromConfig("test", config, goenvconf.GetOSEnv)
			if err != nil {
				t.Fatal(err)
			}

			result, err := transformer.Transform(t.Context(), tc.Input)
			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(tc.Expected, result) {
				t.Fatalf("not equal, expected: %v, got: %v", tc.Expected, result)
			}
		})
	}
}

func TestNewTransformerFromConfig_ZeroConfig(t *testing.T) {
	_, err := NewTransformerFromConfig("test", TemplateTransformerConfig{}, goenvconf.GetOSEnv)
	if !errors.Is(err, transformtypes.ErrTransformerConfigRequired) {
		t.Fatalf("expected ErrTransformerConfigRequired, got: %v", err)
	}
}
