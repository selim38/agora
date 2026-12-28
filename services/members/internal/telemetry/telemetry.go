// Package telemetry active le traçage distribué OpenTelemetry : une requête est suivie du navigateur
// jusqu'à MongoDB, en passant par Next.js et les services Go (voir docs/adr/008).
//
// Sans OTEL_EXPORTER_OTLP_ENDPOINT, rien n'est exporté : le service fonctionne exactement pareil.
// Ce paquet est dupliqué dans chaque service, comme httpx (voir docs/adr/001).
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"

	"go.mongodb.org/mongo-driver/v2/event"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// Setup configure le fournisseur de traces global. La fonction renvoyée vide le tampon de spans
// à l'arrêt du service (à appeler avec un contexte borné).
func Setup(ctx context.Context, service string) (shutdown func(context.Context) error, err error) {
	// Le contexte de trace voyage dans l'en-tête W3C « traceparent », quel que soit l'exportateur.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" && os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") == "" {
		return func(context.Context) error { return nil }, nil
	}
	exporter, err := otlptracehttp.New(ctx) // adresse lue dans les variables OTEL_EXPORTER_OTLP_*
	if err != nil {
		return nil, fmt.Errorf("exportateur OTLP : %w", err)
	}
	res, err := resource.New(ctx,
		resource.WithAttributes(attribute.String("service.name", service)),
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
	)
	if err != nil {
		return nil, fmt.Errorf("ressource OpenTelemetry : %w", err)
	}
	provider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter), sdktrace.WithResource(res))
	otel.SetTracerProvider(provider)
	return provider.Shutdown, nil
}

// Middleware crée un span par requête HTTP entrante et reprend la trace transmise par l'appelant.
// Les contrôles de santé (Docker) et /metrics (Prometheus), appelés en boucle, ne sont pas tracés.
func Middleware(next http.Handler, service string) http.Handler {
	return otelhttp.NewHandler(nameAfterRoute(next), service,
		otelhttp.WithFilter(func(r *http.Request) bool {
			return r.URL.Path != "/healthz" && r.URL.Path != "/readyz" && r.URL.Path != "/metrics"
		}),
	)
}

// nameAfterRoute renomme le span d'après le motif de route (« GET /events/{id} ») plutôt que l'URL
// réelle : toutes les requêtes vers une même route sont regroupées, et l'identifiant ne pollue pas
// le nom. Depuis Go 1.23, ServeMux renseigne r.Pattern sur la requête elle-même.
func nameAfterRoute(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		if r.Pattern == "" {
			return
		}
		span := trace.SpanFromContext(r.Context())
		span.SetName(r.Pattern)
		if _, route, ok := strings.Cut(r.Pattern, " "); ok {
			span.SetAttributes(attribute.String("http.route", route))
		}
	})
}

// MongoMonitor crée un span par commande MongoDB (find, insert, update…), rattaché au span
// de la requête HTTP qui l'a déclenchée. Une commande sans trace en cours n'en crée pas : le relais de
// la boîte d'envoi lit la base toutes les deux secondes et remplirait Jaeger de traces vides de sens.
func MongoMonitor() *event.CommandMonitor {
	m := &mongoTracer{tracer: otel.Tracer("agora/mongodb")}
	return &event.CommandMonitor{Started: m.started, Succeeded: m.succeeded, Failed: m.failed}
}

type mongoTracer struct {
	tracer trace.Tracer
	spans  sync.Map // identifiant de requête du pilote -> span en cours
}

func (m *mongoTracer) started(ctx context.Context, e *event.CommandStartedEvent) {
	if !trace.SpanContextFromContext(ctx).IsValid() {
		return
	}
	collection, _ := e.Command.Lookup(e.CommandName).StringValueOK()
	name := e.CommandName
	if collection != "" {
		name += " " + collection
	}
	_, span := m.tracer.Start(ctx, name,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			attribute.String("db.system.name", "mongodb"),
			attribute.String("db.operation.name", e.CommandName),
			attribute.String("db.collection.name", collection),
			attribute.String("db.namespace", e.DatabaseName),
		),
	)
	m.spans.Store(e.RequestID, span)
}

func (m *mongoTracer) succeeded(_ context.Context, e *event.CommandSucceededEvent) {
	if s, ok := m.spans.LoadAndDelete(e.RequestID); ok {
		s.(trace.Span).End()
	}
}

func (m *mongoTracer) failed(_ context.Context, e *event.CommandFailedEvent) {
	if s, ok := m.spans.LoadAndDelete(e.RequestID); ok {
		span := s.(trace.Span)
		err := e.Failure
		if err == nil {
			err = errors.New("échec de la commande MongoDB")
		}
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		span.End()
	}
}
