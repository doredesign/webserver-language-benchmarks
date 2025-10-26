# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy everything
COPY . .

# Download dependencies and tidy (creates go.sum)
RUN go mod tidy && go mod download

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/main .

EXPOSE 8081

CMD ["./main"]
