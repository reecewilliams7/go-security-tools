package web

import (
	"encoding/json"
	"html"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	s, err := New(slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("New() err = %v", err)
	}
	return s.Handler()
}

func postForm(t *testing.T, h http.Handler, path string, form url.Values) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST %s = %d, want %d", path, rec.Code, http.StatusOK)
	}
	return rec.Body.String()
}

func TestGetPages(t *testing.T) {
	h := newTestHandler(t)
	tests := []struct {
		path string
		code int
		want string
	}{
		{path: "/", code: http.StatusOK, want: "Go Security Tools"},
		{path: "/jwk", code: http.StatusOK, want: "JWK Creator"},
		{path: "/client-credentials", code: http.StatusOK, want: "Client Credentials"},
		{path: "/pkce", code: http.StatusOK, want: "PKCE Generator"},
		{path: "/jwt", code: http.StatusOK, want: "JWT Decoder"},
		{path: "/nope", code: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.code {
				t.Errorf("GET %s = %d, want %d", tt.path, rec.Code, tt.code)
			}
			if !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("GET %s body does not contain %q", tt.path, tt.want)
			}
		})
	}
}

func TestPostForms(t *testing.T) {
	h := newTestHandler(t)
	tests := []struct {
		name string
		path string
		form url.Values
		want string
	}{
		{name: "jwk count", path: "/jwk", form: url.Values{"keyType": {"ECDSA-P256"}, "count": {"2"}}, want: "2 keys generated"},
		{name: "jwk count out of range", path: "/jwk", form: url.Values{"keyType": {"HS256"}, "count": {"11"}}, want: "1 key generated"},
		{name: "jwk bad type", path: "/jwk", form: url.Values{"keyType": {"nope"}}, want: "invalid key type"},
		{name: "jwks for symmetric key", path: "/jwk", form: url.Values{"keyType": {"HS256"}, "outputJWKS": {"on"}}, want: "JWKS output is not available for HS256"},
		{name: "credentials", path: "/client-credentials", form: url.Values{"clientIdType": {"nanoid"}, "secretType": {"crypto-rand"}, "count": {"3"}}, want: "3 credential pairs generated"},
		{name: "credentials bad id type", path: "/client-credentials", form: url.Values{"clientIdType": {"nope"}, "secretType": {"crypto-rand"}}, want: "invalid client ID type"},
		{name: "pkce", path: "/pkce", form: url.Values{"count": {"2"}}, want: "2 PKCE pairs generated"},
		{name: "jwt missing", path: "/jwt", form: url.Values{}, want: "JWT token is required"},
		{name: "jwt expired", path: "/jwt", form: url.Values{"token": {"eyJhbGciOiJub25lIn0.eyJleHAiOjF9.x"}}, want: "Token is EXPIRED"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if body := postForm(t, h, tt.path, tt.form); !strings.Contains(body, tt.want) {
				t.Errorf("POST %s body does not contain %q", tt.path, tt.want)
			}
		})
	}
}

func TestPostJWK_JWKSIsValidJSON(t *testing.T) {
	body := postForm(t, newTestHandler(t), "/jwk", url.Values{"keyType": {"RSA-2048"}, "count": {"2"}, "outputJWKS": {"on"}})

	m := regexp.MustCompile(`(?s)<pre id="jwks-output">(.*?)</pre>`).FindStringSubmatch(body)
	if m == nil {
		t.Fatal("JWKS block not found in page")
	}
	var set struct {
		Keys []map[string]string `json:"keys"`
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &set); err != nil {
		t.Fatalf("JWKS is not valid JSON: %v", err)
	}
	if len(set.Keys) != 2 {
		t.Fatalf("len(keys) = %d, want 2", len(set.Keys))
	}
	for i, k := range set.Keys {
		if _, ok := k["d"]; ok {
			t.Errorf("key %d contains private material", i)
		}
	}
}
