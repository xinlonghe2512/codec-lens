# Build stage
FROM golang:1.27.4-alpine3.24 AS builder

WORKDIR /app

# Install dependencies required for fetching Go modules.
RUN apk add --no-cache ca-certificates git

# Cache Go dependencies.
COPY go.mod go.sum ./
RUN go mod download

# Copy application source.
COPY . .

# Build a statically linked Linux binary.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /app/main ./cmd/app

RUN go clean -modcache

# Run stage
FROM alpine:3.24

# Install CA certificates for HTTPS requests.
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /app/data \
    && chown -R app:app /app

# Copy compiled binary.
COPY --from=builder --chown=app:app /app/main ./main

USER app

EXPOSE 8080

ENTRYPOINT ["./main"]