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
	"fmt"

	"github.com/hasura/goenvconf"
	"github.com/relychan/gotransform/gotmpl"
	"github.com/relychan/gotransform/jmes"
	"github.com/relychan/gotransform/transformtypes"
)

// transformerType describes a transformer type: how to create its config for decoding and how to build its transformer.
type transformerType struct {
	newConfig      func() transformtypes.TemplateTransformerConfig
	newTransformer func(
		name string,
		config transformtypes.TemplateTransformerConfig,
		getEnvFunc goenvconf.GetEnvFunc,
		options transformerOptions,
	) (TemplateTransformer, error)
}

// transformerTypes is the read-only registry of the supported transformer types.
// Supporting a new transformer type only takes a new entry here.
var transformerTypes = map[transformtypes.TransformTemplateType]transformerType{ //nolint:gochecknoglobals
	transformtypes.TransformTemplateGo: newTransformerType(
		func(
			name string,
			config *gotmpl.GoTemplateTransformerConfig,
			getEnvFunc goenvconf.GetEnvFunc,
			options transformerOptions,
		) (TemplateTransformer, error) {
			var opts []gotmpl.Option

			if options.unsafeTemplateFunctions {
				opts = append(opts, gotmpl.WithUnsafeFunctions(getEnvFunc))
			}

			transformer, err := gotmpl.NewGoTemplateTransformer(name, config, opts...)
			if err != nil {
				// Return an untyped nil: a nil *GoTemplateTransformer in the interface would not equal nil.
				return nil, err
			}

			return transformer, nil
		},
	),
	transformtypes.TransformTemplateJMESPath: newTransformerType(
		func(
			_ string,
			config *jmes.JMESTransformerConfig,
			getEnvFunc goenvconf.GetEnvFunc,
			_ transformerOptions,
		) (TemplateTransformer, error) {
			fieldMapping, err := config.Template.Evaluate(getEnvFunc)
			if err != nil {
				return nil, err
			}

			return jmes.NewJMESTemplateTransformer(fieldMapping), nil
		},
	),
}

// newTransformerType creates the registry entry of a transformer type from the function that builds its transformer.
// The config type C is a pointer to the config struct T, such as *gotmpl.GoTemplateTransformerConfig.
func newTransformerType[T any, C interface {
	*T
	transformtypes.TemplateTransformerConfig
}](
	build func(
		name string,
		config C,
		getEnvFunc goenvconf.GetEnvFunc,
		options transformerOptions,
	) (TemplateTransformer, error),
) transformerType {
	return transformerType{
		newConfig: func() transformtypes.TemplateTransformerConfig {
			return C(new(T))
		},
		newTransformer: func(
			name string,
			config transformtypes.TemplateTransformerConfig,
			getEnvFunc goenvconf.GetEnvFunc,
			options transformerOptions,
		) (TemplateTransformer, error) {
			typedConfig, ok := config.(C)
			if !ok {
				return nil, fmt.Errorf(
					"%w: %s config of Go type %T",
					transformtypes.ErrUnsupportedTransformerType,
					config.Type(),
					config,
				)
			}

			return build(name, typedConfig, getEnvFunc, options)
		},
	}
}

// lookupTransformerType returns the registry entry of a transformer type.
func lookupTransformerType(
	configType transformtypes.TransformTemplateType,
) (transformerType, error) {
	if configType == "" {
		return transformerType{}, transformtypes.ErrTransformerTypeRequired
	}

	entry, ok := transformerTypes[configType]
	if !ok {
		return transformerType{}, fmt.Errorf(
			"%w: %s",
			transformtypes.ErrUnsupportedTransformerType,
			configType,
		)
	}

	return entry, nil
}
