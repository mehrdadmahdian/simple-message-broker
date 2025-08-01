FROM golang:1.21-alpine

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY producer/ ./producer/

# Build and run directly
CMD ["go", "run", "./producer/main.go"]