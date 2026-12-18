// Package etsy provides a Go SDK for the Etsy Open API v3.
//
// The package wraps a generated OpenAPI client exposed in the etsyapi
// subpackage with a small, idiomatic client configuration layer and OAuth 2.0
// PKCE helpers.
//
// # Generated client
//
// Client embeds *etsyapi.ClientWithResponses, so the generated operation
// methods (for example GetMeWithResponse) are available directly on *etsy.Client.
//
// # Authentication
//
// Etsy requires an app API key on every request. Seller-scoped operations also
// require an OAuth 2.0 access token. NewClient supports either a static access
// token or an oauth2.TokenSource (which can refresh tokens automatically).
//
// # OpenAPI schema
//
// The SDK is generated from the official Etsy Open API v3 schema, but the raw
// schema is intentionally not vendored in this repository so it is not shipped
// in the published Go module. See etsyapi and scripts/generate.sh for details.
package etsy
