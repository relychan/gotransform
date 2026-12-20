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
	"encoding/json"
	"errors"
	"fmt"

	"github.com/relychan/gotransform/transformtypes"
)

// ErrUnsupportedMissingKeyOption occurs when the missingKey option is not supported.
var ErrUnsupportedMissingKeyOption = errors.New("unsupported missingKey option")

// MissingKeyOption controls what a template does when it reads a map key that does not exist.
// It maps to the missingkey option of text/template.
type MissingKeyOption string

const (
	// MissingKeyDefault keeps executing: text templates print "<no value>" and HTML templates print nothing.
	// This is the behavior when the option is empty.
	MissingKeyDefault MissingKeyOption = "default"
	// MissingKeyZero returns the zero value of the map element type. For map[string]any data the zero
	// value is nil, which text templates still print as "<no value>".
	MissingKeyZero MissingKeyOption = "zero"
	// MissingKeyError stops execution with an error. Recommended for JSON output, where a missing value
	// would otherwise produce invalid JSON.
	MissingKeyError MissingKeyOption = "error"
)

// Validate checks if the option is supported. An empty option is valid and means MissingKeyDefault.
func (mk MissingKeyOption) Validate() error {
	switch mk {
	case "", MissingKeyDefault, MissingKeyZero, MissingKeyError:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrUnsupportedMissingKeyOption, mk)
	}
}

// GoTemplateTransformerConfig represents configurations for the Go template transformer.
type GoTemplateTransformerConfig struct {
	ContentType string `json:"contentType,omitempty" yaml:"contentType,omitempty"`
	Template    string `json:"template" yaml:"template"`
	// MissingKey controls what the template does when it reads a map key that does not exist.
	MissingKey MissingKeyOption `json:"missingKey,omitempty" yaml:"missingKey,omitempty"`
}

var _ transformtypes.TemplateTransformerConfig = (*GoTemplateTransformerConfig)(nil)

// Type returns type of the transformer.
func (GoTemplateTransformerConfig) Type() transformtypes.TransformTemplateType {
	return transformtypes.TransformTemplateGo
}

// IsZero checks if the config is empty.
func (gt GoTemplateTransformerConfig) IsZero() bool {
	return gt.ContentType == "" && gt.Template == "" && gt.MissingKey == ""
}

// Equal checks if this instance equals the target value.
func (gt GoTemplateTransformerConfig) Equal(target GoTemplateTransformerConfig) bool {
	return gt.ContentType == target.ContentType &&
		gt.Template == target.Template &&
		gt.MissingKey == target.MissingKey
}

// Validate checks if the config is valid.
func (gt GoTemplateTransformerConfig) Validate() error {
	if gt.Template == "" {
		return transformtypes.ErrTemplateContentRequired
	}

	return gt.MissingKey.Validate()
}

// MarshalJSON implements the json.Marshaler interface.
func (gt GoTemplateTransformerConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(gt.toMap())
}

// MarshalYAML implements the yaml.Marshaler interface.
func (gt GoTemplateTransformerConfig) MarshalYAML() (any, error) {
	return gt.toMap(), nil
}

func (gt GoTemplateTransformerConfig) toMap() map[string]any {
	result := map[string]any{
		"type":     gt.Type(),
		"template": gt.Template,
	}

	if gt.ContentType != "" {
		result["contentType"] = gt.ContentType
	}

	if gt.MissingKey != "" {
		result["missingKey"] = gt.MissingKey
	}

	return result
}
