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

	"github.com/hasura/goenvconf"
	"github.com/relychan/gotransform/gotmpl"
	"github.com/relychan/gotransform/transformtypes"
)

func TestTransformerTypes_ConfigTypeMatchesKey(t *testing.T) {
	for key, entry := range transformerTypes {
		if got := entry.newConfig().Type(); got != key {
			t.Errorf("registry entry %q creates a config of type %q", key, got)
		}
	}
}

func TestNewTransformerFromConfig_ErrorReturnsNilTransformer(t *testing.T) {
	config := TemplateTransformerConfig{
		TemplateTransformerConfig: &gotmpl.GoTemplateTransformerConfig{Template: "{{ .unclosed "},
	}

	transformer, err := NewTransformerFromConfig("test", config, goenvconf.GetOSEnv)
	if err == nil {
		t.Fatal("expected a template parse error, got nil")
	}

	if transformer != nil {
		t.Errorf("expected a nil transformer on error, got: %#v", transformer)
	}
}

// otherGoTemplateConfig claims the gotmpl type but is not the registered config type.
type otherGoTemplateConfig struct{}

func (otherGoTemplateConfig) Type() transformtypes.TransformTemplateType {
	return transformtypes.TransformTemplateGo
}

func (otherGoTemplateConfig) Validate() error { return nil }

func TestNewTransformerFromConfig_UnexpectedConfigGoType(t *testing.T) {
	for name, inner := range map[string]transformtypes.TemplateTransformerConfig{
		"other implementation": otherGoTemplateConfig{},
		"value instead of pointer": gotmpl.GoTemplateTransformerConfig{
			Template: "{{ .name }}",
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewTransformerFromConfig(
				"test",
				TemplateTransformerConfig{TemplateTransformerConfig: inner},
				goenvconf.GetOSEnv,
			)
			if !errors.Is(err, transformtypes.ErrUnsupportedTransformerType) {
				t.Fatalf("expected ErrUnsupportedTransformerType, got: %v", err)
			}
		})
	}
}

func TestTemplateTransformerConfig_Equal_Configs(t *testing.T) {
	decode := func(raw string) TemplateTransformerConfig {
		t.Helper()

		var config TemplateTransformerConfig

		err := json.Unmarshal([]byte(raw), &config)
		if err != nil {
			t.Fatalf("failed to decode %s: %v", raw, err)
		}

		return config
	}

	goTemplate := `{"type":"gotmpl","template":"{{ .a }}"}`
	jmesField := `{"type":"jmespath","template":{"type":"field","path":"a"}}`

	testCases := []struct {
		Name     string
		X, Y     string
		Expected bool
	}{
		{Name: "same gotmpl", X: goTemplate, Y: goTemplate, Expected: true},
		{Name: "same jmespath", X: jmesField, Y: jmesField, Expected: true},
		{Name: "different template", X: goTemplate, Y: `{"type":"gotmpl","template":"{{ .b }}"}`},
		{Name: "different missingKey", X: goTemplate, Y: `{"type":"gotmpl","template":"{{ .a }}","missingKey":"error"}`},
		{Name: "different path", X: jmesField, Y: `{"type":"jmespath","template":{"type":"field","path":"b"}}`},
		{Name: "different types", X: goTemplate, Y: jmesField},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			// Decode separately so that equal configs never share pointers.
			if got := decode(tc.X).Equal(decode(tc.Y)); got != tc.Expected {
				t.Errorf("expected %t, got %t", tc.Expected, got)
			}
		})
	}
}
