// Package main generates the jsonschema for the transformer config.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/relychan/gotransform/jmes"
	"github.com/relychan/jsonschema"
)

func main() {
	err := jsonSchemaConfiguration()
	if err != nil {
		panic(fmt.Errorf("failed to write jsonschema for TemplateTransformerConfig: %w", err))
	}
}

func jsonSchemaConfiguration() error {
	r := new(jsonschema.Reflector)

	// Paths are relative to the repository root, where build.sh runs this program.
	err := r.AddGoComments(
		"github.com/relychan/gotransform",
		"./",
		jsonschema.WithFullComment(),
	)
	if err != nil {
		return err
	}

	reflectSchema := r.Reflect(TemplateTransformerConfig{})

	for _, externalType := range []any{
		jmes.FieldMappingObjectConfig{},
		jmes.FieldMappingEntryConfig{},
	} {
		externalSchema := r.Reflect(externalType)

		for key, def := range externalSchema.Definitions {
			if _, ok := reflectSchema.Definitions[key]; !ok {
				reflectSchema.Definitions[key] = def
			}
		}
	}

	err = mergeGoenvconfSchema(context.Background(), reflectSchema)
	if err != nil {
		return err
	}

	// custom schema types
	reflectSchema.Definitions["FieldMappingObjectConfig"].Properties.Set("type", &jsonschema.Schema{
		Description: "Type of the field mapping config",
		Type:        typeString,
		Enum:        []any{jmes.FieldMappingTypeObject},
	})
	reflectSchema.Definitions["FieldMappingObjectConfig"].Required = append(
		reflectSchema.Definitions["FieldMappingObjectConfig"].Required,
		"type",
	)

	reflectSchema.Definitions["FieldMappingEntryConfig"].Properties.Set("type", &jsonschema.Schema{
		Description: "Type of the field mapping config",
		Type:        typeString,
		Enum:        []any{jmes.FieldMappingTypeField},
	})
	reflectSchema.Definitions["FieldMappingEntryConfig"].Required = append(
		reflectSchema.Definitions["FieldMappingEntryConfig"].Required,
		"type",
	)

	reflectSchema.Definitions["FieldMappingConfig"] = &jsonschema.Schema{
		Description: "Represents a generic field mapping config",
		OneOf: []*jsonschema.Schema{
			{
				Description: "Mapping configurations for object fields",
				Ref:         "#/$defs/FieldMappingObjectConfig",
			},
			{
				Description: "The mapping configuration for an entry field",
				Ref:         "#/$defs/FieldMappingEntryConfig",
			},
		},
	}

	schemaBytes, err := json.MarshalIndent(reflectSchema, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile( //nolint:gosec
		"jsonschema/gotransform.schema.json",
		schemaBytes,
		0o644, //nolint:mnd
	)
}
