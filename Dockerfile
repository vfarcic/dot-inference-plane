# syntax=docker/dockerfile:1

# ── Builder ──────────────────────────────────────────────────────────────────
FROM golang:1.25.5-alpine AS builder

WORKDIR /build

COPY api/go.mod api/go.sum ./api/
RUN cd api && go mod download

COPY api/ ./api/
RUN cd api && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /dot-ip ./cmd/server

# ── Runtime ──────────────────────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /dot-ip /dot-ip

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/dot-ip"]
