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
	"testing"

	"github.com/pb33f/go-yaml"
	"github.com/relychan/gotransform/gotmpl"
	"github.com/relychan/gotransform/jmes"
	"github.com/relychan/gotransform/transformtypes"
)

func TestTemplateTransformerConfig_UnmarshalJSON_GoTemplate(t *testing.T) {
	jsonData := `{
		"type": "gotmpl",
		"contentType": "text/plain",
		"template": "{{.name}}"
	}`

	var config TemplateTransformerConfig
	err := json.Unmarshal([]byte(jsonData), &config)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if config.Type() != transformtypes.TransformTemplateGo {
		t.Errorf("expected type to be %s, got: %s", transformtypes.TransformTemplateGo, config.Type())
	}

	goConfig, ok := config.Interface().(*gotmpl.GoTemplateTransformerConfig)
	if !ok {
		t.Fatalf("expected config to be GoTemplateTransformerConfig, got: %T", config.Interface())
	}

	if goConfig.ContentType != "text/plain" {
		t.Errorf("expected contentType to be 'text/plain', got: %s", goConfig.ContentType)
	}

	if goConfig.Template != "{{.name}}" {
		t.Errorf("expected template to be '{{.name}}', got: %s", goConfig.Template)
	}

	if config.IsZero() {
		t.Error("expected non-zero, got true")
	}

	if !config.Equal(TemplateTransformerConfig{
		TemplateTransformerConfig: goConfig,
	}) {
		t.Error("expected equal, got false")
	}

	if config.Equal(TemplateTransformerConfig{}) {
		t.Error("expected not-equal, got equal")
	}
}

func TestTemplateTransformerConfig_UnmarshalJSON_JMESPath(t *testing.T) {
	jsonData := `{
		"type": "jmespath",
		"template": {
			"type": "field",
			"path": "name"
		}
	}`

	var config TemplateTransformerConfig
	err := json.Unmarshal([]byte(jsonData), &config)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if config.Type() != transformtypes.TransformTemplateJMESPath {
		t.Errorf("expected type to be %s, got: %s", transformtypes.TransformTemplateJMESPath, config.Type())
	}

	jmesConfig, ok := config.Interface().(*jmes.JMESTransformerConfig)
	if !ok {
		t.Fatalf("expected config to be JMESTransformerConfig, got: %T", config.Interface())
	}

	if jmesConfig.Template.IsZero() {
		t.Error("expected template to be non-zero")
	}
}

func TestTemplateTransformerConfig_UnmarshalJSON_UnsupportedType(t *testing.T) {
	jsonData := `{
		"type": "unsupported"
	}`

	var config TemplateTransformerConfig
	err := json.Unmarshal([]byte(jsonData), &config)
	if err == nil {
		t.Fatal("expected error for unsupported type, got nil")
	}
}

func TestTemplateTransformerConfig_UnmarshalYAML_GoTemplate(t *testing.T) {
	yamlData := `
type: gotmpl
contentType: application/json
template: '{"message": "{{.text}}"}'
`

	var config TemplateTransformerConfig
	err := yaml.Unmarshal([]byte(yamlData), &config)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if config.Type() != transformtypes.TransformTemplateGo {
		t.Errorf("expected type to be %s, got: %s", transformtypes.TransformTemplateGo, config.Type())
	}

	goConfig, ok := config.Interface().(*gotmpl.GoTemplateTransformerConfig)
	if !ok {
		t.Fatalf("expected config to be GoTemplateTransformerConfig, got: %T", config.Interface())
	}

	if goConfig.ContentType != "application/json" {
		t.Errorf("expected contentType to be 'application/json', got: %s", goConfig.ContentType)
	}
}

func TestTemplateTransformerConfig_UnmarshalYAML_JMESPath(t *testing.T) {
	yamlData := `
type: jmespath
template:
  type: field
  path: name
`

	var config TemplateTransformerConfig
	err := yaml.Unmarshal([]byte(yamlData), &config)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if config.Type() != transformtypes.TransformTemplateJMESPath {
		t.Errorf("expected type to be %s, got: %s", transformtypes.TransformTemplateJMESPath, config.Type())
	}

	jmesConfig, ok := config.Interface().(*jmes.JMESTransformerConfig)
	if !ok {
		t.Fatalf("expected config to be JMESTransformerConfig, got: %T", config.Interface())
	}

	if jmesConfig.Template.IsZero() {
		t.Error("expected template to be non-zero")
	}
}

