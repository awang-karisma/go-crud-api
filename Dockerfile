# Build stage
FROM golang:1.24-alpine AS builder

ARG VERSION=dev
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-X main.Version=${VERSION}" -o server ./cmd/server

# Runtime stage
FROM alpine:3.19

RUN adduser -D -u 1000 appuser
WORKDIR /home/appuser

COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

USER appuser

EXPOSE 3000

CMD ["./server"]
