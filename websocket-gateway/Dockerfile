# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY shared/ ./shared/
COPY proto/ ./proto/
COPY websocket-gateway/ ./websocket-gateway/

WORKDIR /app/websocket-gateway
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/websocket-gateway .

# Runtime stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/bin/websocket-gateway .

EXPOSE 8083
ENTRYPOINT ["./websocket-gateway"]
