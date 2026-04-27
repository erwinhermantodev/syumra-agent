FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o bot-router .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bot-router .
CMD ["./bot-router"]
