FROM golang:1.20 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o football-api ./cmd/server/main.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/football-api .

CMD ["./football-api"]