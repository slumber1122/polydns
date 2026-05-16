FROM golang:1.22-alpine AS builder

RUN apk add --no-cache wireguard-tools

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /polydns ./cmd/polydns
RUN CGO_ENABLED=0 go build -o /polydns-bootstrap ./cmd/polydns-bootstrap

FROM alpine:3.19

RUN apk add --no-cache wireguard-tools iptables

COPY --from=builder /polydns /usr/local/bin/polydns
COPY --from=builder /polydns-bootstrap /usr/local/bin/polydns-bootstrap

ENTRYPOINT ["polydns"]