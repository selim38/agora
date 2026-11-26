// Package httpx contient les briques HTTP communes : réponses JSON, lecture du corps et middlewares.
//
// Ce paquet est volontairement dupliqué dans chaque service plutôt que partagé :
// deux services indépendants ne doivent pas avoir à se mettre à jour ensemble (voir docs/adr).
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

// MaxBodyBytes limite la taille d'un corps de requête JSON (1 Mo).
const MaxBodyBytes = 1 << 20

// ErrorBody est le format unique des erreurs renvoyées par l'API.
type ErrorBody struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

// WriteJSON écrit v en JSON avec le statut donné.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("écriture de la réponse JSON impossible", "err", err)
	}
}

// WriteError écrit une erreur au format ErrorBody.
func WriteError(w http.ResponseWriter, status int, msg string, fields map[string]string) {
	WriteJSON(w, status, ErrorBody{Error: msg, Fields: fields})
}

// DecodeJSON lit le corps de la requête dans dst.
// Il refuse les corps trop gros, les champs inconnus et les données après l'objet JSON.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		switch {
		case errors.As(err, &maxErr):
			return fmt.Errorf("corps de requête trop volumineux (maximum %d octets)", maxErr.Limit)
		case errors.Is(err, io.EOF):
			return errors.New("corps de requête vide")
		default:
			return fmt.Errorf("JSON invalide : %w", err)
		}
	}
	if dec.More() {
		return errors.New("le corps ne doit contenir qu'un seul objet JSON")
	}
	return nil
}
