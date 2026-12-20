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
	"fmt"

	"github.com/pb33f/go-yaml"
	"github.com/relychan/gotransform/gotmpl"
	"github.com/relychan/gotransform/jmes"
	"github.com/relychan/gotransform/transformtypes"
	"github.com/relychan/goutils"
)

// TemplateTransformerConfig represents configurations for transforming data.
type TemplateTransformerConfig struct {
	transformtypes.TemplateTransformerConfig `yaml:",inline"`
}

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

	switch c := j.TemplateTransformerConfig.(type) {
	case *gotmpl.GoTemplateTransformerConfig:
		return goutils.DeepEqual(c, target.TemplateTransformerConfig, true)
	case *jmes.JMESTransformerConfig:
		return goutils.DeepEqual(c, target.TemplateTransformerConfig, true)
	default:
		return false
	}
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

// UnmarshalJSON implements json.Unmarshaler.
func (j *TemplateTransformerConfig) UnmarshalJSON(b []byte) error {
	var temp rawTemplateTransformerConfig

	err := json.Unmarshal(b, &temp)
	if err != nil {
		return err
	}

	var config transformtypes.TemplateTransformerConfig

	switch temp.Type {
	case "":
		return transformtypes.ErrTransformerTypeRequired
	case transformtypes.TransformTemplateGo:
		config = new(gotmpl.GoTemplateTransformerConfig)
	case transformtypes.TransformTemplateJMESPath:
		config = new(jmes.JMESTransformerConfig)
	default:
		return fmt.Errorf("%w: %s", transformtypes.ErrUnsupportedTransformerType, temp.Type)
	}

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

	if rawConfigType == nil || *rawConfigType == "" {
		return transformtypes.ErrTransformerTypeRequired
	}

	var config transformtypes.TemplateTransformerConfig

	switch transformtypes.TransformTemplateType(*rawConfigType) {
	case transformtypes.TransformTemplateGo:
		config = new(gotmpl.GoTemplateTransformerConfig)
	case transformtypes.TransformTemplateJMESPath:
		config = new(jmes.JMESTransformerConfig)
	default:
		return fmt.Errorf("%w: %s", transformtypes.ErrUnsupportedTransformerType, *rawConfigType)
	}

	err = value.Load(config)
	if err != nil {
		return err
	}

	j.TemplateTransformerConfig = config

	return nil
}
