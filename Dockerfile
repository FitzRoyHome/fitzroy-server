FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/fitzroy-server ./cmd/main.go

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/fitzroy-server .

RUN mkdir -p /app/storage

EXPOSE 3100

ENTRYPOINT ["./fitzroy-server"]