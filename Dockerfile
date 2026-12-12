
# Stage 1: Build the Go application
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install required certificates and dependencies
RUN apk add --no-cache ca-certificates

# Copy dependency files
COPY go.mod go.sum ./

# Download Go dependencies
RUN go mod download

# Copy application source
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/api

# Stage 2: Production image
FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/server ./server

EXPOSE 8080

CMD ["./server"]
