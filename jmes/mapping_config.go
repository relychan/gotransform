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

package jmes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/hasura/goenvconf"
	"github.com/jmespath-community/go-jmespath"
	"github.com/pb33f/go-yaml"
	"github.com/relychan/goutils"
)

// fieldMappingConfigTypes is the read-only registry of the field mapping config types that can be decoded.
// Supporting a new field mapping type only takes a new entry here.
var fieldMappingConfigTypes = map[FieldMappingType]func() FieldMappingConfigInterface{ //nolint:gochecknoglobals
	FieldMappingTypeField: func() FieldMappingConfigInterface {
		return new(FieldMappingEntryConfig)
	},
	FieldMappingTypeObject: func() FieldMappingConfigInterface {
		return new(FieldMappingObjectConfig)
	},
}

// newFieldMappingConfigOfType returns an empty config of the given field mapping type, to decode into.
func newFieldMappingConfigOfType(
	mappingType FieldMappingType,
) (FieldMappingConfigInterface, error) {
	if mappingType == "" {
		return nil, ErrFieldMappingTypeRequired
	}

	newConfig, ok := fieldMappingConfigTypes[mappingType]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedFieldMappingType, mappingType)
	}

	return newConfig(), nil
}

// FieldMappingConfigInterface abstracts the interface of a field mapping config.
type FieldMappingConfigInterface interface {
	Type() FieldMappingType
	Evaluate(getEnvFunc goenvconf.GetEnvFunc) (FieldMapping, error)
	EvaluateEnv() (FieldMapping, error)
}

// FieldMappingConfig represents a generic field mapping config.
type FieldMappingConfig struct {
	FieldMappingConfigInterface `yaml:",inline"`
}

var jsonNull = []byte("null") //nolint:gochecknoglobals

type rawFieldMappingConfig struct {
	Type FieldMappingType `json:"type" yaml:"type"`
}

// NewFieldMappingConfig creates a new FieldMappingConfig instance.
func NewFieldMappingConfig(inner FieldMappingConfigInterface) FieldMappingConfig {
	return FieldMappingConfig{FieldMappingConfigInterface: inner}
}

// Interface returns the underlying config interface.
func (fm FieldMappingConfig) Interface() FieldMappingConfigInterface {
	return fm.FieldMappingConfigInterface
}

// IsZero checks if the config is empty.
func (fm FieldMappingConfig) IsZero() bool {
	return fm.FieldMappingConfigInterface == nil
}

// Equal checks if this instance equals the target value.
func (fm FieldMappingConfig) Equal(target FieldMappingConfig) bool {
	if fm.FieldMappingConfigInterface == target.FieldMappingConfigInterface {
		return true
	}

	if fm.FieldMappingConfigInterface == nil || target.FieldMappingConfigInterface == nil {
		return false
	}

	return reflect.DeepEqual(fm.FieldMappingConfigInterface, target.FieldMappingConfigInterface)
}

// MarshalJSON implements json.Marshaler.
func (fm FieldMappingConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(fm.FieldMappingConfigInterface)
}

// MarshalYAML implements yaml.Marshaler.
func (fm FieldMappingConfig) MarshalYAML() (any, error) {
	return fm.FieldMappingConfigInterface, nil
}

// UnmarshalJSON implements json.Unmarshaler. Like encoding/json itself, it treats null as a no-op.
func (fm *FieldMappingConfig) UnmarshalJSON(b []byte) error {
	if bytes.Equal(b, jsonNull) {
		return nil
	}

	var temp rawFieldMappingConfig

	err := json.Unmarshal(b, &temp)
	if err != nil {
		return err
	}

	config, err := newFieldMappingConfigOfType(temp.Type)
	if err != nil {
		return err
	}

	err = json.Unmarshal(b, config)
	if err != nil {
		return err
	}

	fm.FieldMappingConfigInterface = config

	return nil
}

// UnmarshalYAML implements the custom behavior for the yaml.Unmarshaler interface.
func (fm *FieldMappingConfig) UnmarshalYAML(value *yaml.Node) error {
	rawConfigType, err := goutils.GetStringValueFromYAMLMap(value, "type")
	if err != nil {
		return err
	}

	if rawConfigType == nil {
		return ErrFieldMappingTypeRequired
	}

	config, err := newFieldMappingConfigOfType(FieldMappingType(*rawConfigType))
	if err != nil {
		return err
	}

	err = value.Load(config)
	if err != nil {
		return err
	}

	fm.FieldMappingConfigInterface = config

	return nil
}

// FieldMappingEntryConfig is the entry config to lookup field values with the specified JMES path.
type FieldMappingEntryConfig struct {
	// Path is a JMESPath expression to find a value in the input data.
	Path *string `json:"path,omitempty" yaml:"path,omitempty"`
	// Default value to be used when no value is found when looking up the value using the path.
	Default *goenvconf.EnvAny `json:"default,omitempty" yaml:"default,omitempty"`
}

