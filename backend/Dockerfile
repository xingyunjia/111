FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -ldflags "-s -w" -o guoyang-backend .

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /app/guoyang-backend .
COPY --from=builder /app/docs ./docs
COPY --from=builder /app/uploads ./uploads

RUN mkdir -p /app/storage && \
    chown -R appuser:appgroup /app

USER appuser

EXPOSE 8092

ENV APP_ENV=production \
    DB_DRIVER=sqlite \
    DB_PATH=/app/guoyang.db \
    USE_LOCAL_STORAGE=true \
    LOCAL_STORAGE_PATH=/app/uploads \
    PORT=8092

HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget -q --spider http://localhost:8092/health/live || exit 1

CMD ["./guoyang-backend"]