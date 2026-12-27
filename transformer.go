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

// Package gotransform implements the universal template transformer.
package gotransform

import (
	"context"

	"github.com/hasura/goenvconf"
	"github.com/relychan/gotransform/transformtypes"
	"github.com/relychan/goutils"
)

// TemplateTransformer abstracts the interface to transform data.
type TemplateTransformer interface {
	goutils.IsZeroer
	// Type returns the transform template type of this instance.
	Type() transformtypes.TransformTemplateType
	// Transform processes and injects data into the template to transform data.
	// It returns ctx.Err() if ctx is done before or, where the transformer supports it, during the transformation.
	Transform(ctx context.Context, data any) (any, error)
}

// NewTransformerFromConfig creates a template transformer from configuration.
func NewTransformerFromConfig(
	name string,
	config TemplateTransformerConfig,
	getEnvFunc goenvconf.GetEnvFunc,
	opts ...Option,
) (TemplateTransformer, error) {
	err := config.Validate()
	if err != nil {
		return nil, err
	}

	entry, err := lookupTransformerType(config.Type())
	if err != nil {
		return nil, err
	}

	var options transformerOptions

	for _, opt := range opts {
		opt(&options)
	}

	return entry.newTransformer(name, config.Interface(), getEnvFunc, options)
}
