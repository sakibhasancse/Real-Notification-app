# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy shared dependencies first for caching
COPY shared/ ./shared/
COPY proto/ ./proto/
COPY api-service/ ./api-service/

WORKDIR /app/api-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/api-service .

# Runtime stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/bin/api-service .

EXPOSE 8080
ENTRYPOINT ["./api-service"]
