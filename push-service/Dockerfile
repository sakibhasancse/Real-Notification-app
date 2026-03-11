# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY shared/ ./shared/
COPY proto/ ./proto/
COPY push-service/ ./push-service/

WORKDIR /app/push-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/push-service .

# Runtime stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/bin/push-service .

EXPOSE 50053 9093
ENTRYPOINT ["./push-service"]
