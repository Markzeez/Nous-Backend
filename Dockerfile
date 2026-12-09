# # ---- Build stage ----
# FROM golang:1.25-alpine AS builder

# WORKDIR /app

# RUN apk add --no-cache git ca-certificates

# # Cache dependencies separately from source
# COPY go.mod go.sum ./
# RUN go mod download

# COPY . .

# RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o medcon ./cmd/server

# # ---- Final stage ----
# FROM alpine:3.19

# RUN apk add --no-cache ca-certificates \
#     && adduser -D -u 1000 appuser

# WORKDIR /app

# COPY --from=builder /app/medcon .
# COPY .env.example .env.example

# USER appuser

# EXPOSE 8080

# CMD ["./medcon"]

FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 8080
CMD ["./server"]