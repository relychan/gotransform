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
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/pb33f/go-yaml"
	"github.com/relychan/gotransform/transformtypes"
	"github.com/relychan/goutils"
)

// TemplateTransformerConfig represents configurations for transforming data.
type TemplateTransformerConfig struct {
	transformtypes.TemplateTransformerConfig `yaml:",inline"`
}

var jsonNull = []byte("null") //nolint:gochecknoglobals

type rawTemplateTransformerConfig struct {
	Type transformtypes.TransformTemplateType `json:"type" yaml:"type"`
}

// Interface returns the inner config, e.g. *gotmpl.GoTemplateTransformerConfig or *jmes.JMESTransformerConfig.
func (j TemplateTransformerConfig) Interface() transformtypes.TemplateTransformerConfig {
	return j.TemplateTransformerConfig
}

// IsZero checks if the config is empty.
func (j TemplateTransformerConfig) IsZero() bool {
	return j.TemplateTransformerConfig == nil || j.Type() == ""
}

// Equal checks if this instance equals the target value.
func (j TemplateTransformerConfig) Equal(target TemplateTransformerConfig) bool {
	if j.TemplateTransformerConfig == target.TemplateTransformerConfig {
		return true
	}

	if j.TemplateTransformerConfig == nil || target.TemplateTransformerConfig == nil {
		return false
	}

	return reflect.DeepEqual(j.TemplateTransformerConfig, target.TemplateTransformerConfig)
}

// Validate checks if the config is valid.
// It shadows the promoted method so a zero config returns an error instead of panicking.
func (j TemplateTransformerConfig) Validate() error {
	if j.TemplateTransformerConfig == nil {
		return transformtypes.ErrTransformerConfigRequired
	}

	return j.TemplateTransformerConfig.Validate()
}

// MarshalJSON implements json.Marshaler.
func (j TemplateTransformerConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(j.TemplateTransformerConfig)
}

// MarshalYAML implements yaml.Marshaler.
func (j TemplateTransformerConfig) MarshalYAML() (any, error) {
	return j.TemplateTransformerConfig, nil
}

// UnmarshalJSON implements json.Unmarshaler. Like encoding/json itself, it treats null as a no-op.
func (j *TemplateTransformerConfig) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, jsonNull) {
		return nil
	}

	var temp rawTemplateTransformerConfig

	err := json.Unmarshal(b, &temp)
	if err != nil {
		return err
	}

	entry, err := lookupTransformerType(temp.Type)
	if err != nil {
		return err
	}

	config := entry.newConfig()

	err = json.Unmarshal(b, config)
	if err != nil {
		return err
	}

	j.TemplateTransformerConfig = config

	return nil
}

// UnmarshalYAML implements the custom behavior for the yaml.Unmarshaler interface.
func (j *TemplateTransformerConfig) UnmarshalYAML(value *yaml.Node) error {
	rawConfigType, err := goutils.GetStringValueFromYAMLMap(value, "type")
	if err != nil {
		return err
	}

	if rawConfigType == nil {
		return transformtypes.ErrTransformerTypeRequired
	}

	entry, err := lookupTransformerType(transformtypes.TransformTemplateType(*rawConfigType))
	if err != nil {
		return err
	}

	config := entry.newConfig()

	err = value.Load(config)
	if err != nil {
		return err
	}

	j.TemplateTransformerConfig = config

	return nil
}
