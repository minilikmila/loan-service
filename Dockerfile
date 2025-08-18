# ----------- Build Stage -----------
FROM golang:1.21-alpine AS builder

# Install git and sqlc
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Install sqlc and generate database code
RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
RUN sqlc generate

# Build the Go application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/server/main.go

# ----------- Final Stage -----------
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Copy data files (if needed)
COPY --from=builder /app/data ./data

# Copy .env file for configuration (optional, if your app loads it)
COPY --from=builder /app/.env .env

# Expose the application port (uncomment if needed)
EXPOSE 8080

# Run the application
CMD ["./main"]