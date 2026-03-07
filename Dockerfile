# syntax=docker/dockerfile:1

# ── Stage 1: UI Build ────────────────────────────────────────────────────────
FROM node:22-alpine AS ui-builder

WORKDIR /ui
COPY ui/package.json ui/package-lock.json ./
RUN npm ci
COPY ui/ ./
RUN npm run build

# ── Stage 2: Go Build ────────────────────────────────────────────────────────
FROM golang:1.25.5-alpine AS builder

WORKDIR /build

COPY api/go.mod api/go.sum ./api/
RUN cd api && go mod download

# Copy catalog into embed location
COPY catalog/models.yaml ./api/internal/catalog/models.yaml

# Copy UI dist into embed location
COPY --from=ui-builder /ui/dist ./api/cmd/server/dist/

COPY api/ ./api/
RUN cd api && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /dot-ip ./cmd/server

# ── Stage 3: Runtime ─────────────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /dot-ip /dot-ip

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/dot-ip"]
