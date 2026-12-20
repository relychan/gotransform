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
	"reflect"
	"strings"
	"testing"
)

func TestNewGoTemplateTransformer(t *testing.T) {
	t.Run("success with text template", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "application/json, utf-8",
			Template:    `{"message": "{{.name}}"}`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if transformer == nil {
			t.Fatal("expected transformer to be non-nil")
		}

		if transformer.contentType != "application/json" {
			t.Errorf("expected contentType to be 'application/json', got: %s", transformer.contentType)
		}
	})

	t.Run("success with html template", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "text/html",
			Template:    `<h1>{{.title}}</h1>`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if transformer == nil {
			t.Fatal("expected transformer to be non-nil")
		}

		if transformer.contentType != "text/html" {
			t.Errorf("expected contentType to be 'text/html', got: %s", transformer.contentType)
		}
	})

	t.Run("success with sprig functions", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "text/plain",
			Template:    `{{.name | upper}}`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if transformer == nil {
			t.Fatal("expected transformer to be non-nil")
		}
	})

	t.Run("error with invalid template", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "text/plain",
			Template:    `{{.name`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err == nil {
			t.Fatal("expected error for invalid template, got nil")
		}

		if transformer != nil {
			t.Errorf("expected transformer to be nil, got: %v", transformer)
		}
	})
}

func TestGoTemplateTransformer_Transform(t *testing.T) {
	t.Run("transform with JSON output", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "application/json",
			Template:    `{"message": "{{.name}}"}`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("failed to create transformer: %v", err)
		}

		data := map[string]any{"name": "John"}
		result, err := transformer.Transform(t.Context(), data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		expected := map[string]any{"message": "John"}
		resultMap, ok := result.(map[string]any)
		if !ok {
			t.Fatalf("expected result to be map[string]any, got: %T", result)
		}

		if resultMap["message"] != expected["message"] {
			t.Errorf("expected message to be %v, got: %v", expected["message"], resultMap["message"])
		}
	})

	t.Run("transform with text output", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "text/plain",
			Template:    `Hello {{.name}}`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("failed to create transformer: %v", err)
		}

		data := map[string]any{"name": "World"}
		result, err := transformer.Transform(t.Context(), data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		expected := "Hello World"
		if result != expected {
			t.Errorf("expected result to be %q, got: %q", expected, result)
		}
	})

	t.Run("transform with HTML output", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "text/html",
			Template:    `<h1>{{.title}}</h1>`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("failed to create transformer: %v", err)
		}

		data := map[string]any{"title": "Welcome"}
		result, err := transformer.Transform(t.Context(), data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		expected := "<h1>Welcome</h1>"
		if result != expected {
			t.Errorf("expected result to be %q, got: %q", expected, result)
		}
	})

	t.Run("transform with sprig functions", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "text/plain",
			Template:    `{{.name | upper}}`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("failed to create transformer: %v", err)
		}

		data := map[string]any{"name": "hello"}
		result, err := transformer.Transform(t.Context(), data)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		expected := "HELLO"
		if result != expected {
			t.Errorf("expected result to be %q, got: %q", expected, result)
		}
	})

	t.Run("error with invalid JSON output", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "application/json",
			Template:    `invalid json`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("failed to create transformer: %v", err)
		}

		data := map[string]any{}
		_, err = transformer.Transform(t.Context(), data)
		if err == nil {
			t.Fatal("expected error for invalid JSON, got nil")
		}
	})

	t.Run("error with template execution failure", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "text/plain",
			Template:    `{{fail "intentional error"}}`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("failed to create transformer: %v", err)
		}

		data := map[string]any{}
		_, err = transformer.Transform(t.Context(), data)
		if err == nil {
			t.Fatal("expected error for template execution failure, got nil")
		}
	})
}

