package etsy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

func TestOAuthConfigAuthCodeURL(t *testing.T) {
	cfg := OAuthConfig{
		ClientID:    "client-123",
		RedirectURI: "https://localhost:47832/oauth/callback",
		Scopes:      []string{ScopeShopsRead, ScopeTransactionsRead},
	}
	verifier := GeneratePKCEVerifier()
	if len(verifier) < 43 {
		t.Fatalf("PKCE verifier length = %d, want >= 43", len(verifier))
	}
	authURL, err := cfg.AuthCodeURL("state-abc", verifier)
	if err != nil {
		t.Fatalf("AuthCodeURL: %v", err)
	}
	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse auth URL: %v", err)
	}
	if parsed.Scheme != "https" || parsed.Host != "www.etsy.com" || parsed.Path != "/oauth/connect" {
		t.Fatalf("unexpected endpoint: %s", authURL)
	}
	q := parsed.Query()
	want := map[string]string{
		"response_type":         "code",
		"client_id":             "client-123",
		"redirect_uri":          "https://localhost:47832/oauth/callback",
		"scope":                 "shops_r transactions_r",
		"state":                 "state-abc",
		"code_challenge_method": "S256",
	}
	for key, value := range want {
		if got := q.Get(key); got != value {
			t.Errorf("query %s = %q, want %q", key, got, value)
		}
	}
	challenge := q.Get("code_challenge")
	if challenge == "" {
		t.Fatal("missing code_challenge")
	}
	if challenge == verifier {
		t.Fatal("code_challenge must not equal code_verifier")
	}
}

func TestOAuthConfigDefaultsScopesAndValidation(t *testing.T) {
	cfg := OAuthConfig{ClientID: "client-1", RedirectURI: "https://localhost/cb"}
	authURL, err := cfg.AuthCodeURL("state-1", GeneratePKCEVerifier())
	if err != nil {
		t.Fatalf("AuthCodeURL: %v", err)
	}
	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got := parsed.Query().Get("scope"); got != strings.Join(RecommendedScopes(), " ") {
		t.Fatalf("default scope = %q, want %q", got, strings.Join(RecommendedScopes(), " "))
	}

	if _, err := (OAuthConfig{RedirectURI: "https://localhost/cb"}).AuthCodeURL("s", "v"); err == nil {
		t.Fatal("expected error for missing client ID")
	}
	if _, err := (OAuthConfig{ClientID: "c"}).AuthCodeURL("s", "v"); err == nil {
		t.Fatal("expected error for missing redirect URI")
	}
	if _, err := cfg.AuthCodeURL("", "v"); err == nil {
		t.Fatal("expected error for missing state")
	}
	if _, err := cfg.AuthCodeURL("state", ""); err == nil {
		t.Fatal("expected error for missing code verifier")
	}
	if _, err := cfg.ExchangeCode(context.Background(), "", "v"); err == nil {
		t.Fatal("expected error for missing code")
	}
	if _, err := cfg.RefreshToken(context.Background(), ""); err == nil {
		t.Fatal("expected error for missing refresh token")
	}
	if _, err := cfg.TokenSource(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil token")
	}
}

func TestOAuthConfigExchangeCode(t *testing.T) {
	var gotForm url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access-1",
			"token_type":    "Bearer",
			"expires_in":    3600,
			"refresh_token": "refresh-1",
			"scope":         "shops_r transactions_r",
		})
	}))
	defer srv.Close()

	cfg := OAuthConfig{
		ClientID:    "client-1",
		RedirectURI: "https://localhost/cb",
		TokenURL:    srv.URL,
		HTTPClient:  srv.Client(),
	}
	token, err := cfg.ExchangeCode(context.Background(), "code-1", "verifier-1")
	if err != nil {
		t.Fatalf("ExchangeCode: %v", err)
	}
	if token.AccessToken != "access-1" || token.RefreshToken != "refresh-1" || token.TokenType != "Bearer" {
		t.Fatalf("token = %+v", token)
	}
	if token.Expiry.IsZero() {
		t.Fatal("expected non-zero expiry")
	}
	if scope, _ := token.Extra("scope").(string); scope != "shops_r transactions_r" {
		t.Fatalf("scope = %q", scope)
	}
	want := map[string]string{
		"grant_type":    "authorization_code",
		"client_id":     "client-1",
		"redirect_uri":  "https://localhost/cb",
		"code":          "code-1",
		"code_verifier": "verifier-1",
	}
	for key, value := range want {
		if got := gotForm.Get(key); got != value {
			t.Errorf("form %s = %q, want %q", key, got, value)
		}
	}
}

func TestOAuthConfigRefreshToken(t *testing.T) {
	var gotForm url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm: %v", err)
		}
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access-2",
			"token_type":    "Bearer",
			"expires_in":    7200,
			"refresh_token": "refresh-2",
		})
	}))
	defer srv.Close()

	cfg := OAuthConfig{
		ClientID:   "client-1",
		TokenURL:   srv.URL,
		HTTPClient: srv.Client(),
	}
	token, err := cfg.RefreshToken(context.Background(), "refresh-1")
	if err != nil {
		t.Fatalf("RefreshToken: %v", err)
	}
	if token.AccessToken != "access-2" || token.RefreshToken != "refresh-2" {
		t.Fatalf("token = %+v", token)
	}
	want := map[string]string{
		"grant_type":    "refresh_token",
		"client_id":     "client-1",
		"refresh_token": "refresh-1",
	}
	for key, value := range want {
		if got := gotForm.Get(key); got != value {
			t.Errorf("form %s = %q, want %q", key, got, value)
		}
	}
}

func TestOAuthConfigTokenSourceRefresh(t *testing.T) {
	var gotForm url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		gotForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "access-3",
			"token_type":   "Bearer",
			"expires_in":   3600,
		})
	}))
	defer srv.Close()

	cfg := OAuthConfig{ClientID: "client-1", TokenURL: srv.URL, HTTPClient: srv.Client()}
	source, err := cfg.TokenSource(context.Background(), &oauth2.Token{
		AccessToken:  "expired-access",
		RefreshToken: "refresh-1",
		TokenType:    "Bearer",
		Expiry:       time.Now().Add(-time.Minute),
	})
	if err != nil {
		t.Fatalf("TokenSource: %v", err)
	}
	token, err := source.Token()
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	if token.AccessToken != "access-3" {
		t.Fatalf("access token = %q, want access-3", token.AccessToken)
	}
	if gotForm.Get("grant_type") != "refresh_token" || gotForm.Get("refresh_token") != "refresh-1" {
		t.Fatalf("refresh form = %v", gotForm)
	}
}
