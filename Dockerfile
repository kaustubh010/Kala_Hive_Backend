FROM golang:1.26-alpine AS builder

WORKDIR /src

# Required for HTTPS requests during dependency downloads
RUN apk add --no-cache ca-certificates

# Copy dependency files first
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy application source
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o /out/api ./cmd/api


# =========================
# Runtime
# =========================

FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /out/api /app/api

# Your application needs migrations at runtime
COPY migrations /app/migrations

EXPOSE 8080

CMD ["/app/api"]