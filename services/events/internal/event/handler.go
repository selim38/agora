package event

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/selim38/agora/services/events/internal/httpx"
)

// Handler expose le service en HTTP. Il traduit les erreurs métier en statuts HTTP,
// sans rien savoir du stockage.
type Handler struct {
	svc      *Service
	adminKey string
}

// NewHandler crée le handler. adminKey protège les routes d'écriture.
func NewHandler(svc *Service, adminKey string) *Handler {
	return &Handler{svc: svc, adminKey: adminKey}
}

// Register déclare les routes (routage par méthode de Go 1.22+).
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /events", h.list)
	mux.HandleFunc("GET /events/{id}", h.get)
	mux.HandleFunc("POST /events", httpx.RequireAPIKey(h.adminKey, h.create))
	mux.HandleFunc("PUT /events/{id}", httpx.RequireAPIKey(h.adminKey, h.update))
	mux.HandleFunc("DELETE /events/{id}", httpx.RequireAPIKey(h.adminKey, h.delete))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	q := ListQuery{
		UpcomingOnly: params.Get("upcoming") == "true",
		Tag:          params.Get("tag"),
	}
	// ?ids=a,b,c : une page qui connaît déjà ses identifiants lit tous ses événements en un appel.
	// Un « ids= » vide donne un identifiant vide, refusé comme tout identifiant mal formé.
	if params.Has("ids") {
		q.IDs = strings.Split(params.Get("ids"), ",")
	}
	events, err := h.svc.List(r.Context(), q)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, events)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	e, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, e)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	e, err := h.svc.Create(r.Context(), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/events/"+e.ID)
	httpx.WriteJSON(w, http.StatusCreated, e)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	e, err := h.svc.Update(r.Context(), r.PathValue("id"), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, e)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), r.PathValue("id")); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// fail traduit une erreur métier en réponse HTTP. Les erreurs inattendues sont
// journalisées en détail mais renvoyées au client sous forme générique.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var verr *ValidationError
	switch {
	case errors.As(err, &verr):
		httpx.WriteError(w, http.StatusBadRequest, "données invalides", verr.Fields)
	case errors.Is(err, ErrInvalidID):
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), nil)
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, err.Error(), nil)
	default:
		slog.ErrorContext(r.Context(), "erreur interne", "err", err, "path", r.URL.Path)
		httpx.WriteError(w, http.StatusInternalServerError, "erreur interne", nil)
	}
}
