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

// Option customizes how NewTransformerFromConfig creates a transformer.
type Option func(*transformerOptions)

type transformerOptions struct {
	unsafeTemplateFunctions bool
}

// WithUnsafeTemplateFunctions enables the Go template functions that reach outside the template input:
// env, expandenv and getHostByName. They can expose secrets and leak data through DNS lookups,
// so only use this option with trusted templates.
//
// env and expandenv read variables with the getEnvFunc argument of NewTransformerFromConfig
// on every Transform call, so it must be safe for concurrent use.
// The option has no effect on other transformer types.
func WithUnsafeTemplateFunctions() Option {
	return func(options *transformerOptions) {
		options.unsafeTemplateFunctions = true
	}
}