func TestGoTemplateTransformer_IsZero(t *testing.T) {
	t.Run("zero value", func(t *testing.T) {
		transformer := GoTemplateTransformer{}
		if !transformer.IsZero() {
			t.Error("expected IsZero to return true for zero value")
		}
	})

	t.Run("non-zero value", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "text/plain",
			Template:    `{{.name}}`,
		}

		transformer, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("failed to create transformer: %v", err)
		}

		if transformer.IsZero() {
			t.Error("expected IsZero to return false for non-zero value")
		}
	})
}

func TestGoTemplateTransformer_Equal(t *testing.T) {
	t.Run("equal transformers", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{
			ContentType: "text/plain",
			Template:    `{{.name}}`,
		}

		transformer1, err := NewGoTemplateTransformer("test", config)
		if err != nil {
			t.Fatalf("failed to create transformer1: %v", err)
		}

		// Test equality with itself
		if !transformer1.Equal(*transformer1) {
			t.Error("expected transformer to be equal to itself")
		}
	})

	t.Run("different content types", func(t *testing.T) {
		config1 := &GoTemplateTransformerConfig{
			ContentType: "text/plain",
			Template:    `{{.name}}`,
		}

		config2 := &GoTemplateTransformerConfig{
			ContentType: "application/json",
			Template:    `{{.name}}`,
		}

		transformer1, err := NewGoTemplateTransformer("test", config1)
		if err != nil {
			t.Fatalf("failed to create transformer1: %v", err)
		}

		transformer2, err := NewGoTemplateTransformer("test", config2)
		if err != nil {
			t.Fatalf("failed to create transformer2: %v", err)
		}

		if transformer1.Equal(*transformer2) {
			t.Error("expected transformers to be different")
		}
	})
}

func TestGoTemplateTransformer_ContentTypeParams(t *testing.T) {
	testCases := []struct {
		ContentType string
		Expected    any
	}{
		{ContentType: "", Expected: `{"a": "<b>"}`},
		{ContentType: "text/plain", Expected: `{"a": "<b>"}`},
		{ContentType: "application/json", Expected: map[string]any{"a": "<b>"}},
		{ContentType: "application/json; charset=utf-8", Expected: map[string]any{"a": "<b>"}},
		{ContentType: "Application/JSON", Expected: map[string]any{"a": "<b>"}},
		{ContentType: "application/json, text/plain", Expected: map[string]any{"a": "<b>"}},
		{ContentType: "text/html", Expected: `{"a": "&lt;b&gt;"}`},
		{ContentType: "text/html; charset=utf-8", Expected: `{"a": "&lt;b&gt;"}`},
		{ContentType: " TEXT/HTML ", Expected: `{"a": "&lt;b&gt;"}`},
	}

	for _, tc := range testCases {
		t.Run(tc.ContentType, func(t *testing.T) {
			transformer, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
				ContentType: tc.ContentType,
				Template:    `{"a": "{{ .v }}"}`,
			})
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			result, err := transformer.Transform(t.Context(), map[string]any{"v": "<b>"})
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			if !reflect.DeepEqual(tc.Expected, result) {
				t.Errorf("expected %#v, got %#v", tc.Expected, result)
			}
		})
	}
}

func TestNewGoTemplateTransformer_InvalidContentType(t *testing.T) {
	_, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
		ContentType: "application/json; =bad",
		Template:    `{}`,
	})
	if err == nil {
		t.Fatal("expected error for malformed content type, got nil")
	}
}

func TestNewGoTemplateTransformer_BlocksExternalAccessFunctions(t *testing.T) {
	t.Setenv("GOTRANSFORM_TEST_SECRET", "s3cr3t")

	templates := []string{
		`{{ env "GOTRANSFORM_TEST_SECRET" }}`,
		`{{ expandenv "$GOTRANSFORM_TEST_SECRET" }}`,
		`{{ getHostByName "example.com" }}`,
	}

	for _, contentType := range []string{"text/plain", "text/html"} {
		for _, tmpl := range templates {
			t.Run(contentType+" "+tmpl, func(t *testing.T) {
				_, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
					ContentType: contentType,
					Template:    tmpl,
				})
				if err == nil || !strings.Contains(err.Error(), "not defined") {
					t.Fatalf("expected function not defined error, got: %v", err)
				}
			})
		}
	}
}

