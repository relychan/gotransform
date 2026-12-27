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
	"errors"
	"os"

	"github.com/hasura/goenvconf"
)

// Option customizes how a GoTemplateTransformer is created.
type Option func(*transformerOptions)

type transformerOptions struct {
	getEnvFunc goenvconf.GetEnvFunc
}

// WithGetEnvFunc sets the function that the env and expandenv template functions read variables with.
// It defaults to the process environment, and is only used if the config sets AllowUnsafeFunctions.
//
// Variables are read on every Transform call, so getEnvFunc must be safe for concurrent use.
// Unset variables are empty strings, and any other error of getEnvFunc stops the execution.
func WithGetEnvFunc(getEnvFunc goenvconf.GetEnvFunc) Option {
	return func(options *transformerOptions) {
		if getEnvFunc != nil {
			options.getEnvFunc = getEnvFunc
		}
	}
}

// templateEnv returns the env template function.
func templateEnv(getEnvFunc goenvconf.GetEnvFunc) func(string) (string, error) {
	return func(name string) (string, error) {
		value, err := getEnvFunc(name)
		if errors.Is(err, goenvconf.ErrEnvironmentVariableValueRequired) {
			// Same as the sprig function, so templates can fall back with the default function.
			return "", nil
		}

		return value, err
	}
}

// templateExpandEnv returns the expandenv template function.
func templateExpandEnv(getEnvFunc goenvconf.GetEnvFunc) func(string) (string, error) {
	getEnv := templateEnv(getEnvFunc)

	return func(input string) (string, error) {
		var firstErr error

		result := os.Expand(input, func(name string) string {
			if firstErr != nil {
				return ""
			}

			value, err := getEnv(name)
			if err != nil {
				firstErr = err
			}

			return value
		})

		if firstErr != nil {
			return "", firstErr
		}

		return result, nil
	}
}
