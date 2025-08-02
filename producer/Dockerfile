FROM golang:1.21-alpine

WORKDIR /app
COPY go.mod main.go ./
RUN go mod download

# Build and run directly
CMD ["go", "run", "./main.go"]