# Multi-stage Dockerfile for MARU Go API
# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/maru-api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/maru-migrate ./cmd/migrate

# Final minimal production stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata && \
    addgroup -S maru && adduser -S maru -G maru

WORKDIR /home/maru

COPY --from=builder /app/maru-api /home/maru/maru-api
COPY --from=builder /app/maru-migrate /home/maru/maru-migrate
COPY --from=builder /app/migrations /home/maru/migrations

USER maru

EXPOSE 8080

ENTRYPOINT ["/home/maru/maru-api"]
