// Package eventsclient appelle l'API du service events en HTTP.
//
// C'est la seule communication entre les deux services : members ne lit jamais la base de events.
package eventsclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/selim38/agora/services/members/internal/member"
)

// Client implémente member.EventsClient.
type Client struct {
	baseURL string
	http    *http.Client
}

// New crée un client. Le délai court évite qu'une panne du service events bloque les requêtes de members.
func New(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{
		Timeout: 3 * time.Second,
		// Le transport instrumenté ajoute l'en-tête « traceparent » : le service events rattache
		// son span à la même trace.
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}}
}

// GetEvent lit un événement. 404 et 400 deviennent member.ErrEventNotFound ;
// une panne réseau ou une erreur 5xx devient member.ErrEventsUnavailable.
func (c *Client) GetEvent(ctx context.Context, id string) (member.EventInfo, error) {
	var ev member.EventInfo
	err := c.get(ctx, "/events/"+url.PathEscape(id), &ev)
	return ev, err
}

// ListUpcoming renvoie les événements à venir.
func (c *Client) ListUpcoming(ctx context.Context) ([]member.EventInfo, error) {
	var events []member.EventInfo
	err := c.get(ctx, "/events?upcoming=true", &events)
	return events, err
}

func (c *Client) get(ctx context.Context, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("requête vers events : %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		// Réseau coupé, service arrêté ou délai dépassé : pour l'appelant, c'est la même situation.
		return fmt.Errorf("%w : %w", member.ErrEventsUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusBadRequest:
		return member.ErrEventNotFound
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("%w : statut %d", member.ErrEventsUnavailable, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("réponse de events illisible : %w", err)
	}
	return nil
}
