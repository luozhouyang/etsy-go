package etsy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	etsyapi "github.com/luozhouyang/etsy-go/etsyapi"
	"golang.org/x/oauth2"
)

const (
	// DefaultBaseURL is the Etsy Open API host. Generated operation paths already
	// include the /v3/application prefix.
	DefaultBaseURL = "https://openapi.etsy.com"
	// DefaultHTTPTimeout is used when Config.HTTPClient is nil.
	DefaultHTTPTimeout = 30 * time.Second
)

// Config configures a Client.
type Config struct {
	// APIKey is the Etsy app keystring sent as the x-api-key header. It is required.
	APIKey string
	// AccessToken is a static OAuth 2.0 bearer token. It is ignored when
	// TokenSource is set.
	AccessToken string
	// TokenSource, when set, supplies and automatically refreshes OAuth tokens.
	// Use OAuthConfig.TokenSource to build one.
	TokenSource oauth2.TokenSource
	// BaseURL overrides DefaultBaseURL (useful for tests or proxies). It should
	// be the host only; operation paths already include /v3/application.
	BaseURL string
	// HTTPClient overrides the default client (30s timeout).
	HTTPClient *http.Client
	// UserAgent is sent when non-empty.
	UserAgent string
}

// Client is a configured Etsy Open API v3 client. It embeds the generated
// ClientWithResponses so all generated typed operations are available.
type Client struct {
	*etsyapi.ClientWithResponses
	baseURL string
}

// NewClient creates an Etsy API client. APIKey is required; an access token is
// optional for public endpoints. Providing TokenSource enables automatic token
// refresh via golang.org/x/oauth2.
func NewClient(cfg Config) (*Client, error) {
	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, errors.New("etsy: API key is required")
	}
	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: DefaultHTTPTimeout}
	}

	tokenSource := cfg.TokenSource
	if tokenSource == nil {
		if accessToken := strings.TrimSpace(cfg.AccessToken); accessToken != "" {
			tokenSource = oauth2.StaticTokenSource(&oauth2.Token{
				AccessToken: accessToken,
				TokenType:   "Bearer",
			})
		}
	}
	userAgent := strings.TrimSpace(cfg.UserAgent)

	raw, err := etsyapi.NewClientWithResponses(
		baseURL,
		etsyapi.WithHTTPClient(httpClient),
		etsyapi.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
			req.Header.Set("x-api-key", apiKey)
			req.Header.Set("Accept", "application/json")
			if userAgent != "" {
				req.Header.Set("User-Agent", userAgent)
			}
			if tokenSource == nil {
				return nil
			}
			token, err := tokenSource.Token()
			if err != nil {
				return fmt.Errorf("etsy: get access token: %w", err)
			}
			if accessToken := strings.TrimSpace(token.AccessToken); accessToken != "" {
				tokenType := strings.TrimSpace(token.TokenType)
				if tokenType == "" {
					tokenType = "Bearer"
				}
				req.Header.Set("Authorization", tokenType+" "+accessToken)
			}
			return nil
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("etsy: create client: %w", err)
	}
	return &Client{
		ClientWithResponses: raw,
		baseURL:             baseURL,
	}, nil
}

// BaseURL returns the resolved base URL used by the client.
func (c *Client) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}
