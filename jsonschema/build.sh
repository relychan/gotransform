#!/bin/bash
# Generates jsonschema/gotransform.schema.json. It can run from any directory.
# It downloads the JSON schema of goenvconf types, so it needs network access.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# Use a temporary workspace so a developer's own go.work is never overwritten or deleted.
WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT

export GOWORK="$WORK_DIR/go.work"
go work init "$ROOT_DIR" "$ROOT_DIR/jsonschema"

go run ./jsonschema
