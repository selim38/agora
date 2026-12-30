// Package apiclient lit en HTTP ce que l'annonce ne contient pas : l'événement chez events, l'adresse du
// membre chez members.
package apiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/selim38/agora/services/notifications/internal/notification"
)

// Client implémente notification.Platform.
type Client struct {
	eventsURL  string
	membersURL string
	serviceKey string // exigée par members pour donner une adresse (voir docs/adr/013)
	http       *http.Client
}

// New crée un client.
func New(eventsURL, membersURL, serviceKey string) *Client {
	return &Client{eventsURL: eventsURL, membersURL: membersURL, serviceKey: serviceKey, http: &http.Client{Timeout: 3 * time.Second}}
}

// Event lit un événement.
func (c *Client) Event(ctx context.Context, id string) (notification.Event, error) {
	var event notification.Event
	err := c.get(ctx, c.eventsURL+"/events/"+url.PathEscape(id), nil, &event)
	return event, err
}

// Contact lit l'adresse et le prénom d'un membre.
func (c *Client) Contact(ctx context.Context, memberID string) (notification.Contact, error) {
	var contact notification.Contact
	err := c.get(ctx, c.membersURL+"/internal/members/"+url.PathEscape(memberID)+"/contact",
		http.Header{"X-Service-Key": {c.serviceKey}}, &contact)
	return contact, err
}

// get ne renvoie ErrNotFound que pour un 404. Tout autre refus, même un 401, se répare sans toucher à
// l'annonce (une clé mal réglée, par exemple) : elle doit rester dans la file.
func (c *Client) get(ctx context.Context, address string, header http.Header, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	if header != nil {
		req.Header = header
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return notification.ErrNotFound
	default:
		return fmt.Errorf("statut inattendu %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return fmt.Errorf("réponse illisible : %w", err)
	}
	return nil
}
