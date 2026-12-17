package auth

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secret = "0123456789abcdef0123456789abcdef"

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func fixed(t time.Time) func() time.Time { return func() time.Time { return t } }

func TestIssueAndVerify(t *testing.T) {
	tokens := NewTokens(secret, time.Hour, 24*time.Hour, fixed(now))
	token, exp, err := tokens.Issue("membre-42")
	if err != nil {
		t.Fatal(err)
	}
	if !exp.Equal(now.Add(time.Hour)) {
		t.Errorf("expiration = %v", exp)
	}
	id, err := tokens.Verify(token)
	if err != nil || id != "membre-42" {
		t.Fatalf("Verify() = %q, %v", id, err)
	}
}

func TestVerifyRejects(t *testing.T) {
	good := NewTokens(secret, time.Hour, 24*time.Hour, fixed(now))
	valid, _, err := good.Issue("membre-42")
	if err != nil {
		t.Fatal(err)
	}

	noneToken, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Issuer: issuer, Subject: "membre-42", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	noExp, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer: issuer, Subject: "membre-42",
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	otherIssuer, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer: "autre", Subject: "membre-42", ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		verifier *Tokens
		token    string
	}{
		{name: "expiré", verifier: NewTokens(secret, time.Hour, 24*time.Hour, fixed(now.Add(2*time.Hour))), token: valid},
		{name: "autre secret", verifier: NewTokens("ffffffffffffffffffffffffffffffff", time.Hour, 24*time.Hour, fixed(now)), token: valid},
		{name: "algorithme none", verifier: good, token: noneToken},
		{name: "sans expiration", verifier: good, token: noExp},
		{name: "autre émetteur", verifier: good, token: otherIssuer},
		{name: "jeton mal formé", verifier: good, token: "pas.un.jeton"},
		{name: "jeton vide", verifier: good, token: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.verifier.Verify(tt.token); !errors.Is(err, ErrInvalidToken) {
				t.Errorf("erreur = %v, ErrInvalidToken attendue", err)
			}
		})
	}
}

func TestRequireMember(t *testing.T) {
	tokens := NewTokens(secret, time.Hour, 24*time.Hour, fixed(now))
	valid, _, err := tokens.Issue("membre-42")
	if err != nil {
		t.Fatal(err)
	}
	var seen string
	h := tokens.RequireMember(func(w http.ResponseWriter, r *http.Request) {
		seen, _ = MemberID(r.Context())
		w.WriteHeader(http.StatusNoContent)
	})

	tests := []struct {
		name   string
		header string
		want   int
	}{
		{name: "jeton valide", header: "Bearer " + valid, want: http.StatusNoContent},
		{name: "sans en-tête", header: "", want: http.StatusUnauthorized},
		{name: "mauvais schéma", header: "Basic " + valid, want: http.StatusUnauthorized},
		{name: "Bearer vide", header: "Bearer ", want: http.StatusUnauthorized},
		{name: "jeton invalide", header: "Bearer abc", want: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seen = ""
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/me", nil)
			if tt.header != "" {
				r.Header.Set("Authorization", tt.header)
			}
			rec := httptest.NewRecorder()
			h(rec, r)
			if rec.Code != tt.want {
				t.Errorf("statut = %d, attendu %d", rec.Code, tt.want)
			}
			if tt.want == http.StatusNoContent && seen != "membre-42" {
				t.Errorf("identifiant dans le contexte = %q", seen)
			}
		})
	}
}
