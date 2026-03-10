# ---------- Build Stage ----------
FROM golang:1.25-alpine AS builder

# Install git (required for go mod in some cases)
RUN apk add --no-cache git

WORKDIR /app

# Copy go mod files first (better layer caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire project
COPY . .

# Build the application
# (Do NOT force GOARCH unless needed)
RUN CGO_ENABLED=0 GOOS=linux \
    go build -ldflags="-w -s" -o app ./cmd


# ---------- Runtime Stage ----------
FROM gcr.io/distroless/base-debian12

WORKDIR /app

# Copy compiled binary from builder
COPY --from=builder /app/app ./app

# Expose your service port
EXPOSE 8081

# Run as non-root user (distroless best practice)
USER nonroot:nonroot

# Start application
CMD ["./app"]