FROM node:20-alpine AS frontend-builder

WORKDIR /app

COPY frontend/package*.json ./frontend/
RUN npm --prefix frontend ci

COPY frontend ./frontend
COPY web ./web
RUN npm --prefix frontend run build

FROM golang:1.25.5-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
COPY --from=frontend-builder /app/web/static/app ./web/static/app

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/order-pack-calculator ./cmd/server

FROM alpine:3.22

RUN adduser -D -u 10001 appuser

WORKDIR /app

COPY --from=builder /out/order-pack-calculator /usr/local/bin/order-pack-calculator

ENV PORT=8080

EXPOSE 8080

USER appuser

ENTRYPOINT ["order-pack-calculator"]
