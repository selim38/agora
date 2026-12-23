package recommend

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/selim38/agora/services/members/internal/member"
)

// Claude recommande des événements avec l'API Claude. Il lit les descriptions, pas seulement les tags,
// et rédige une raison personnalisée. En cas de problème, il se replie sur un autre moteur (Local) :
// une panne du fournisseur d'IA ne casse jamais la page « Mon espace ».
type Claude struct {
	client   anthropic.Client
	model    string
	fallback member.Recommender
	metrics  Metrics
	log      *slog.Logger
}

// Metrics compte les demandes et les replis : vu de l'extérieur, un repli ressemble à un succès.
type Metrics interface {
	ClaudeAsked()
	ClaudeFellBack()
}

// NewClaude crée le moteur. Options supplémentaires : utiles aux tests (URL d'un faux serveur).
func NewClaude(apiKey, model string, fallback member.Recommender, metrics Metrics, log *slog.Logger, opts ...option.RequestOption) *Claude {
	base := []option.RequestOption{
		option.WithAPIKey(apiKey),
		option.WithRequestTimeout(12 * time.Second),
		option.WithMaxRetries(1),
	}
	return &Claude{
		client:   anthropic.NewClient(append(base, opts...)...),
		model:    model,
		fallback: fallback,
		metrics:  metrics,
		log:      log,
	}
}

const systemPrompt = `Tu es l'assistant d'un réseau d'affaires. On te donne le profil d'un membre et une liste d'événements à venir.
Choisis au plus 3 événements qui lui seront le plus utiles, du plus pertinent au moins pertinent.
Pour chacun, écris en français une raison courte (une phrase, 25 mots maximum), qui s'adresse au membre en le vouvoyant et cite ce qui le concerne dans l'événement.
N'utilise que les identifiants fournis. Si aucun événement ne convient, renvoie une liste vide.`

// outputSchema contraint la réponse : le modèle ne peut renvoyer que ce JSON.
var outputSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "recommendations": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "eventId": {"type": "string"},
          "reason": {"type": "string"}
        },
        "required": ["eventId", "reason"],
        "additionalProperties": false
      }
    }
  },
  "required": ["recommendations"],
  "additionalProperties": false
}`)

// promptEvent est ce qu'on envoie au modèle pour chaque événement : le strict nécessaire.
type promptEvent struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Date        string   `json:"date"`
	City        string   `json:"city"`
	Tags        []string `json:"tags"`
	Description string   `json:"description"`
}

// Recommend implémente member.Recommender.
func (c *Claude) Recommend(ctx context.Context, m member.Member, registered []string, upcoming []member.EventInfo) ([]member.Recommendation, string, error) {
	c.metrics.ClaudeAsked()
	recs, err := c.ask(ctx, m, upcoming)
	if err != nil {
		c.metrics.ClaudeFellBack()
		c.log.WarnContext(ctx, "recommandations Claude indisponibles, repli sur l'algorithme local", "err", err)
		return c.fallback.Recommend(ctx, m, registered, upcoming)
	}
	return recs, "claude", nil
}

func (c *Claude) ask(ctx context.Context, m member.Member, upcoming []member.EventInfo) ([]member.Recommendation, error) {
	events := make([]promptEvent, 0, len(upcoming))
	for _, ev := range upcoming {
		events = append(events, promptEvent{
			ID: ev.ID, Title: ev.Title, Date: ev.StartsAt.Format("2006-01-02"), City: ev.City,
			Tags: ev.Tags, Description: truncate(ev.Description, 400),
		})
	}
	// Données personnelles minimales : ni nom, ni e-mail. Seuls l'entreprise et les centres d'intérêt
	// servent à recommander.
	payload, err := json.Marshal(map[string]any{
		"membre":     map[string]any{"entreprise": m.Company, "centresInteret": m.Interests},
		"evenements": events,
	})
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:     c.model,
		MaxTokens: 2048,
		System:    []anthropic.BetaTextBlockParam{{Text: systemPrompt}},
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(string(payload))),
		},
		OutputConfig: anthropic.BetaOutputConfigParam{
			// Tâche courte de classement : un effort faible suffit et répond plus vite.
			Effort: anthropic.BetaOutputConfigEffortLow,
			Format: anthropic.BetaJSONOutputFormatParam{Schema: outputSchema},
		},
		// Si un filtre de sécurité refuse la requête, l'API la rejoue sur le modèle de repli recommandé.
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	})
	if err != nil {
		return nil, fmt.Errorf("appel à l'API Claude : %w", err)
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return nil, errors.New("requête refusée par le modèle")
	}

	var text strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			text.WriteString(t.Text)
		}
	}
	var out struct {
		Recommendations []member.Recommendation `json:"recommendations"`
	}
	if err := json.Unmarshal([]byte(text.String()), &out); err != nil {
		return nil, fmt.Errorf("réponse JSON illisible : %w", err)
	}
	return out.Recommendations, nil
}

func truncate(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "…"
}
