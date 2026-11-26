# Étape 1 : compilation. L'image Go complète ne sert qu'à construire le binaire.
FROM golang:1.27-alpine AS build
WORKDIR /src

# Les dépendances d'abord : cette couche reste en cache tant que go.mod et go.sum ne changent pas.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/events ./cmd/events \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# Étape 2 : exécution. Image distroless : ni shell ni gestionnaire de paquets, utilisateur non root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /app/
USER nonroot:nonroot
EXPOSE 8081
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 CMD ["/app/events", "healthcheck"]
ENTRYPOINT ["/app/events"]