var _ FieldMappingConfigInterface = (*FieldMappingEntryConfig)(nil)

// Type returns the type of field mapping config.
func (FieldMappingEntryConfig) Type() FieldMappingType {
	return FieldMappingTypeField
}

// IsZero checks if the config is empty.
func (fm FieldMappingEntryConfig) IsZero() bool {
	return (fm.Path == nil || *fm.Path == "") && fm.Default == nil
}

// Equal checks if this instance equals the target value.
func (fm FieldMappingEntryConfig) Equal(target FieldMappingEntryConfig) bool {
	return goutils.EqualComparablePtr(fm.Path, target.Path) &&
		goutils.DeepEqual(fm.Default, target.Default, false)
}

// MarshalJSON implements the json.Marshaler interface.
func (fm FieldMappingEntryConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(fm.toMap())
}

// MarshalYAML implements the yaml.Marshaler interface.
func (fm FieldMappingEntryConfig) MarshalYAML() (any, error) {
	return fm.toMap(), nil
}

// EvaluateEnv converts the config to the field mapping instance with environment variables.
func (fm FieldMappingEntryConfig) EvaluateEnv() (FieldMapping, error) {
	entry, err := fm.EvaluateEntryEnv()
	if err != nil {
		return FieldMapping{}, err
	}

	return NewFieldMapping(entry), nil
}

// Evaluate converts the config to the field mapping instance with a custom env loader.
func (fm FieldMappingEntryConfig) Evaluate(getEnvFunc goenvconf.GetEnvFunc) (FieldMapping, error) {
	entry, err := fm.EvaluateEntry(getEnvFunc)
	if err != nil {
		return FieldMapping{}, err
	}

	return NewFieldMapping(entry), nil
}

// EvaluateEntry converts the config to the field mapping entry instance with a custom env loader.
func (fm FieldMappingEntryConfig) EvaluateEntry(
	getEnvFunc goenvconf.GetEnvFunc,
) (FieldMappingEntry, error) {
	if fm.IsZero() {
		return FieldMappingEntry{}, ErrFieldMappingEntryRequired
	}

	result := FieldMappingEntry{}

	jPath, err := compileJMESPath(fm.Path)
	if err != nil {
		return FieldMappingEntry{}, err
	}

	result.Path = jPath

	if fm.Default != nil {
		value, err := fm.Default.GetCustom(getEnvFunc)
		if err != nil {
			return FieldMappingEntry{}, err
		}

		result.Default = value
	}

	return result, nil
}

// EvaluateEntryEnv converts the config to the field mapping entry instance.
func (fm FieldMappingEntryConfig) EvaluateEntryEnv() (FieldMappingEntry, error) {
	return fm.EvaluateEntry(goenvconf.GetOSEnv)
}

func (fm FieldMappingEntryConfig) toMap() map[string]any {
	result := map[string]any{
		keyType: fm.Type(),
	}

	if fm.Path != nil {
		result["path"] = *fm.Path
	}

	if fm.Default != nil {
		result["default"] = fm.Default
	}

	return result
}

// FieldMappingObjectConfig represents configurations for the object field mapping.
type FieldMappingObjectConfig struct {
	// Properties of the field mapping object.
	Properties map[string]FieldMappingConfig `json:"properties" yaml:"properties"`
}

var _ FieldMappingConfigInterface = (*FieldMappingObjectConfig)(nil)

// Type returns the type of field mapping config.
func (FieldMappingObjectConfig) Type() FieldMappingType {
	return FieldMappingTypeObject
}

// IsZero checks if the config is empty.
func (fm FieldMappingObjectConfig) IsZero() bool {
	return fm.Properties == nil
}

// Equal checks if this instance equals the target value.
func (fm FieldMappingObjectConfig) Equal(target FieldMappingObjectConfig) bool {
	return goutils.EqualMap(fm.Properties, target.Properties, true)
}

// MarshalJSON implements the json.Marshaler interface.
func (fm FieldMappingObjectConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(fm.toMap())
}

// MarshalYAML implements the yaml.Marshaler interface.
func (fm FieldMappingObjectConfig) MarshalYAML() (any, error) {
	return fm.toMap(), nil
}

// EvaluateEnv converts the config to the field mapping instance with environment variables.
func (fm FieldMappingObjectConfig) EvaluateEnv() (FieldMapping, error) {
	return fm.Evaluate(goenvconf.GetOSEnv)
}

