FROM golang:1.25-alpine AS builder

# Referring to: https://docs.docker.com/guides/golang/build-images/

RUN apk add --no-cache git
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .

# Build the Go program
RUN CGO_ENABLED=0 GOOS=linux go build -o blockchain-server ./web/blockchain

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/blockchain-server .
EXPOSE 8080

# Start the service
CMD ["./blockchain-server"]
