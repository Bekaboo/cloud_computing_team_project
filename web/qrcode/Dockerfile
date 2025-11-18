FROM golang:1.25-alpine AS builder

# Install protoc and git
RUN apk add --no-cache git protobuf protobuf-dev

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum* ./

# Install protoc Go plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Copy source code
COPY ./web/qrcode ./web/qrcode

# Generate proto files
RUN cd web/qrcode && \
    protoc --go_out=. --go_opt=paths=source_relative \
           --go-grpc_out=. --go-grpc_opt=paths=source_relative \
           proto/auth.proto

# Tidy up dependencies
RUN go mod tidy

# Then download only the needed dependencies
RUN go mod download

# Build the Go program
RUN CGO_ENABLED=0 GOOS=linux go build -o qrcode-server ./web/qrcode

# Final stage: Create minimal runtime image
FROM alpine:latest

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/qrcode-server .

# Expose default port
EXPOSE 8080

# Start the service
CMD ["./qrcode-server"]
