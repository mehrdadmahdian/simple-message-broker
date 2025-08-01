FROM golang:1.21-alpine

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY consumer/ ./consumer/

# Build and run directly
CMD ["go", "run", "./consumer/main.go"]