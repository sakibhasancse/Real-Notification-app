# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY shared/ ./shared/
COPY proto/ ./proto/
COPY sms-service/ ./sms-service/

WORKDIR /app/sms-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/sms-service .

# Runtime stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/bin/sms-service .

EXPOSE 50052 9092
ENTRYPOINT ["./sms-service"]
