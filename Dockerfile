FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o revio ./cmd/main.go

# Final stage
FROM alpine:latest

# Install git for git operations
RUN apk --no-cache add git

WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /app/revio .

# Set executable permissions
RUN chmod +x revio

# Default command
CMD ["./revio"]
