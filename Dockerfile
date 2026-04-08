FROM golang:1.23-alpine AS builder

RUN apk add --no-cache make

WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download 2>/dev/null || true

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /redis-server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /redis-cli ./cmd/cli

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

RUN adduser -D -u 1000 redis

WORKDIR /data

COPY --from=builder /redis-server /usr/local/bin/redis-server
COPY --from=builder /redis-cli /usr/local/bin/redis-cli

RUN chown -R redis:redis /data

USER redis

EXPOSE 6379

ENTRYPOINT ["redis-server"]
