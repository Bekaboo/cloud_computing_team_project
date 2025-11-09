FROM golang:1.25-alpine AS builder

# Referring to: https://docs.docker.com/guides/golang/build-images/

RUN apk add --no-cache git

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum* ./

# Copy source code
COPY ./web/twitter ./web/twitter

# Tidy up dependencies
RUN go mod tidy

# Then download only the needed dependencies
RUN go mod download

# Build the Go program
RUN CGO_ENABLED=0 GOOS=linux go build -o twitter-server ./web/twitter

# Final stage: Create minimal runtime image
FROM alpine:latest

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/twitter-server .

# Copy JSON files from builder
COPY --from=builder /app/web/twitter/*.json ./web/twitter/

# Expose default port
EXPOSE 8080

# Start the service
CMD ["./twitter-server"]
