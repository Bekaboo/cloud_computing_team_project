FROM golang:1.25-alpine AS builder

# Referring to: https://docs.docker.com/guides/golang/build-images/

RUN apk add --no-cache git
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum* ./
RUN go mod download

# Copy source code
COPY . .

# Build the Go program
RUN CGO_ENABLED=0 GOOS=linux go build -o blockchain-server ./web/blockchain

# Final stage: Create minimal runtime image
FROM alpine:latest

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/blockchain-server .

# Expose default port
EXPOSE 8080

# Start the service
CMD ["./blockchain-server"]
