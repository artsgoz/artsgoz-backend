# Build from the repository root:
# docker build -t artsgoz-backend .
FROM golang:1.27-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/main ./cmd \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/migrate ./cmd/migrate

FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app \
    && mkdir -p /app/uploads/avatars \
    && chown -R app:app /app/uploads
WORKDIR /app

COPY --from=builder /app/main ./main
COPY --from=builder /app/migrate ./migrate
COPY --from=builder /app/migrations ./migrations

USER app
CMD ["./main"]