// Evaluate converts the config to the field mapping instance.
func (fm FieldMappingObjectConfig) Evaluate(getEnvFunc goenvconf.GetEnvFunc) (FieldMapping, error) {
	if fm.IsZero() {
		return FieldMapping{}, ErrFieldMappingObjectRequired
	}

	result := FieldMappingObject{
		Properties: make(map[string]FieldMapping),
	}

	// Sorted, so that the first invalid property reported is the same on every run.
	for _, key := range slices.Sorted(maps.Keys(fm.Properties)) {
		fieldConfig := fm.Properties[key]
		if fieldConfig.FieldMappingConfigInterface == nil {
			return FieldMapping{}, fmt.Errorf("%s: %w", key, ErrFieldMappingEntryRequired)
		}

		field, err := fieldConfig.Evaluate(getEnvFunc)
		if err != nil {
			return FieldMapping{}, fmt.Errorf("%s: %w", key, err)
		}

		result.Properties[key] = field
	}

	return NewFieldMapping(result), nil
}

func (fm FieldMappingObjectConfig) toMap() map[string]any {
	result := map[string]any{
		keyType: fm.Type(),
	}

	// Omit nil properties: YAML would encode them as {}, which decodes to a valid empty object
	// while nil properties are invalid.
	if fm.Properties != nil {
		result["properties"] = fm.Properties
	}

	return result
}

// FieldMappingEntryStringConfig is the entry config to lookup string values with the specified JMES path.
type FieldMappingEntryStringConfig struct {
	// Path is a JMESPath expression to find a value in the input data.
	Path *string `json:"path,omitempty" yaml:"path,omitempty"`
	// Default value to be used when no value is found when looking up the value using the path.
	Default *goenvconf.EnvString `json:"default,omitempty" yaml:"default,omitempty"`
}

var _ FieldMappingConfigInterface = (*FieldMappingEntryStringConfig)(nil)

// Type returns the type of field mapping config.
func (FieldMappingEntryStringConfig) Type() FieldMappingType {
	return FieldMappingTypeField
}

// IsZero checks if the config is empty.
func (fm FieldMappingEntryStringConfig) IsZero() bool {
	return (fm.Path == nil || *fm.Path == "") && fm.Default == nil
}

// Equal checks if this instance equals the target value.
func (fm FieldMappingEntryStringConfig) Equal(target FieldMappingEntryStringConfig) bool {
	return goutils.EqualComparablePtr(fm.Path, target.Path) &&
		goutils.EqualPtr(fm.Default, target.Default)
}

// MarshalJSON implements the json.Marshaler interface.
func (fm FieldMappingEntryStringConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(fm.toMap())
}

// MarshalYAML implements the yaml.Marshaler interface.
func (fm FieldMappingEntryStringConfig) MarshalYAML() (any, error) {
	return fm.toMap(), nil
}

// EvaluateEnv converts the config to the field mapping instance with environment variables.
func (fm FieldMappingEntryStringConfig) EvaluateEnv() (FieldMapping, error) {
	return fm.Evaluate(goenvconf.GetOSEnv)
}

// Evaluate converts the config to the field mapping instance.
func (fm FieldMappingEntryStringConfig) Evaluate(
	getEnvFunc goenvconf.GetEnvFunc,
) (FieldMapping, error) {
	inner, err := fm.EvaluateString(getEnvFunc)
	if err != nil {
		return FieldMapping{}, err
	}

	return NewFieldMapping(inner), nil
}

// EvaluateString converts the config to the field mapping instance.
func (fm FieldMappingEntryStringConfig) EvaluateString(
	getEnvFunc goenvconf.GetEnvFunc,
) (FieldMappingEntryString, error) {
	if fm.IsZero() {
		return FieldMappingEntryString{}, ErrFieldMappingEntryRequired
	}

	result := FieldMappingEntryString{}

	jPath, err := compileJMESPath(fm.Path)
	if err != nil {
		return FieldMappingEntryString{}, err
	}

	result.Path = jPath

	if fm.Default != nil {
		value, err := fm.Default.GetCustom(getEnvFunc)
		if err != nil {
			return FieldMappingEntryString{}, err
		}

		result.Default = &value
	}

	return result, nil
}

func (fm FieldMappingEntryStringConfig) toMap() map[string]any {
	result := map[string]any{
		keyType: fm.Type(),
	}

	if fm.Path != nil {
		result["path"] = *fm.Path
	}

	if fm.Default != nil {
		result["default"] = fm.Default
	}

	return result
}

// compileJMESPath compiles the path of a field mapping config. An empty path returns nil.
func compileJMESPath(path *string) (jmespath.JMESPath, error) {
	if path == nil || *path == "" {
		return nil, nil
	}

	result, err := jmespath.Compile(*path)
	if err != nil {
		return nil, fmt.Errorf("%w %q: %w", ErrInvalidJMESPath, *path, err)
	}

	return result, nil
}
