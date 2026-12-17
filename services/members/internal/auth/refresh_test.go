package auth

import (
	"regexp"
	"testing"
	"time"
)

func TestIssueRefresh(t *testing.T) {
	tokens := NewTokens(secret, time.Hour, 30*24*time.Hour, fixed(now))
	raw, hash, exp := tokens.IssueRefresh()

	if !regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`).MatchString(raw) {
		t.Errorf("jeton = %q, attendu 32 octets en base64url sans remplissage", raw)
	}
	if hash == raw || hash != tokens.HashRefresh(raw) {
		t.Errorf("empreinte = %q : elle doit différer du jeton et se recalculer à l'identique", hash)
	}
	if !exp.Equal(now.Add(30 * 24 * time.Hour)) {
		t.Errorf("expiration = %v", exp)
	}
	if other, _, _ := tokens.IssueRefresh(); other == raw {
		t.Error("deux jetons identiques : ils doivent être aléatoires")
	}
}
