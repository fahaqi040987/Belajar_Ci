# Stage 1: Build
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

# Install templ
RUN go install github.com/a-h/templ/cmd/templ@latest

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

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /src/static ./static
COPY --from=builder /src/db/migrations ./db/migrations

RUN mkdir -p /app/static/upload

EXPOSE 8800

CMD ["./server"]
