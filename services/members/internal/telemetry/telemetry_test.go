package telemetry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/event"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// recorder installe un fournisseur de traces qui garde les spans en mémoire.
func recorder(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	rec := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	return rec
}

func attr(s sdktrace.ReadOnlySpan, key string) string {
	for _, a := range s.Attributes() {
		if string(a.Key) == key {
			return a.Value.String()
		}
	}
	return ""
}

func TestSetupWithoutEndpointIsNoop(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")
	shutdown, err := Setup(context.Background(), "members")
	if err != nil {
		t.Fatal(err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("arrêt : %v", err)
	}
}

func TestMiddlewareNamesSpanAfterRoute(t *testing.T) {
	rec := recorder(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /me/registrations/{eventId}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	h := Middleware(mux, "members")

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/me/registrations/abc123", nil))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", nil))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))

	spans := rec.Ended()
	if len(spans) != 1 {
		t.Fatalf("%d spans, 1 attendu (ni les contrôles de santé ni /metrics ne sont tracés)", len(spans))
	}
	if spans[0].Name() != "GET /me/registrations/{eventId}" || attr(spans[0], "http.route") != "/me/registrations/{eventId}" {
		t.Errorf("span = %q, route = %q", spans[0].Name(), attr(spans[0], "http.route"))
	}
}

func TestMiddlewareContinuesIncomingTrace(t *testing.T) {
	rec := recorder(t)
	if _, err := Setup(context.Background(), "members"); err != nil { // installe le propagateur W3C
		t.Fatal(err)
	}
	h := Middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), "members")
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/me", nil)
	r.Header.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	h.ServeHTTP(httptest.NewRecorder(), r)

	spans := rec.Ended()
	if len(spans) != 1 || spans[0].SpanContext().TraceID().String() != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("le span doit rejoindre la trace de l'appelant : %+v", spans)
	}
	if spans[0].Parent().SpanID().String() != "00f067aa0ba902b7" {
		t.Errorf("parent = %s", spans[0].Parent().SpanID())
	}
}

func TestMongoMonitor(t *testing.T) {
	rec := recorder(t)
	mon := MongoMonitor()
	ctx, parent := otel.Tracer("test").Start(t.Context(), "requête")
	cmd, err := bson.Marshal(bson.D{{Key: "find", Value: "registrations"}, {Key: "filter", Value: bson.D{}}})
	if err != nil {
		t.Fatal(err)
	}

	defer parent.End()

	mon.Started(ctx, &event.CommandStartedEvent{Command: cmd, DatabaseName: "agora_members", CommandName: "find", RequestID: 1})
	mon.Succeeded(ctx, &event.CommandSucceededEvent{CommandFinishedEvent: event.CommandFinishedEvent{CommandName: "find", RequestID: 1}})
	mon.Started(ctx, &event.CommandStartedEvent{Command: cmd, DatabaseName: "agora_members", CommandName: "find", RequestID: 2})
	mon.Failed(ctx, &event.CommandFailedEvent{CommandFinishedEvent: event.CommandFinishedEvent{CommandName: "find", RequestID: 2}, Failure: errors.New("délai dépassé")})
	// Hors de toute requête, comme le relais de la boîte d'envoi.
	mon.Started(t.Context(), &event.CommandStartedEvent{Command: cmd, DatabaseName: "agora_members", CommandName: "find", RequestID: 3})
	mon.Succeeded(t.Context(), &event.CommandSucceededEvent{CommandFinishedEvent: event.CommandFinishedEvent{CommandName: "find", RequestID: 3}})

	spans := rec.Ended()
	if len(spans) != 2 {
		t.Fatalf("%d spans, 2 attendus (aucun pour une commande hors requête)", len(spans))
	}
	if spans[0].Name() != "find registrations" || attr(spans[0], "db.collection.name") != "registrations" || attr(spans[0], "db.namespace") != "agora_members" {
		t.Errorf("span = %q %v", spans[0].Name(), spans[0].Attributes())
	}
	if spans[1].Status().Code != codes.Error || spans[1].Status().Description != "délai dépassé" {
		t.Errorf("un échec doit marquer le span en erreur : %+v", spans[1].Status())
	}
}
