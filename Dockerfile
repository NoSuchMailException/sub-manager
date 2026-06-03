FROM golang:1.26 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o sub-manager ./cmd/app/main.go

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/sub-manager .
COPY /configs/config.yaml ./configs/config.yaml
COPY docs ./docs

EXPOSE 8080

CMD ["./sub-manager"]
