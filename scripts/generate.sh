#!/usr/bin/env bash
# Regenerate etsyapi/etsy.gen.go from the official Etsy Open API v3 schema.
#
# The schema is downloaded to a temporary directory and never committed to this
# repository, keeping the published Go module free of the raw OpenAPI JSON.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SPEC_URL="${ETSY_OPENAPI_SPEC_URL:-https://www.etsy.com/openapi/generated/oas/3.0.0.json}"
GENERATOR_VERSION="${OAPI_CODEGEN_VERSION:-v2.9.0}"

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT
spec_file="$tmp_dir/etsy-openapi.json"

if [[ -n "${ETSY_OPENAPI_SPEC_FILE:-}" ]]; then
	cp "$ETSY_OPENAPI_SPEC_FILE" "$spec_file"
else
	curl -fsSL "$SPEC_URL" -o "$spec_file"
fi

cd "$ROOT_DIR/etsyapi"
go run "github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@${GENERATOR_VERSION}" \
	-config oapi-codegen.yaml "$spec_file"
gofmt -w etsy.gen.go

echo "Generated $ROOT_DIR/etsyapi/etsy.gen.go from $SPEC_URL"
