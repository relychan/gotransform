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
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/pb33f/go-yaml"
)

func TestNewTransformerFromConfig_AllowUnsafeFunctions(t *testing.T) {
	getEnv := func(name string) (string, error) {
		return "value of " + name, nil
	}

	const disabled = `{"type":"gotmpl","template":"{{ env \"REGION\" }}"}`

	const enabled = `{"type":"gotmpl","template":"{{ env \"REGION\" }}","allowUnsafeFunctions":true}`

	var config TemplateTransformerConfig

	err := json.Unmarshal([]byte(disabled), &config)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	_, err = NewTransformerFromConfig("test", config, getEnv)
	if err == nil || !strings.Contains(err.Error(), "not defined") {
		t.Fatalf("expected function not defined error by default, got: %v", err)
	}

	codecs := map[string]struct {
		Marshal   func(any) ([]byte, error)
		Unmarshal func([]byte, *TemplateTransformerConfig) error
	}{
		"json": {
			Marshal:   json.Marshal,
			Unmarshal: func(b []byte, c *TemplateTransformerConfig) error { return json.Unmarshal(b, c) },
		},
		"yaml": {
			Marshal:   func(v any) ([]byte, error) { return yaml.Marshal(v) },
			Unmarshal: func(b []byte, c *TemplateTransformerConfig) error { return yaml.Unmarshal(b, c) },
		},
	}

	for name, codec := range codecs {
		t.Run(name, func(t *testing.T) {
			var source, decoded TemplateTransformerConfig

			// JSON is valid YAML, so both decoders read the same source.
			err := codec.Unmarshal([]byte(enabled), &source)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			// The option must survive a round trip.
			encoded, err := codec.Marshal(source)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			err = codec.Unmarshal(encoded, &decoded)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			transformer, err := NewTransformerFromConfig("test", decoded, getEnv)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			result, err := transformer.Transform(context.Background(), nil)
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			if result != "value of REGION" {
				t.Errorf("expected value from getEnvFunc, got: %v", result)
			}
		})
	}
}
