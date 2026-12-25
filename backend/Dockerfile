# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/bin/api ./cmd/api

# Runtime stage
FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 appuser
COPY --from=builder /app/bin/api /app/api
COPY --from=builder /app/db/migrations /app/db/migrations

USER appuser
EXPOSE 8080

ENTRYPOINT ["/app/api"]
