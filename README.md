# gotransform

gotransform reshapes data, such as an API response, using a template defined in a JSON or YAML config. It has two kinds of templates:

- **`jmespath`**: map fields from the input with [JMESPath](https://jmespath.site) expressions (JMESPath Community Edition), with optional defaults.
- **`gotmpl`**: render a [Go template](https://pkg.go.dev/text/template) with [sprig](https://masterminds.github.io/sprig/) functions, optionally parsing the output as JSON.

Both kinds share one config type and one interface, so callers can switch between them in config without code changes.

## Installation

```sh
go get github.com/relychan/gotransform
```

Requires Go 1.27.5 or later.

## Quick start

Decode a config, create a transformer, and call `Transform` with your data:

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hasura/goenvconf"
	"github.com/relychan/gotransform"
)

func main() {
	rawConfig := []byte(`{
  "type": "jmespath",
  "template": {
    "type": "object",
    "properties": {
      "id": { "type": "field", "path": "user.id" },
      "titles": { "type": "field", "path": "user.posts[*].title" },
      "source": { "type": "field", "default": { "value": "api" } }
    }
  }
}`)

	var config gotransform.TemplateTransformerConfig

	err := json.Unmarshal(rawConfig, &config)
	if err != nil {
		log.Fatal(err)
	}

	// Create the transformer once and reuse it: templates and JMESPath expressions are compiled here.
	transformer, err := gotransform.NewTransformerFromConfig("user", config, goenvconf.GetOSEnv)
	if err != nil {
		log.Fatal(err)
	}

	var input any

	err = json.Unmarshal([]byte(`{
  "user": {
    "id": 42,
    "posts": [{ "title": "Hello" }, { "title": "World" }]
  }
}`), &input)
	if err != nil {
		log.Fatal(err)
	}

	result, err := transformer.Transform(context.Background(), input)
	if err != nil {
		log.Fatal(err)
	}

	output, _ := json.Marshal(result)
	fmt.Println(string(output))
	// {"id":42,"source":"api","titles":["Hello","World"]}
}
```

`NewTransformerFromConfig` validates the config, compiles it, and resolves environment variables (see [Defaults from environment variables](#defaults-from-environment-variables)). The `name` argument names the Go template in error messages.

### Cancellation

`Transform` takes a `context.Context`. If the context is already done, `Transform` returns `ctx.Err()` without doing any work. Pass a request's context to stop transforming data for a client that has gone away:

- Go templates also stop during execution: the next write to the output after the context is done fails, and the returned error wraps `ctx.Err()`, so `errors.Is(err, context.Canceled)` works. A loop that writes nothing cannot be stopped until its next write.
- JMESPath evaluation cannot be interrupted once it starts, so the context is only checked before it.

## JMESPath templates

A `jmespath` config has a `template` built from two kinds of mappings, which nest freely:

| `type`   | Fields                                  | Result                                               |
| -------- | --------------------------------------- | ---------------------------------------------------- |
| `field`  | `path` (JMESPath expression), `default` | The value at `path`, or `default` if it is missing or null. |
| `object` | `properties` (name to mapping)          | An object with each property evaluated against the same input. |

A `field` needs at least one of `path` or `default`. A `field` with only a `default` sets a constant, like `source` in the quick start.

The template can also be a single `field`, which returns the value directly:

```yaml
type: jmespath
template:
  type: field
  path: data.authors
```

The input should be decoded JSON or YAML data: `map[string]any`, `[]any`, and scalars.

### Defaults from environment variables

A `default` takes either a literal `value`, an `env` variable name, or both:

```json
{
  "type": "jmespath",
  "template": {
    "type": "field",
    "path": "region",
    "default": { "env": "DEFAULT_REGION", "value": "us-east-1" }
  }
}
```

- If the variable is set and not empty, its value is used. Values that look like JSON, booleans, or numbers are decoded, so `DEFAULT_REGION=["a","b"]` gives a list.
- Otherwise `value` is used.
- Variables are read once, when the transformer is created, not on every `Transform` call.

The third argument of `NewTransformerFromConfig` decides where variables come from. Pass `goenvconf.GetOSEnv` for the process environment, or your own function, for example to read from a secret store or to keep tests deterministic:

```go
getEnv := func(name string) (string, error) {
	return map[string]string{"DEFAULT_REGION": "eu-west-1"}[name], nil
}

transformer, err := gotransform.NewTransformerFromConfig("region", config, getEnv)
```

With this config, `Transform(ctx, map[string]any{})` returns `"eu-west-1"`, and `Transform(ctx, map[string]any{"region": "ap-southeast-1"})` returns `"ap-southeast-1"`.

## Go templates

A `gotmpl` config has these fields:

| Field         | Required | Description |
| ------------- | -------- | ----------- |
| `template`    | yes      | Go template source. The input passed to `Transform` is the template's `.`. |
| `contentType` | no       | Decides how the output is produced (see below). Parameters such as `; charset=utf-8` are ignored. |
| `missingKey`  | no       | What happens when the template reads a map key that does not exist: `default`, `zero`, or `error` (see below). |
| `maxOutputSize` | no     | Maximum output size in bytes. Execution stops with an error at the write that would exceed it. `0` or unset means no limit. |
| `allowUnsafeFunctions` | no | Enables the `env`, `expandenv`, and `getHostByName` functions (see [Enabling unsafe functions](#enabling-unsafe-functions)). Defaults to `false`. |

How `contentType` changes the output:

- `application/json`: the rendered text is parsed as JSON, and `Transform` returns the decoded value (`map[string]any`, `[]any`, and so on).
- `text/html`: the template runs with [`html/template`](https://pkg.go.dev/html/template), which escapes values for HTML. `Transform` returns a `string`.
- Anything else, or empty: the template runs with `text/template` and `Transform` returns a `string`.

How `missingKey` handles a missing map key:

- `default` (or empty): text templates print `<no value>`; HTML templates print nothing.
- `zero`: prints the zero value of the map's element type. For `map[string]any` input this is nil, which still prints `<no value>`.
- `error`: `Transform` returns an error naming the missing key.

Use `error` for JSON output. Otherwise a missing value leaves `<no value>` in the output, and the JSON parse then fails with an unclear error.

### Limiting output size

Set `maxOutputSize` when templates or their input are not fully trusted, so a runaway loop cannot build unbounded output:

```yaml
type: gotmpl
maxOutputSize: 1048576 # 1 MiB
template: "{{ range .items }}{{ .name }}\n{{ end }}"
```

When the output would grow past the limit, execution stops and `Transform` returns an error that matches `errors.Is(err, gotmpl.ErrMaxOutputSizeExceeded)`. The limit is checked as output is written, so a single value that a template function builds in memory, such as the result of sprig's `repeat`, is fully built before it is rejected.

### Producing JSON

When building JSON, pass values through sprig's `toJson` function so quotes and special characters are escaped:

```yaml
type: gotmpl
contentType: application/json
missingKey: error
template: |
  {
    "fullName": {{ printf "%s %s" .firstName .lastName | toJson }},
    "tags": {{ .tags | toJson }}
  }
```

With the input `{"firstName": "Ada", "lastName": "\"Lovelace\"", "tags": ["math", "computing"]}`, `Transform` returns a `map[string]any`:

```json
{ "fullName": "Ada \"Lovelace\"", "tags": ["math", "computing"] }
```

If `lastName` is missing, `Transform` returns:

```
failed to execute template: template: profile:2:43: executing "profile" at <.lastName>: map has no entry for key "lastName"
```

### Template functions

All [sprig functions](https://masterminds.github.io/sprig/) are available except these three, which reach outside the input data and are disabled by default:

- `env` and `expandenv`, which read process environment variables and could expose secrets.
- `getHostByName`, which makes DNS lookups that could leak data.

Using one of them makes `NewTransformerFromConfig` return a `function "env" not defined` error. To use an environment value in a template, add it to the data you pass to `Transform`, or enable the unsafe functions.

#### Enabling unsafe functions

Set `allowUnsafeFunctions` to enable all three functions:

```yaml
type: gotmpl
allowUnsafeFunctions: true
template: '{{ env "REGION" | default "us-east-1" }}'
```

Anyone who can edit the config can turn this on, so it does not protect against untrusted configs. If you load configs from untrusted sources, reject those that set `allowUnsafeFunctions` before creating the transformer.

- `env` and `expandenv` read variables with the function passed as the third argument of `NewTransformerFromConfig`. Pass your own function to limit which variables templates can read.
- An unset variable is an empty string. Any other error from that function makes `Transform` fail.
- Variables are read on every `Transform` call, unlike JMESPath defaults, so the function must be safe for concurrent use.

When creating the transformer directly, pass `gotmpl.WithGetEnvFunc(getEnv)` to set that function. It defaults to the process environment.

## Loading YAML configs

Decode YAML with [`github.com/pb33f/go-yaml`](https://github.com/pb33f/go-yaml). The config types' YAML decoding is written for that library, and other YAML libraries won't call it.

```go
import "github.com/pb33f/go-yaml"

var config gotransform.TemplateTransformerConfig

err := yaml.Unmarshal(rawYAML, &config)
```

Configs can also be written back with `json.Marshal` or `yaml.Marshal`, and decoding the result gives back the same config.

## Using a transformer directly

If the template kind is fixed in code, create that transformer directly instead of going through a config:

```go
import "github.com/relychan/gotransform/gotmpl"

transformer, err := gotmpl.NewGoTemplateTransformer("greeting", &gotmpl.GoTemplateTransformerConfig{
	ContentType: "text/html",
	Template:    `<p>Hello, {{ .name }}</p>`,
})
if err != nil {
	return err
}

result, err := transformer.Transform(ctx, map[string]any{"name": "<script>"})
// result: "<p>Hello, &lt;script&gt;</p>"
```

For JMESPath, build a `jmes.FieldMappingConfig`, call its `Evaluate(getEnvFunc)` method, and pass the result to `jmes.NewJMESTemplateTransformer`.

## Errors

Config errors wrap sentinel errors that you can check with `errors.Is`:

| Error | When |
| ----- | ---- |
| `transformtypes.ErrTransformerConfigRequired` | The config is empty. |
| `transformtypes.ErrTransformerTypeRequired` | The config has no `type`. |
| `transformtypes.ErrUnsupportedTransformerType` | `type` is not `jmespath` or `gotmpl`. |
| `transformtypes.ErrTemplateContentRequired` | `template` is empty. |
| `gotmpl.ErrUnsupportedMissingKeyOption` | `missingKey` is not `default`, `zero`, or `error`. |
| `gotmpl.ErrInvalidMaxOutputSize` | `maxOutputSize` is negative. |
| `jmes.ErrFieldMappingTypeRequired` | A JMESPath mapping has no `type`. |
| `jmes.ErrUnsupportedFieldMappingType` | A JMESPath mapping's `type` is not `field` or `object`. |
| `jmes.ErrInvalidJMESPath` | A `path` is not a valid JMESPath expression. The error includes the expression. |
| `jmes.ErrFieldMappingEntryRequired` | A `field` has neither `path` nor `default`. |
| `jmes.ErrFieldMappingObjectRequired` | An `object` has no `properties`. |

## JSON schema

[`jsonschema/gotransform.schema.json`](jsonschema/gotransform.schema.json) describes the config format. Point your editor at it for autocompletion and validation.

In JSON, add a `$schema` key. The config decoder ignores it:

```json
{
  "$schema": "https://raw.githubusercontent.com/relychan/gotransform/main/jsonschema/gotransform.schema.json",
  "type": "gotmpl",
  "template": "{{ .name }}"
}
```

In YAML, with the [YAML language server](https://github.com/redhat-developer/yaml-language-server), add a comment:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/relychan/gotransform/main/jsonschema/gotransform.schema.json
type: gotmpl
template: "{{ .name }}"
```

## Development

```sh
make test              # run tests with the race detector and coverage
make lint              # run golangci-lint
make format            # format the code
make bench             # run the Transform benchmarks
make fuzz              # fuzz the JSON and YAML config decoders, 1 minute each (FUZZTIME=5m to change)
make build-jsonschema  # regenerate jsonschema/gotransform.schema.json (needs network access)
```

`make build-jsonschema` downloads the JSON schema of [goenvconf](https://github.com/hasura/goenvconf) types for the goenvconf version in `go.mod`. CI fails if the committed schema is out of date, so run it after changing config types or upgrading goenvconf.

## License

[Apache License 2.0](LICENSE)
