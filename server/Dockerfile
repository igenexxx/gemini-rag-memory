# Stage 1: Build the Go binary
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

WORKDIR /app

# Copy and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build a statically linked binary for maximum portability
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o memory-server cmd/main.go

# Stage 2: Final minimal image
FROM alpine:latest

# Add certificates for HTTPS requests (if needed by libraries)
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/memory-server .

# Create an empty memory.json to ensure correct permissions
RUN touch memory.json

# Standard MCP stdio transport doesn't need EXPOSE, 
# but we'll include it if the user wants to switch to SSE
EXPOSE 8080

# Command to run the server
ENTRYPOINT ["./memory-server"]
