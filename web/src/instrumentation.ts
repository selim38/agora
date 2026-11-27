import { registerOTel } from "@vercel/otel";

// Traçage distribué (voir docs/adr/008). Next.js crée déjà un span par rendu de page et par fetch ;
// on demande en plus de transmettre l'en-tête « traceparent » aux services Go, pour qu'ils
// rattachent leurs spans à la même trace. Sans collecteur configuré, rien n'est activé.
export function register() {
  if (!process.env.OTEL_EXPORTER_OTLP_ENDPOINT) return;

  const services = [process.env.EVENTS_API_URL, process.env.MEMBERS_API_URL].filter((url): url is string => !!url);
  registerOTel({
    serviceName: "web",
    instrumentationConfig: {
      fetch: { propagateContextUrls: services },
    },
  });
}
