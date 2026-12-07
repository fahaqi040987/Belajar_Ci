# Stage 1: Build
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

# Install templ (PIN versi yang sama dengan go.mod — `@latest` bisa butuh Go lebih baru)
RUN go install github.com/a-h/templ/cmd/templ@v0.3.1001

WORKDIR /src

# Download dependencies first (cache layer)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and generate
COPY . .
RUN templ generate
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# Stage 2: Runtime
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S app && adduser -S -G app app

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /src/static ./static
COPY --from=builder /src/db/migrations ./db/migrations

RUN mkdir -p /app/static/upload && chown -R app:app /app

USER app

EXPOSE 8800

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -q --spider http://127.0.0.1:8800/ || exit 1

CMD ["./server"]
