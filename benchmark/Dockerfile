# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy everything
COPY . .

# Download dependencies and build
RUN go mod tidy && go mod download && \
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bench .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/bench .

# Default: run benchmark with moderate load
# Note: When overriding this CMD, you must re-specify the server URLs using Docker service names
CMD ["./bench", "-n", "1000", "-c", "100", "-e", "all", "-rust", "http://rust-server:8080", "-go", "http://go-server:8081", "-cpu-iterations", "10", "-memory-size", "100000", "-io-queries", "10", "-parallelism", "4"]
