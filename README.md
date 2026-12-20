# etsy-go

A small, idiomatic Go SDK for the [Etsy Open API v3](https://developers.etsy.com/documentation/).

- Complete typed client and models generated from Etsy's official OpenAPI 3.0.0 specification (all 107 operations across 77 paths) with [`oapi-codegen`](https://github.com/oapi-codegen/oapi-codegen).
- `golang.org/x/oauth2` based OAuth 2.0 PKCE helpers (authorization URL, code exchange, refresh, auto-refreshing `TokenSource`).
- Simple client configuration for the required `x-api-key` header, static bearer token or token source, custom base URL, HTTP client, and user agent.
- No raw OpenAPI JSON vendored in the repository or published module.

This project is not affiliated with or endorsed by Etsy, Inc. Use of the Etsy API is subject to Etsy's [API Developer Terms of Use](https://www.etsy.com/legal/api).

## Documentation

Full documentation: **<https://luozhouyang.com/etsy-go>**

The docs source lives in the unified [`luozhouyang.com`](https://github.com/luozhouyang/luozhouyang.com/tree/main/src/content/docs/etsy-go) documentation site, built with [Cloudflare Nimbus](https://nimbus-docs.com).

## Install

```sh
go get github.com/luozhouyang/etsy-go@latest
```

Requires Go 1.26+ (matching the generated client dependency versions in `go.mod`).

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"os"

	etsy "github.com/luozhouyang/etsy-go"
)

func main() {
	client, err := etsy.NewClient(etsy.Config{
		APIKey:      os.Getenv("ETSY_API_KEY"),
		AccessToken: os.Getenv("ETSY_ACCESS_TOKEN"), // optional for public endpoints
		UserAgent:   "my-app/1.0",
	})
	if err != nil {
		panic(err)
	}

	resp, err := client.GetMeWithResponse(context.Background())
	if err != nil {
		panic(err)
	}
	if resp.JSON200 != nil && resp.JSON200.UserId != nil {
		fmt.Println("user id:", *resp.JSON200.UserId)
	}
}
```

`etsy.Client` embeds `*etsyapi.ClientWithResponses`, so all generated operations and response types are available directly on `*etsy.Client`. The generated package can also be imported directly as `github.com/luozhouyang/etsy-go/etsyapi`.

All 107 Etsy Open API v3 operations are generated, including listings, inventory, receipts and fulfillment, shops, users, taxonomy, payments, and reviews. See the [generated operations reference](https://luozhouyang.com/etsy-go/operations/) for every method, HTTP path, and signature.

## OAuth 2.0 PKCE

Etsy requires PKCE S256 for native apps and requires an `https://` redirect URI. Use a system browser for authorization, verify `state` on the callback, and keep the `code_verifier` until the token exchange completes.

```go
oauthCfg := etsy.OAuthConfig{
	ClientID:    os.Getenv("ETSY_API_KEY"),
	RedirectURI: "https://localhost:47832/oauth/callback", // must match your registered HTTPS callback
	Scopes:      etsy.RecommendedScopes(),
	// Scopes: []string{etsy.ScopeShopsRead, etsy.ScopeListingsRead, etsy.ScopeTransactionsRead},
}

verifier := etsy.GeneratePKCEVerifier()
authURL, err := oauthCfg.AuthCodeURL("single-use-state", verifier)
if err != nil {
	// handle error
}

// Open authURL in a system browser. On callback, exchange code + verifier:
token, err := oauthCfg.ExchangeCode(context.Background(), callbackCode, verifier)
if err != nil {
	// handle error
}

// Use an auto-refreshing token source with the API client:
tokenSource, err := oauthCfg.TokenSource(context.Background(), token)
if err != nil {
	// handle error
}
client, err := etsy.NewClient(etsy.Config{
	APIKey:      os.Getenv("ETSY_API_KEY"),
	TokenSource: tokenSource,
})
```

`OAuthConfig` also supports `RefreshToken(ctx, refreshToken)` for explicit refresh token exchange. `DefaultAuthorizeURL` and `DefaultTokenURL` point at Etsy's official endpoints and can be overridden for tests via `AuthorizeURL` / `TokenURL`.

## Client configuration

```go
type Config struct {
	APIKey      string               // required, sent as x-api-key
	AccessToken string               // static OAuth bearer token (optional)
	TokenSource oauth2.TokenSource   // optional, takes precedence over AccessToken
	BaseURL     string               // optional, defaults to https://openapi.etsy.com
	HTTPClient  *http.Client         // optional, defaults to a 30s timeout client
	UserAgent   string               // optional
}
```

## OpenAPI schema and code generation

The SDK is generated from the official Etsy Open API v3 schema:

- Spec URL: <https://www.etsy.com/openapi/generated/oas/3.0.0.json>
- Spec version: OpenAPI 3.0.2 document with `info.version` 3.0.0
- Generator: `github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen` v2.9.0 (`OAPI_CODEGEN_VERSION`)
- Configuration: `etsyapi/oapi-codegen.yaml`
- Generated output: `etsyapi/etsy.gen.go` (never edit by hand)

The raw OpenAPI JSON is **not committed** to this repository and is **not part of the published Go module**. `scripts/generate.sh` downloads the specification into a temporary directory, runs `oapi-codegen` with `embedded-spec: false`, formats the generated file, and removes the temporary schema. This keeps the module archive lean while still allowing reproducible regeneration.

Regenerate from the repository root:

```sh
go generate ./etsyapi
```

Or run the script directly:

```sh
./scripts/generate.sh
```

To regenerate from a local schema copy without network access:

```sh
ETSY_OPENAPI_SPEC_FILE=/path/to/3.0.0.json ./scripts/generate.sh
```

The generator CLI is intentionally not an application dependency; only the generated code's runtime requirement (`github.com/oapi-codegen/runtime`) is in `go.mod`.

## Development

```sh
go test ./...
go vet ./...
```

Tests use `net/http/httptest` and make no live Etsy network calls.

## License

MIT. See [LICENSE](LICENSE).