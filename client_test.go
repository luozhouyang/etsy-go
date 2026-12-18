package etsy

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/oauth2"
)

func TestNewClientRequiresAPIKey(t *testing.T) {
	if _, err := NewClient(Config{}); err == nil {
		t.Fatal("expected error when API key is missing")
	}
}

func TestClientSetsAuthHeadersAndPromotesGeneratedMethods(t *testing.T) {
	var (
		gotMethod      string
		gotPath        string
		gotAPIKey      string
		gotAuth        string
		gotAccept      string
		gotUserAgent   string
		gotContentType string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAPIKey = r.Header.Get("x-api-key")
		gotAuth = r.Header.Get("Authorization")
		gotAccept = r.Header.Get("Accept")
		gotUserAgent = r.Header.Get("User-Agent")
		gotContentType = r.Header.Get("Content-Type")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user_id":123}`))
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		APIKey:      "api-key-1",
		AccessToken: "access-token-1",
		BaseURL:     srv.URL + "/",
		HTTPClient:  srv.Client(),
		UserAgent:   "etsy-go-test/1.0",
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if client.BaseURL() != srv.URL {
		t.Fatalf("BaseURL() = %q, want %q", client.BaseURL(), srv.URL)
	}

	resp, err := client.GetMeWithResponse(context.Background())
	if err != nil {
		t.Fatalf("GetMeWithResponse: %v", err)
	}
	if resp.StatusCode() != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode())
	}
	if resp.JSON200 == nil || resp.JSON200.UserId == nil || *resp.JSON200.UserId != 123 {
		t.Fatalf("unexpected JSON200: %+v", resp.JSON200)
	}
	if gotMethod != http.MethodGet {
		t.Fatalf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/v3/application/users/me" {
		t.Fatalf("path = %q, want /v3/application/users/me", gotPath)
	}
	if gotAPIKey != "api-key-1" {
		t.Fatalf("x-api-key = %q, want api-key-1", gotAPIKey)
	}
	if gotAuth != "Bearer access-token-1" {
		t.Fatalf("Authorization = %q, want Bearer access-token-1", gotAuth)
	}
	if gotAccept != "application/json" {
		t.Fatalf("Accept = %q, want application/json", gotAccept)
	}
	if gotUserAgent != "etsy-go-test/1.0" {
		t.Fatalf("User-Agent = %q, want etsy-go-test/1.0", gotUserAgent)
	}
	if gotContentType != "" {
		t.Fatalf("unexpected Content-Type on GET: %q", gotContentType)
	}
}

func TestClientUsesTokenSource(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user_id":7}`))
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		APIKey: "api-key-2",
		TokenSource: oauth2.StaticTokenSource(&oauth2.Token{
			AccessToken: "token-from-source",
			TokenType:   "Bearer",
		}),
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := client.GetMeWithResponse(context.Background()); err != nil {
		t.Fatalf("GetMeWithResponse: %v", err)
	}
	if gotAuth != "Bearer token-from-source" {
		t.Fatalf("Authorization = %q, want Bearer token-from-source", gotAuth)
	}
}

func TestClientWithoutAccessTokenOmitsAuthorizationHeader(t *testing.T) {
	var gotAuth string
	var hasAuth bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, hasAuth = r.Header["Authorization"]
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user_id":8}`))
	}))
	defer srv.Close()

	client, err := NewClient(Config{
		APIKey:     "api-key-3",
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := client.GetMeWithResponse(context.Background()); err != nil {
		t.Fatalf("GetMeWithResponse: %v", err)
	}
	if hasAuth || gotAuth != "" {
		t.Fatalf("unexpected Authorization header: %q", gotAuth)
	}
}
