FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/tiket-in .

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 appuser

WORKDIR /app

COPY --from=builder /out/tiket-in /app/tiket-in
RUN mkdir -p /app/logs && chown -R appuser:appuser /app

USER appuser

EXPOSE 3000

ENTRYPOINT ["/app/tiket-in"]
