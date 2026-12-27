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

// Package gotmpl implements the template transformer using Go template.
package gotmpl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	htmltemplate "html/template"
	"io"
	"mime"
	"strings"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"github.com/hasura/goenvconf"
	"github.com/relychan/gotransform/transformtypes"
	"github.com/relychan/goutils/httpheader"
)

const contentTypeHTML = "text/html"

// Template abstracts the interface for both text and html template implementation.
type Template interface {
	Execute(wr io.Writer, data any) error
}

// GoTemplateTransformer implements the template transformer using Go template.
type GoTemplateTransformer struct {
	contentType   string
	template      Template
	maxOutputSize int64
}

// NewGoTemplateTransformer creates a new GoTemplateTransformer instance.
// Functions that reach outside the template input are not defined unless config.AllowUnsafeFunctions is set.
func NewGoTemplateTransformer(
	name string,
	config *GoTemplateTransformerConfig,
	opts ...Option,
) (*GoTemplateTransformer, error) {
	contentType, err := parseMediaType(config.ContentType)
	if err != nil {
		return nil, fmt.Errorf("invalid content type for template %q: %w", name, err)
	}

	err = config.validateMaxOutputSize()
	if err != nil {
		return nil, fmt.Errorf("invalid maxOutputSize for template %q: %w", name, err)
	}

	result := &GoTemplateTransformer{
		contentType:   contentType,
		maxOutputSize: config.MaxOutputSize,
	}

	// Validate before calling Option, which panics on unknown values.
	err = config.MissingKey.Validate()
	if err != nil {
		return nil, fmt.Errorf("invalid missingKey option for template %q: %w", name, err)
	}

	var options []string

	if config.MissingKey != "" {
		options = append(options, "missingkey="+string(config.MissingKey))
	}

	transformerOpts := transformerOptions{getEnvFunc: goenvconf.GetOSEnv}

	for _, opt := range opts {
		opt(&transformerOpts)
	}

	funcMap := safeFuncMap()
	if config.AllowUnsafeFunctions {
		funcMap = unsafeFuncMap(transformerOpts.getEnvFunc)
	}

	if contentType == contentTypeHTML {
		result.template, err = htmltemplate.New(name).
			Funcs(funcMap).
			Option(options...).
			Parse(config.Template)
	} else {
		result.template, err = template.New(name).
			Funcs(funcMap).
			Option(options...).
			Parse(config.Template)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to parse template %q: %w", name, err)
	}

	return result, nil
}

// safeFuncMap returns the sprig functions without the ones that reach outside the template input:
// env and expandenv read process environment variables (secrets), and getHostByName performs DNS lookups,
// which can leak data through query names. Templates should only see the data passed to Transform.
func safeFuncMap() map[string]any {
	funcMap := sprig.GenericFuncMap()

	for _, name := range []string{"env", "expandenv", "getHostByName"} {
		delete(funcMap, name)
	}

	return funcMap
}

// unsafeFuncMap returns all sprig functions, with env and expandenv reading variables with getEnvFunc.
func unsafeFuncMap(getEnvFunc goenvconf.GetEnvFunc) map[string]any {
	funcMap := sprig.GenericFuncMap()
	funcMap["env"] = templateEnv(getEnvFunc)
	funcMap["expandenv"] = templateExpandEnv(getEnvFunc)

	return funcMap
}

// parseMediaType returns the lower-cased media type without parameters,
// e.g. "Application/JSON; charset=utf-8" becomes "application/json".
// Only the first entry of a comma-separated list is used.
func parseMediaType(raw string) (string, error) {
	first, _, _ := strings.Cut(raw, ",")

	first = strings.TrimSpace(first)
	if first == "" {
		return "", nil
	}

	mediaType, _, err := mime.ParseMediaType(first)
	if err != nil {
		return "", err
	}

	return mediaType, nil
}

// Type returns the transform template type of this instance.
func (GoTemplateTransformer) Type() transformtypes.TransformTemplateType {
	return transformtypes.TransformTemplateGo
}

// IsZero checks if the transformer is zero-valued.
func (gtt GoTemplateTransformer) IsZero() bool {
	return gtt.contentType == "" && gtt.template == nil
}

// Equal checks if this instance equals the target value.
func (gtt GoTemplateTransformer) Equal(target GoTemplateTransformer) bool {
	return gtt.contentType == target.contentType &&
		gtt.template == target.template &&
		gtt.maxOutputSize == target.maxOutputSize
}

// Transform processes and injects data into the template to transform data.
// Execution stops at the next write to the output after ctx is done, and the returned error wraps ctx.Err().
// It also stops with ErrMaxOutputSizeExceeded at the write that would exceed the configured maxOutputSize.
func (gtt GoTemplateTransformer) Transform(ctx context.Context, data any) (any, error) {
	err := ctx.Err()
	if err != nil {
		return nil, err
	}

	// The writer holds the buffer by value: both escape to the heap through Execute, so this
	// costs one allocation, the same as passing a plain *bytes.Buffer.
	output := outputWriter{ctx: ctx, maxSize: gtt.maxOutputSize}

	var writer io.Writer = &output

	if output.maxSize <= 0 && ctx.Done() == nil {
		// No limit and a context that can never be cancelled, such as context.Background():
		// there is nothing to check, so write straight to the buffer.
		writer = &output.buffer
	}

	err = gtt.template.Execute(writer, data)
	if err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	switch gtt.contentType {
	case httpheader.ContentTypeJSON:
		var result any

		err := json.Unmarshal(output.buffer.Bytes(), &result)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON result: %w", err)
		}

		return result, nil
	default:
		return output.buffer.String(), nil
	}
}

// outputWriter collects the template output in its buffer. It fails writes once its context is done,
// or once the output would exceed maxSize (if positive). Templates write their output piece by piece,
// so this stops a long-running or runaway execution at its next write.
type outputWriter struct {
	ctx     context.Context //nolint:containedctx
	buffer  bytes.Buffer
	maxSize int64
}

func (ow *outputWriter) Write(p []byte) (int, error) {
	err := ow.ctx.Err()
	if err != nil {
		return 0, err
	}

	if ow.maxSize > 0 && int64(ow.buffer.Len()+len(p)) > ow.maxSize {
		return 0, fmt.Errorf("%w: limit is %d bytes", ErrMaxOutputSizeExceeded, ow.maxSize)
	}

	return ow.buffer.Write(p)
}