func TestNewGoTemplateTransformer_KeepsOtherSprigFunctions(t *testing.T) {
	for _, contentType := range []string{"text/plain", "text/html"} {
		t.Run(contentType, func(t *testing.T) {
			transformer, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
				ContentType: contentType,
				Template:    `{{ .name | upper }} {{ now | date "2006" | len }} {{ uuidv4 | len }}`,
			})
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			result, err := transformer.Transform(t.Context(), map[string]any{"name": "anna"})
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			if result != "ANNA 4 36" {
				t.Errorf("expected 'ANNA 4 36', got: %v", result)
			}
		})
	}
}

func TestGoTemplateTransformer_MissingKey(t *testing.T) {
	testCases := []struct {
		ContentType   string
		MissingKey    MissingKeyOption
		Expected      any
		ExpectedError string
	}{
		{ContentType: "text/plain", Expected: "[<no value>]"},
		{ContentType: "text/plain", MissingKey: MissingKeyDefault, Expected: "[<no value>]"},
		{ContentType: "text/plain", MissingKey: MissingKeyZero, Expected: "[<no value>]"},
		{ContentType: "text/plain", MissingKey: MissingKeyError, ExpectedError: `map has no entry for key "missing"`},
		{ContentType: "text/html", Expected: "[]"},
		{ContentType: "text/html", MissingKey: MissingKeyError, ExpectedError: `map has no entry for key "missing"`},
		{ContentType: "application/json", MissingKey: MissingKeyError, ExpectedError: `map has no entry for key "missing"`},
	}

	for _, tc := range testCases {
		t.Run(tc.ContentType+"/"+string(tc.MissingKey), func(t *testing.T) {
			transformer, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
				ContentType: tc.ContentType,
				Template:    `[{{ .missing }}]`,
				MissingKey:  tc.MissingKey,
			})
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			result, err := transformer.Transform(t.Context(), map[string]any{"a": 1})
			if tc.ExpectedError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.ExpectedError) {
					t.Fatalf("expected error containing %q, got: %v", tc.ExpectedError, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			if result != tc.Expected {
				t.Errorf("expected %q, got %q", tc.Expected, result)
			}
		})
	}
}

func TestGoTemplateTransformer_InvalidMissingKey(t *testing.T) {
	config := &GoTemplateTransformerConfig{Template: `{{ .a }}`, MissingKey: "invalid"}

	_, err := NewGoTemplateTransformer("test", config)
	if !errors.Is(err, ErrUnsupportedMissingKeyOption) {
		t.Fatalf("expected ErrUnsupportedMissingKeyOption from constructor, got: %v", err)
	}

	if err := config.Validate(); !errors.Is(err, ErrUnsupportedMissingKeyOption) {
		t.Fatalf("expected ErrUnsupportedMissingKeyOption from Validate, got: %v", err)
	}
}

// cancelDuringExecution cancels the context when the template calls its Cancel method,
// to test cancellation in the middle of an execution without timing.
type cancelDuringExecution struct {
	cancel context.CancelFunc
	calls  *int
}

func (c cancelDuringExecution) Cancel() string {
	c.cancel()

	return ""
}

func (c cancelDuringExecution) Count() string {
	*c.calls++

	return "x"
}

func TestGoTemplateTransformer_Transform_Context(t *testing.T) {
	transformer, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
		Template: `before{{ .Cancel }}{{ range $i := until 1000 }}{{ $.Count }}{{ end }}`,
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	t.Run("cancelled before execution", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		calls := 0

		_, err := transformer.Transform(ctx, cancelDuringExecution{cancel: cancel, calls: &calls})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got: %v", err)
		}

		if calls != 0 {
			t.Errorf("expected the template not to run, got %d calls", calls)
		}
	})

	t.Run("cancelled during execution", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		calls := 0

		_, err := transformer.Transform(ctx, cancelDuringExecution{cancel: cancel, calls: &calls})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got: %v", err)
		}

		// Execution stops at the first write after Cancel, so at most one Count call can happen.
		if calls > 1 {
			t.Errorf("expected execution to stop after cancellation, got %d calls", calls)
		}
	})
}

