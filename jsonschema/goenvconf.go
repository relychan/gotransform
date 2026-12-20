package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/relychan/jsonschema"
)

const (
	goenvconfModulePath = "github.com/hasura/goenvconf"
	// goenvconfSchemaURL is the JSON schema that goenvconf publishes for its types, by version.
	goenvconfSchemaURL  = "https://raw.githubusercontent.com/hasura/goenvconf/%s/jsonschema/goenvconf.schema.json"
	definitionRefPrefix = "#/$defs/"
	downloadTimeout     = 30 * time.Second
	maxSchemaSize       = 4 << 20
)

var (
	errBuildInfoUnavailable    = errors.New("build info is not available")
	errGoenvconfNotResolvable  = errors.New("cannot resolve the published goenvconf schema")
	errGoenvconfSchemaNotFound = errors.New("goenvconf schema not found")
	errDefinitionNotFound      = errors.New("definition is referenced but not defined")
)

// mergeGoenvconfSchema replaces the reflected definitions of goenvconf types with the schema that goenvconf publishes.
// The reflector cannot describe these types correctly: they have custom JSON decoding and no jsonschema tags.
func mergeGoenvconfSchema(ctx context.Context, target *jsonschema.Schema) error {
	version, err := goenvconfVersion()
	if err != nil {
		return err
	}

	source, err := downloadGoenvconfSchema(ctx, version)
	if err != nil {
		return err
	}

	merged, err := mergeDefinitions(target, source)
	if err != nil {
		return fmt.Errorf("failed to merge goenvconf %s schema: %w", version, err)
	}

	_, _ = fmt.Fprintf(
		os.Stderr,
		"merged goenvconf %s definitions: %s\n",
		version,
		strings.Join(merged, ", "),
	)

	return nil
}

// goenvconfVersion returns the version of goenvconf compiled into this program,
// so that the downloaded schema matches the types the reflector saw.
func goenvconfVersion() (string, error) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "", errBuildInfoUnavailable
	}

	for _, dep := range info.Deps {
		if dep.Path != goenvconfModulePath {
			continue
		}

		if dep.Replace != nil {
			return "", fmt.Errorf(
				"%w: %s is replaced by %s",
				errGoenvconfNotResolvable,
				goenvconfModulePath,
				dep.Replace.Path,
			)
		}

		return dep.Version, nil
	}

	return "", fmt.Errorf(
		"%w: %s is not a dependency",
		errGoenvconfNotResolvable,
		goenvconfModulePath,
	)
}

func downloadGoenvconfSchema(ctx context.Context, version string) (*jsonschema.Schema, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()

	url := fmt.Sprintf(goenvconfSchemaURL, version)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download %s: %w", url, err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"%w: GET %s returned %s",
			errGoenvconfSchemaNotFound,
			url,
			resp.Status,
		)
	}

	var schema jsonschema.Schema

	err = json.NewDecoder(io.LimitReader(resp.Body, maxSchemaSize)).Decode(&schema)
	if err != nil {
		return nil, fmt.Errorf("failed to decode %s: %w", url, err)
	}

	if len(schema.Definitions) == 0 {
		return nil, fmt.Errorf("%w: %s has no definitions", errGoenvconfSchemaNotFound, url)
	}

	return &schema, nil
}

// mergeDefinitions copies the source definitions that target already uses into target,
// together with the source definitions they reference. It returns the names of the copied definitions.
func mergeDefinitions(target, source *jsonschema.Schema) ([]string, error) {
	var queue []string

	for name := range target.Definitions {
		if _, ok := source.Definitions[name]; ok {
			queue = append(queue, name)
		}
	}

	merged := map[string]bool{}

	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]

		if merged[name] {
			continue
		}

		def, ok := source.Definitions[name]
		if !ok {
			return nil, fmt.Errorf("%w: %s", errDefinitionNotFound, name)
		}

		refs, err := definitionRefs(def)
		if err != nil {
			return nil, err
		}

		target.Definitions[name] = def
		merged[name] = true

		queue = append(queue, refs...)
	}

	names := make([]string, 0, len(merged))

	for name := range merged {
		names = append(names, name)
	}

	slices.Sort(names)

	return names, nil
}

// definitionRefs returns the names of the local definitions that schema references with $ref.
func definitionRefs(schema *jsonschema.Schema) ([]string, error) {
	raw, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}

	var value any

	err = json.Unmarshal(raw, &value)
	if err != nil {
		return nil, err
	}

	var refs []string

	var walk func(value any)

	walk = func(value any) {
		switch v := value.(type) {
		case map[string]any:
			if ref, ok := v["$ref"].(string); ok && strings.HasPrefix(ref, definitionRefPrefix) {
				refs = append(refs, strings.TrimPrefix(ref, definitionRefPrefix))
			}

			for _, item := range v {
				walk(item)
			}
		case []any:
			for _, item := range v {
				walk(item)
			}
		default:
			// Scalars hold no references.
		}
	}

	walk(value)

	return refs, nil
}
