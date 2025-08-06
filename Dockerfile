FROM golang:1.24.5-alpine3.22 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o config-sidecar .

FROM alpine:3.22

WORKDIR /root/

COPY --from=builder /app/config-sidecar .

RUN chmod +x config-sidecar

CMD ["./config-sidecar"]
