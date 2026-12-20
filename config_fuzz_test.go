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
	"os"
	"path/filepath"
	"testing"

	"github.com/hasura/goenvconf"
	"github.com/pb33f/go-yaml"
)

// fuzzSeedConfigs are valid and invalid configs that seed both fuzz targets, in JSON. YAML is a superset of JSON.
var fuzzSeedConfigs = []string{ //nolint:gochecknoglobals
	`{"type":"gotmpl","template":"{{ .a }}"}`,
	`{"type":"gotmpl","contentType":"application/json; charset=utf-8","missingKey":"error","maxOutputSize":64,"template":"{\"a\": {{ .a | toJson }}}"}`,
	`{"type":"gotmpl","contentType":"text/html","template":"<p>{{ .a }}</p>"}`,
	`{"type":"gotmpl","template":"{{ env \"HOME\" }}"}`,
	`{"type":"gotmpl","contentType":"bad; =x","template":"x"}`,
	`{"type":"jmespath","template":{"type":"field","path":"a.b[0]"}}`,
	`{"type":"jmespath","template":{"type":"field","default":{"value":{"k":[1,"x",null]}}}}`,
	`{"type":"jmespath","template":{"type":"field","default":{"env":"FUZZ_UNSET","value":1.5}}}`,
	`{"type":"jmespath","template":{"type":"object","properties":{"a":{"type":"field","path":"x"},"b":{"type":"object","properties":{}}}}}`,
	`{"type":"jmespath","template":{"type":"field","path":"a[*.b"}}`,
	`{"type":"jmespath","template":{"type":"object"}}`,
	`{"type":"jmespath","template":{}}`,
	`{"type":""}`,
	`{"type":"unknown"}`,
	`{}`,
	`null`,
	`[]`,
}

func addFuzzSeeds(f *testing.F, pattern string) {
	f.Helper()

	for _, seed := range fuzzSeedConfigs {
		f.Add([]byte(seed))
	}

	files, err := filepath.Glob(pattern)
	if err != nil {
		f.Fatal(err)
	}

	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			f.Fatal(err)
		}

		f.Add(content)
	}
}

// noEnv keeps fuzzing independent of the environment.
func noEnv(string) (string, error) {
	return "", nil
}

// FuzzTemplateTransformerConfig_JSON checks that any JSON that decodes into a config can be used to create
// a transformer without panicking, and that the config survives a JSON round trip unchanged.
func FuzzTemplateTransformerConfig_JSON(f *testing.F) {
	addFuzzSeeds(f, "testdata/*.json")

	f.Fuzz(func(t *testing.T, data []byte) {
		var config TemplateTransformerConfig

		err := json.Unmarshal(data, &config)
		if err != nil {
			return
		}

		// Errors are expected for invalid configs. Panics are not.
		_, _ = NewTransformerFromConfig("fuzz", config, goenvconf.GetEnvFunc(noEnv))

		encoded, err := json.Marshal(config)
		if err != nil {
			t.Fatalf("failed to encode a decoded config: %v", err)
		}

		var decoded TemplateTransformerConfig

		err = json.Unmarshal(encoded, &decoded)
		if err != nil {
			t.Fatalf("failed to decode the re-encoded config %s: %v", encoded, err)
		}

		if !config.Equal(decoded) {
			t.Fatalf("config changed in a JSON round trip:\ninput:      %s\nre-encoded: %s", data, encoded)
		}
	})
}

// FuzzTemplateTransformerConfig_YAML checks that any YAML that decodes into a config can be used to create
// a transformer without panicking, and that the config survives a YAML round trip unchanged.
func FuzzTemplateTransformerConfig_YAML(f *testing.F) {
	addFuzzSeeds(f, "testdata/*.yaml")

	f.Fuzz(func(t *testing.T, data []byte) {
		var config TemplateTransformerConfig

		err := yaml.Unmarshal(data, &config)
		if err != nil {
			return
		}

		_, _ = NewTransformerFromConfig("fuzz", config, goenvconf.GetEnvFunc(noEnv))

		encoded, err := yaml.Marshal(config)
		if err != nil {
			t.Fatalf("failed to encode a decoded config: %v", err)
		}

		var decoded TemplateTransformerConfig

		err = yaml.Unmarshal(encoded, &decoded)
		if err != nil {
			t.Fatalf("failed to decode the re-encoded config:\n%s\nerror: %v", encoded, err)
		}

		if !config.Equal(decoded) {
			t.Fatalf("config changed in a YAML round trip:\ninput:\n%s\nre-encoded:\n%s", data, encoded)
		}
	})
}
