# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /pulsevote-server .

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app
COPY --from=builder /pulsevote-server /app/pulsevote-server

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/pulsevote-server"]
