ARG GO_VERSION=1.25

FROM golang:${GO_VERSION} AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/pet-planet ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/retry_transcode ./cmd/retry_transcode

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata ffmpeg \
    && addgroup -S app \
    && adduser -S app -G app

WORKDIR /app
COPY --from=builder /out/pet-planet /app/pet-planet
COPY --from=builder /out/retry_transcode /app/retry_transcode

RUN chown -R app:app /app
USER app

EXPOSE 8080
ENTRYPOINT ["/app/pet-planet"]