func TestTemplateTransformerConfig_UnmarshalYAML_UnsupportedType(t *testing.T) {
	yamlData := `
type: unsupported
`

	var config TemplateTransformerConfig
	err := yaml.Unmarshal([]byte(yamlData), &config)
	if err == nil {
		t.Fatal("expected error for unsupported type, got nil")
	}
}

func TestTemplateTransformerConfig_MarshalRoundTrip(t *testing.T) {
	testCases := []struct {
		Name string
		JSON string
	}{
		{
			Name: "gotmpl",
			JSON: `{"type":"gotmpl","contentType":"application/json","template":"{\"a\": {{ .a }}}"}`,
		},
		{
			Name: "gotmpl_missing_key",
			JSON: `{"type":"gotmpl","template":"{{ .a }}","missingKey":"error","maxOutputSize":1024}`,
		},
		{
			Name: "jmespath_field",
			JSON: `{"type":"jmespath","template":{"type":"field","path":"name","default":{"value":"x"}}}`,
		},
		{
			Name: "jmespath_object",
			JSON: `{"type":"jmespath","template":{"type":"object","properties":{"a":{"type":"field","path":"x"},"b":{"type":"object","properties":{"c":{"type":"field","default":{"value":1}}}}}}}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			var original TemplateTransformerConfig
			if err := json.Unmarshal([]byte(tc.JSON), &original); err != nil {
				t.Fatalf("failed to decode JSON: %s", err)
			}

			jsonBytes, err := json.Marshal(original)
			if err != nil {
				t.Fatalf("failed to encode JSON: %s", err)
			}

			var fromJSON TemplateTransformerConfig
			if err := json.Unmarshal(jsonBytes, &fromJSON); err != nil {
				t.Fatalf("failed to decode re-encoded JSON %s: %s", jsonBytes, err)
			}

			if !original.Equal(fromJSON) {
				t.Errorf("JSON round trip mismatch: %s", jsonBytes)
			}

			yamlBytes, err := yaml.Marshal(original)
			if err != nil {
				t.Fatalf("failed to encode YAML: %s", err)
			}

			var fromYAML TemplateTransformerConfig
			if err := yaml.Unmarshal(yamlBytes, &fromYAML); err != nil {
				t.Fatalf("failed to decode re-encoded YAML:\n%s\nerror: %s", yamlBytes, err)
			}

			// Compare via canonical JSON: YAML decodes numbers as int while JSON uses float64.
			yamlJSONBytes, err := json.Marshal(fromYAML)
			if err != nil {
				t.Fatalf("failed to encode YAML-decoded config to JSON: %s", err)
			}

			if string(yamlJSONBytes) != string(jsonBytes) {
				t.Errorf("YAML round trip mismatch:\n%s\nexpected: %s\ngot:      %s", yamlBytes, jsonBytes, yamlJSONBytes)
			}
		})
	}
}

func TestTemplateTransformerConfig_Validate_Zero(t *testing.T) {
	err := TemplateTransformerConfig{}.Validate()
	if !errors.Is(err, transformtypes.ErrTransformerConfigRequired) {
		t.Fatalf("expected ErrTransformerConfigRequired, got: %v", err)
	}
}

func TestTemplateTransformerConfig_MissingType(t *testing.T) {
	for _, tc := range []struct{ Name, JSON, YAML string }{
		{Name: "absent", JSON: `{"template":"x"}`, YAML: "template: x\n"},
		{Name: "empty", JSON: `{"type":"","template":"x"}`, YAML: "type: ''\ntemplate: x\n"},
	} {
		t.Run(tc.Name, func(t *testing.T) {
			var config TemplateTransformerConfig

			err := json.Unmarshal([]byte(tc.JSON), &config)
			if !errors.Is(err, transformtypes.ErrTransformerTypeRequired) {
				t.Errorf("JSON: expected ErrTransformerTypeRequired, got: %v", err)
			}

			err = yaml.Unmarshal([]byte(tc.YAML), &config)
			if !errors.Is(err, transformtypes.ErrTransformerTypeRequired) {
				t.Errorf("YAML: expected ErrTransformerTypeRequired, got: %v", err)
			}
		})
	}
}
