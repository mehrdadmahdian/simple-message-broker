FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod main.go ./
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/broker-bin ./main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates wget
WORKDIR /root/

COPY --from=builder /app/broker-bin ./broker
RUN chmod +x ./broker

EXPOSE 8081

CMD ["./broker"]