FROM golang:1.24-alpine AS builder
RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY .env ./

RUN go build -o /build/bin/backend ./backend

FROM alpine:latest

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /build/bin/backend ./
COPY --from=builder /app/migrations ./migrations

EXPOSE 8000

CMD ["./backend"]
