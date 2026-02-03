# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /forge

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

COPY --from=builder /forge /usr/local/bin/forge

# Create config directory
RUN mkdir -p /root/.config/forge

ENTRYPOINT ["forge"]
CMD ["mcp", "serve"]
