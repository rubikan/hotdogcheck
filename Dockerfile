FROM golang:1.26.2-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/hotdogcheck ./cmd/hotdogcheck

FROM alpine:3.22

RUN addgroup -S app && adduser -S -G app app && apk add --no-cache ca-certificates wget

WORKDIR /app

COPY --from=builder /out/hotdogcheck /app/hotdogcheck

ENV PORT=8080
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- "http://127.0.0.1:${PORT}/healthz" >/dev/null || exit 1

USER app
ENTRYPOINT ["/app/hotdogcheck"]
