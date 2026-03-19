FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy shared dependencies first for caching
COPY shared/ ./shared/
COPY proto/ ./proto/
COPY admin-api/ ./admin-api/

WORKDIR /app/admin-api
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/admin-api .

# Runtime stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app
COPY --from=builder /app/bin/admin-api .

EXPOSE 8082
ENTRYPOINT ["./admin-api"]
