package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

// refreshTokenBytes : 256 bits aléatoires, impossibles à deviner par essais successifs.
const refreshTokenBytes = 32

// IssueRefresh crée un jeton de rafraîchissement opaque. Le membre reçoit raw ; la base ne garde que hash,
// pour qu'une fuite de la base ne donne accès à aucune session.
func (t *Tokens) IssueRefresh() (raw, hash string, expiresAt time.Time) {
	b := make([]byte, refreshTokenBytes)
	_, _ = rand.Read(b) // crypto/rand.Read ne renvoie jamais d'erreur (voir sa documentation)
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, t.HashRefresh(raw), t.now().Add(t.refreshTTL)
}

// HashRefresh calcule l'empreinte sous laquelle un jeton de rafraîchissement est stocké.
//
// SHA-256 suffit, là où les mots de passe demandent bcrypt : un mot de passe a peu d'entropie et se devine
// par dictionnaire, il faut donc ralentir chaque essai ; un jeton de 256 bits aléatoires ne se devine pas.
// Un hash rapide et sans sel permet en plus de retrouver le jeton en base par son empreinte.
func (t *Tokens) HashRefresh(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
