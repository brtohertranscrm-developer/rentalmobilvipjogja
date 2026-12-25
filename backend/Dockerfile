FROM golang:1.26-alpine AS builder
WORKDIR /src

RUN go install github.com/a-h/templ/cmd/templ@v0.3.1118

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN templ generate
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -o /out/seed ./cmd/seed

FROM alpine:3.21
RUN apk add --no-cache ca-certificates libwebp-tools tzdata && \
    adduser -D -u 10001 appuser
WORKDIR /app

COPY --from=builder /out/server /app/server
COPY --from=builder /out/seed /app/seed
COPY static /app/static
COPY seed_media /app/seed_media

RUN mkdir -p /app/data /app/uploads && chown -R appuser:appuser /app
USER appuser

ENV PORT=8080 DB_PATH=/app/data/agnibtrans.db UPLOAD_DIR=/app/uploads SEED_MEDIA_DIR=/app/seed_media
EXPOSE 8080
CMD ["/app/server"]
