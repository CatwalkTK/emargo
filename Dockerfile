# Go API for Cloud Run (default backend image)
# Build: docker build -f Dockerfile -t shacho-checker-api .
# Context: repository root, uses apps/api

FROM golang:1.22-alpine AS builder
WORKDIR /src/apps/api
RUN apk add --no-cache ca-certificates git
COPY apps/api/go.mod ./
COPY apps/api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /api ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /api /app/api
ENV PORT=8080
EXPOSE 8080
USER nobody
ENTRYPOINT ["/app/api"]
