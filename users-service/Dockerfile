# Stage 1: Build the Go binary
FROM golang:1.25.4-alpine AS builder

# Set the Current Working Directory inside the container
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
RUN go mod download

# Copy the source code
COPY . .

# Build the Go app
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/main ./cmd/main.go


# Stage 2: Create the final, lightweight image
FROM alpine:latest

WORKDIR /app

# Install timezone data and ca-certificates
RUN apk add --no-cache tzdata ca-certificates

# Copy the compiled binary from the builder stage
COPY --from=builder /app/main .

# Copy the configuration file
COPY configs/config.yaml ./configs/

# Expose the port that the application will listen on
EXPOSE 8080

# Command to run the executable
CMD ["./main"]