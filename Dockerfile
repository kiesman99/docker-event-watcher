FROM golang:1.25-alpine

WORKDIR /app

COPY go.mod go.sum /
RUN go mod download

CMD ["sh", "-c", "go run ./cmd/main.go"]