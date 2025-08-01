FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY broker/ ./broker/
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/broker-bin ./broker/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates wget
WORKDIR /root/

COPY --from=builder /app/broker-bin ./broker
RUN chmod +x ./broker

EXPOSE 8081

CMD ["./broker"]