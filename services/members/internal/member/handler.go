package member

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/selim38/agora/services/members/internal/httpx"
)

// Authenticator protège une route et place l'identifiant du membre dans le contexte.
type Authenticator interface {
	RequireMember(next http.HandlerFunc) http.HandlerFunc
}

// Recommender propose des événements à un membre (voir le paquet recommend).
type Recommender interface {
	Recommend(ctx context.Context, m Member, registered []string, upcoming []EventInfo) ([]Recommendation, string, error)
}

// Recommendation est un événement proposé, avec la raison affichée au membre.
type Recommendation struct {
	EventID string `json:"eventId"`
	Reason  string `json:"reason"`
}

// Handler expose le service en HTTP.
type Handler struct {
	svc        *Service
	auth       Authenticator
	memberID   func(context.Context) (string, bool)
	serviceKey string
}

// NewHandler crée le handler. memberID lit l'identifiant placé dans le contexte par auth ; serviceKey
// est la clé exigée des autres services sur les routes /internal (vide : toujours refusées).
func NewHandler(svc *Service, auth Authenticator, memberID func(context.Context) (string, bool), serviceKey string) *Handler {
	return &Handler{svc: svc, auth: auth, memberID: memberID, serviceKey: serviceKey}
}

// Register déclare les routes.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /members", h.signUp)
	mux.HandleFunc("POST /auth/login", h.login)
	mux.HandleFunc("POST /auth/refresh", h.refresh)
	mux.HandleFunc("POST /auth/logout", h.logout)
	mux.HandleFunc("GET /events/{eventId}/seats", h.seats)
	mux.HandleFunc("GET /seats", h.seatsBatch) // ?eventIds=a,b,c : une requête pour toute une page d'agenda

	mux.HandleFunc("GET /me", h.auth.RequireMember(h.me))
	mux.HandleFunc("GET /me/registrations", h.auth.RequireMember(h.listRegistrations))
	mux.HandleFunc("POST /me/registrations", h.auth.RequireMember(h.register))
	mux.HandleFunc("DELETE /me/registrations/{eventId}", h.auth.RequireMember(h.unregister))
	mux.HandleFunc("GET /me/recommendations", h.auth.RequireMember(h.recommendations))

	mux.HandleFunc("GET /internal/members/{id}/contact", httpx.RequireServiceKey(h.serviceKey, h.contact))
}

func (h *Handler) signUp(w http.ResponseWriter, r *http.Request) {
	var in SignUpInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	session, err := h.svc.SignUp(r.Context(), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, session)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in LoginInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	session, err := h.svc.Login(r.Context(), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, session)
}

// refreshInput porte le jeton de rafraîchissement dans le corps, jamais dans l'URL : une URL finit
// dans les journaux d'accès et les traces.
type refreshInput struct {
	RefreshToken string `json:"refreshToken"`
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var in refreshInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	session, err := h.svc.Refresh(r.Context(), in.RefreshToken)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, session)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	var in refreshInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if err := h.svc.Logout(r.Context(), in.RefreshToken); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) seats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.svc.SeatStats(r.Context(), []string{r.PathValue("eventId")})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, stats[0])
}

func (h *Handler) seatsBatch(w http.ResponseWriter, r *http.Request) {
	ids := strings.Split(r.URL.Query().Get("eventIds"), ",")
	stats, err := h.svc.SeatStats(r.Context(), ids)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, stats)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	id, _ := h.memberID(r.Context())
	m, err := h.svc.Get(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, m)
}

func (h *Handler) listRegistrations(w http.ResponseWriter, r *http.Request) {
	id, _ := h.memberID(r.Context())
	regs, err := h.svc.Registrations(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, regs)
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		EventID  string `json:"eventId"`
		Waitlist bool   `json:"waitlist"` // si complet : rejoindre la liste d'attente plutôt qu'un refus
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	if in.EventID == "" {
		httpx.WriteError(w, http.StatusBadRequest, "données invalides", map[string]string{"eventId": "obligatoire"})
		return
	}
	id, _ := h.memberID(r.Context())
	reg, err := h.svc.Register(r.Context(), id, in.EventID, in.Waitlist)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, reg)
}

func (h *Handler) unregister(w http.ResponseWriter, r *http.Request) {
	id, _ := h.memberID(r.Context())
	if err := h.svc.Unregister(r.Context(), id, r.PathValue("eventId")); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) recommendations(w http.ResponseWriter, r *http.Request) {
	id, _ := h.memberID(r.Context())
	result, err := h.svc.Recommendations(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) contact(w http.ResponseWriter, r *http.Request) {
	m, err := h.svc.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, Contact{Email: m.Email, FirstName: m.FirstName})
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var verr *ValidationError
	var limited *TooManyAttemptsError
	switch {
	case errors.As(err, &limited):
		w.Header().Set("Retry-After", strconv.Itoa(int(limited.RetryAfter.Seconds())+1))
		httpx.WriteError(w, http.StatusTooManyRequests, limited.Error(), nil)
	case errors.As(err, &verr):
		httpx.WriteError(w, http.StatusBadRequest, "données invalides", verr.Fields)
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrInvalidRefreshToken):
		httpx.WriteError(w, http.StatusUnauthorized, err.Error(), nil)
	case errors.Is(err, ErrEmailTaken):
		httpx.WriteError(w, http.StatusConflict, err.Error(), map[string]string{"email": "déjà utilisée"})
	case errors.Is(err, ErrEventPast), errors.Is(err, ErrEventFull), errors.Is(err, ErrAlreadyRegistered),
		errors.Is(err, ErrAlreadyWaitlisted):
		httpx.WriteError(w, http.StatusConflict, err.Error(), nil)
	case errors.Is(err, ErrEventNotFound), errors.Is(err, ErrNotRegistered),
		errors.Is(err, ErrNotFound), errors.Is(err, ErrInvalidID):
		httpx.WriteError(w, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, ErrEventsUnavailable):
		slog.WarnContext(r.Context(), "service events indisponible", "err", err)
		httpx.WriteError(w, http.StatusServiceUnavailable, ErrEventsUnavailable.Error(), nil)
	default:
		slog.ErrorContext(r.Context(), "erreur interne", "err", err, "path", r.URL.Path)
		httpx.WriteError(w, http.StatusInternalServerError, "erreur interne", nil)
	}
}
