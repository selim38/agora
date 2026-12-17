// Package auth émet et vérifie les jetons d'accès (JWT signés en HS256) et émet les jetons de
// rafraîchissement (opaques, révocables).
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/selim38/agora/services/members/internal/httpx"
)

const issuer = "agora-members"

// ErrInvalidToken couvre tous les cas de jeton refusé : absent, mal formé, expiré, mauvaise signature.
// On ne dit pas au client pourquoi : c'est une information utile à un attaquant.
var ErrInvalidToken = errors.New("jeton invalide ou expiré")

// Tokens émet et vérifie les jetons. Le secret ne quitte jamais le service members.
type Tokens struct {
	secret     []byte
	ttl        time.Duration // durée de vie d'un jeton d'accès
	refreshTTL time.Duration // durée de vie d'un jeton de rafraîchissement
	now        func() time.Time
}

// NewTokens crée un émetteur de jetons.
func NewTokens(secret string, ttl, refreshTTL time.Duration, now func() time.Time) *Tokens {
	return &Tokens{secret: []byte(secret), ttl: ttl, refreshTTL: refreshTTL, now: now}
}

// Issue crée un jeton pour un membre. Le jeton ne contient que l'identifiant : aucune donnée personnelle,
// car un JWT est signé mais pas chiffré (n'importe qui peut lire son contenu).
func (t *Tokens) Issue(memberID string) (token string, expiresAt time.Time, err error) {
	now := t.now()
	expiresAt = now.Add(t.ttl)
	claims := jwt.RegisteredClaims{
		Issuer:    issuer,
		Subject:   memberID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("signature du jeton : %w", err)
	}
	return token, expiresAt, nil
}

// Verify renvoie l'identifiant du membre si le jeton est valide.
func (t *Tokens) Verify(token string) (string, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		// Imposer l'algorithme évite l'attaque classique « alg: none » ou la confusion d'algorithmes.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(t.now),
	)
	if err != nil || claims.Subject == "" {
		return "", ErrInvalidToken
	}
	return claims.Subject, nil
}

type contextKey struct{}

// MemberID renvoie l'identifiant du membre authentifié placé dans le contexte par RequireMember.
func MemberID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(contextKey{}).(string)
	return id, ok
}

// WithMemberID place un identifiant de membre dans le contexte (utile aux tests).
func WithMemberID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, contextKey{}, id)
}

// RequireMember exige un en-tête « Authorization: Bearer <jeton> » valide.
func (t *Tokens) RequireMember(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found || raw == "" {
			httpx.WriteError(w, http.StatusUnauthorized, "authentification requise", nil)
			return
		}
		id, err := t.Verify(raw)
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, err.Error(), nil)
			return
		}
		next(w, r.WithContext(WithMemberID(r.Context(), id)))
	}
}