func TestGoTemplateTransformer_MaxOutputSize(t *testing.T) {
	newTransformer := func(t *testing.T, template string, maxOutputSize int64) *GoTemplateTransformer {
		t.Helper()

		transformer, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
			Template:      template,
			MaxOutputSize: maxOutputSize,
		})
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		return transformer
	}

	t.Run("output at the limit", func(t *testing.T) {
		result, err := newTransformer(t, `{{ .a }}-{{ .b }}`, 7).
			Transform(t.Context(), map[string]any{"a": "abc", "b": "def"})
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if result != "abc-def" {
			t.Errorf("expected abc-def, got: %v", result)
		}
	})

	t.Run("output over the limit", func(t *testing.T) {
		_, err := newTransformer(t, `{{ .a }}-{{ .b }}`, 6).
			Transform(t.Context(), map[string]any{"a": "abc", "b": "def"})
		if !errors.Is(err, ErrMaxOutputSizeExceeded) {
			t.Fatalf("expected ErrMaxOutputSizeExceeded, got: %v", err)
		}
	})

	t.Run("stops a runaway loop", func(t *testing.T) {
		calls := 0
		data := cancelDuringExecution{cancel: func() {}, calls: &calls}

		_, err := newTransformer(t, `{{ range $i := until 1000000 }}{{ $.Count }}{{ end }}`, 100).
			Transform(t.Context(), data)
		if !errors.Is(err, ErrMaxOutputSizeExceeded) {
			t.Fatalf("expected ErrMaxOutputSizeExceeded, got: %v", err)
		}

		// Each Count call writes one byte, so execution stops right after the limit.
		if calls > 101 {
			t.Errorf("expected execution to stop at the limit, got %d calls", calls)
		}
	})

	t.Run("zero means no limit", func(t *testing.T) {
		result, err := newTransformer(t, `{{ range $i := until 10000 }}x{{ end }}`, 0).
			Transform(t.Context(), nil)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}

		if len(result.(string)) != 10000 {
			t.Errorf("expected 10000 bytes, got %d", len(result.(string)))
		}
	})

	t.Run("negative is rejected", func(t *testing.T) {
		config := &GoTemplateTransformerConfig{Template: `{{ .a }}`, MaxOutputSize: -1}

		_, err := NewGoTemplateTransformer("test", config)
		if !errors.Is(err, ErrInvalidMaxOutputSize) {
			t.Errorf("expected ErrInvalidMaxOutputSize from the constructor, got: %v", err)
		}

		if err := config.Validate(); !errors.Is(err, ErrInvalidMaxOutputSize) {
			t.Errorf("expected ErrInvalidMaxOutputSize from Validate, got: %v", err)
		}
	})
}

func TestGoTemplateTransformer_Transform_WithoutChecks(t *testing.T) {
	// No limit and a context that can never be cancelled: the output skips the writer checks.
	for name, contentType := range map[string]string{"text": "", "json": "application/json"} {
		t.Run(name, func(t *testing.T) {
			transformer, err := NewGoTemplateTransformer("test", &GoTemplateTransformerConfig{
				ContentType: contentType,
				Template:    `{"a": {{ .a | toJson }}}`,
			})
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			result, err := transformer.Transform(context.Background(), map[string]any{"a": "x"}) //nolint:usetesting
			if err != nil {
				t.Fatalf("expected no error, got: %v", err)
			}

			expected := map[string]any{"text": `{"a": "x"}`, "json": map[string]any{"a": "x"}}[name]
			if !reflect.DeepEqual(expected, result) {
				t.Errorf("expected %#v, got %#v", expected, result)
			}
		})
	}
}
