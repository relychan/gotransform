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

package gotmpl

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/hasura/goenvconf"
)

var errTestGetEnv = errors.New("secret store unavailable")

func testGetEnv(name string) (string, error) {
	switch name {
	case "REGION":
		return "eu-west-1", nil
	case "MARKUP":
		return "<b>", nil
	case "BROKEN":
		return "", errTestGetEnv
	default:
		return "", fmt.Errorf("%w: %s", goenvconf.ErrEnvironmentVariableValueRequired, name)
	}
}

func TestAllowUnsafeFunctions(t *testing.T) {
	testCases := []struct {
		Name        string
		ContentType string
		Template    string
		Expected    string
		Err         error
	}{
		{Name: "env", Template: `{{ env "REGION" }}`, Expected: "eu-west-1"},
		{Name: "expandenv", Template: `{{ expandenv "$REGION/${REGION}" }}`, Expected: "eu-west-1/eu-west-1"},
		{Name: "env unset", Template: `{{ env "UNSET" | default "fallback" }}`, Expected: "fallback"},
		{Name: "expandenv unset", Template: `{{ expandenv "[$UNSET]" }}`, Expected: "[]"},
		{Name: "env error", Template: `{{ env "BROKEN" }}`, Err: errTestGetEnv},
		{Name: "expandenv error", Template: `{{ expandenv "$BROKEN $REGION" }}`, Err: errTestGetEnv},
		{Name: "html env", ContentType: "text/html", Template: `<p>{{ env "MARKUP" }}</p>`, Expected: "<p>&lt;b&gt;</p>"},
		{
			Name:        "html expandenv",
			ContentType: "text/html",
			Template:    `<p>{{ expandenv "$MARKUP" }}</p>`,
			Expected:    "<p>&lt;b&gt;</p>",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			transformer, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
				ContentType: tc.ContentType,
				Template:    tc.Template,

				AllowUnsafeFunctions: true,
			}, WithGetEnvFunc(testGetEnv))
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			result, err := transformer.Transform(context.Background(), nil)
			if !errors.Is(err, tc.Err) {
				t.Fatalf("expected error %v, got: %v", tc.Err, err)
			}

			if tc.Err == nil && result != tc.Expected {
				t.Errorf("expected %q, got: %v", tc.Expected, result)
			}
		})
	}
}

func TestAllowUnsafeFunctions_NilGetterReadsOSEnvOnEveryTransform(t *testing.T) {
	transformer, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
		Template:             `{{ env "GOTRANSFORM_TEST_VALUE" }}`,
		AllowUnsafeFunctions: true,
	}, WithGetEnvFunc(nil))
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	for _, expected := range []string{"one", "two"} {
		t.Setenv("GOTRANSFORM_TEST_VALUE", expected)

		result, err := transformer.Transform(context.Background(), nil)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if result != expected {
			t.Errorf("expected %q, got: %v", expected, result)
		}
	}
}

func TestAllowUnsafeFunctions_DefinesGetHostByName(t *testing.T) {
	// Only parse the template, so the test makes no DNS lookup.
	_, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
		Template:             `{{ getHostByName "example.com" }}`,
		AllowUnsafeFunctions: true,
	}, WithGetEnvFunc(testGetEnv))
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestGoTemplateTransformerConfig_AllowUnsafeFunctions(t *testing.T) {
	config := GoTemplateTransformerConfig{Template: "x", AllowUnsafeFunctions: true}

	if (GoTemplateTransformerConfig{AllowUnsafeFunctions: true}).IsZero() {
		t.Error("expected config with allowUnsafeFunctions not to be zero")
	}

	if config.Equal(GoTemplateTransformerConfig{Template: "x"}) {
		t.Error("expected configs with different allowUnsafeFunctions not to be equal")
	}
}
