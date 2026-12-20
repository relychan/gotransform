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
	"testing"

	"github.com/hasura/goenvconf"
)

// benchmarkInput is a small API-like response, decoded the way callers decode JSON input.
const benchmarkInput = `{
  "user": {
    "id": 42,
    "name": "Ada Lovelace",
    "email": "ada@example.com",
    "posts": [
      { "id": 1, "title": "Notes on the Analytical Engine", "tags": ["math", "computing"] },
      { "id": 2, "title": "Sketch of the Analytical Engine", "tags": ["computing"] },
      { "id": 3, "title": "On Bernoulli numbers", "tags": ["math"] }
    ]
  }
}`

// Run with: go test -run '^$' -bench . -benchmem.
func BenchmarkTransform(b *testing.B) {
	var input any

	err := json.Unmarshal([]byte(benchmarkInput), &input)
	if err != nil {
		b.Fatal(err)
	}

	testCases := []struct {
		Name   string
		Config string
	}{
		{
			Name:   "jmespath_field",
			Config: `{"type":"jmespath","template":{"type":"field","path":"user.name"}}`,
		},
		{
			Name: "jmespath_object",
			Config: `{"type":"jmespath","template":{"type":"object","properties":{
				"id":{"type":"field","path":"user.id"},
				"name":{"type":"field","path":"user.name"},
				"titles":{"type":"field","path":"user.posts[*].title"},
				"mathPosts":{"type":"field","path":"user.posts[?contains(tags, 'math')].id"},
				"author":{"type":"object","properties":{
					"email":{"type":"field","path":"user.email"}
				}}
			}}}`,
		},
		{
			// The path misses, so every call returns a copy of the map default.
			Name: "jmespath_map_default",
			Config: `{"type":"jmespath","template":{"type":"field","path":"user.settings",
				"default":{"value":{"theme":"dark","languages":["en","fr"],"notifications":{"email":true}}}}}`,
		},
		{
			Name:   "gotmpl_text",
			Config: `{"type":"gotmpl","template":"{{ .user.name }} wrote {{ len .user.posts }} posts: {{ range .user.posts }}{{ .title }}; {{ end }}"}`,
		},
		{
			Name: "gotmpl_json",
			Config: `{"type":"gotmpl","contentType":"application/json",
				"template":"{\"name\": {{ .user.name | toJson }}, \"titles\": [{{ range $i, $p := .user.posts }}{{ if $i }},{{ end }}{{ $p.title | toJson }}{{ end }}]}"}`,
		},
		{
			Name:   "gotmpl_html",
			Config: `{"type":"gotmpl","contentType":"text/html","template":"<ul>{{ range .user.posts }}<li>{{ .title }}</li>{{ end }}</ul>"}`,
		},
	}

	for _, tc := range testCases {
		b.Run(tc.Name, func(b *testing.B) {
			var config TemplateTransformerConfig

			err := json.Unmarshal([]byte(tc.Config), &config)
			if err != nil {
				b.Fatal(err)
			}

			transformer, err := NewTransformerFromConfig(tc.Name, config, goenvconf.GetOSEnv)
			if err != nil {
				b.Fatal(err)
			}

			ctx := b.Context()

			b.ReportAllocs()

			for b.Loop() {
				_, err := transformer.Transform(ctx, input)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
