# 🔔 Real-Time Notification System

A production-grade, real-time notification system built with **Go microservices**, supporting multi-channel delivery (Email, SMS, Push) with high scalability, reliability, and observability.

## 📐 System Architecture

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                           NOTIFICATION SYSTEM                                    │
│                                                                                  │
│  ┌──────────┐     ┌──────────────────┐     ┌───────────────────┐                │
│  │  Client   │────▶│  API Service     │────▶│  Kafka            │                │
│  │  (REST)   │     │  :8080           │     │  (Message Queue)  │                │
│  └──────────┘     │  • JWT Auth       │     │  • notifications  │                │
│                   │  • Rate Limiting  │     │  • notifications  │                │
│  ┌──────────┐     │  • Validation     │     │    -dlq           │                │
│  │  Client   │     └──────────────────┘     └───────┬───────────┘                │
│  │  (WS)    │────▶┌──────────────────┐              │                            │
│  └──────────┘     │  WebSocket GW    │     ┌────────▼──────────┐                │
│                   │  :8083           │     │  Worker Service   │                │
│                   │  • Connections   │     │  • Kafka Consumer │                │
│                   │  • Redis Pub/Sub │     │  • Retry Logic    │                │
│                   └──────────────────┘     │  • DLQ Handler    │                │
│                          ▲                 └───┬─────┬─────┬───┘                │
│                          │                     │     │     │                      │
│                   ┌──────┤                     │ gRPC│     │                      │
│                   │Redis │              ┌──────▼┐ ┌──▼───┐ ┌▼──────┐            │
│                   │Pub/Sub│             │Email  │ │SMS   │ │Push   │            │
│                   │      │              │:50051 │ │:50052│ │:50053 │            │
│                   │      └──────────────│(Mock) │ │(Mock)│ │→Redis │            │
│                   │                     └───────┘ └──────┘ └───────┘            │
│                   │                                                              │
│  ┌────────────┐   │   ┌────────────┐                                            │
│  │ PostgreSQL │   │   │ Prometheus │──▶ Grafana (:3000)                         │
│  │ (Storage)  │   │   │ (Metrics)  │                                            │
│  └────────────┘   │   └────────────┘                                            │
│                   │                                                              │
│  ┌────────────┐   │                                                              │
│  │   Redis    │───┘                                                              │
│  │ (Cache/PS) │                                                                  │
│  └────────────┘                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

## 🏗️ Service Communication

```
┌──────────────┐  REST/HTTP   ┌──────────────┐  Kafka      ┌──────────────┐
│    Client     │────────────▶│  API Service  │────────────▶│    Worker    │
└──────────────┘              └──────────────┘              └──────┬───────┘
                                                                   │
                                                          gRPC     │
                                               ┌──────────────────┼──────────────────┐
                                               │                  │                  │
                                        ┌──────▼──────┐  ┌───────▼──────┐  ┌────────▼─────┐
                                        │   Email Svc  │  │   SMS Svc    │  │   Push Svc   │
                                        │   :50051     │  │   :50052     │  │   :50053     │
                                        └─────────────┘  └──────────────┘  └──────┬────────┘
                                                                                    │
                                                                           Redis    │
                                                                           Pub/Sub  │
                                        ┌──────────────┐                           │
                              WebSocket │   WS Gateway  │◀──────────────────────────┘
                    Client ◀────────────│   :8083       │
                                        └──────────────┘
```

## 📁 Project Structure

```
notification/
├── go.work                         # Go workspace
├── proto/                          # Protobuf/gRPC definitions
│   ├── go.mod
│   └── notification/v1/
│       ├── notification.proto      # Protocol Buffer schema
│       └── notification_grpc.go    # Generated gRPC code
├── shared/                         # Shared libraries
│   ├── go.mod
│   ├── config/config.go            # Environment config
│   ├── logger/logger.go            # Zerolog structured logging
│   ├── database/database.go        # PostgreSQL + migrations
│   ├── redis/redis.go              # Redis client wrapper
│   ├── kafka/kafka.go              # Kafka producer/consumer + DLQ
│   ├── models/models.go            # Domain types
│   └── middleware/middleware.go     # JWT, rate limit, metrics
├── api-service/                    # REST API (Fiber)
│   ├── main.go
│   ├── handlers/notification.go    # Request handlers
│   ├── routes/routes.go            # Route configuration
│   └── Dockerfile
├── worker-service/                 # Kafka consumer
│   ├── main.go
│   ├── processor/processor.go      # Notification processor
│   └── Dockerfile
├── websocket-gateway/              # WebSocket server
│   ├── main.go
│   ├── hub/hub.go                  # Connection manager
│   └── Dockerfile
├── email-service/                  # Mock email (gRPC)
│   ├── main.go
│   └── Dockerfile
├── sms-service/                    # Mock SMS (gRPC)
│   ├── main.go
│   └── Dockerfile
├── push-service/                   # Push via Redis (gRPC)
│   ├── main.go
│   └── Dockerfile
├── docker/
│   ├── docker-compose.yml          # Infrastructure stack
│   ├── docker-compose.services.yml # Application services
│   ├── prometheus.yml
│   ├── grafana-datasources.yml
│   └── grafana-dashboards.yml
├── deploy/kubernetes/
│   ├── namespace.yaml
│   ├── config.yaml
│   └── manifests.yaml
├── grafana/dashboards/
│   └── notifications.json          # Grafana dashboard
└── README.md
```

## 🗄️ Database Schema

```sql
-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(20),
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- User notification preferences
CREATE TABLE user_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    channel VARCHAR(20) NOT NULL,  -- 'email', 'sms', 'push'
    enabled BOOLEAN DEFAULT true,
    quiet_hours_start TIME,
    quiet_hours_end TIME,
    UNIQUE(user_id, channel)
);

-- Notifications
CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(500) NOT NULL,
    message TEXT NOT NULL,
    priority VARCHAR(20) DEFAULT 'normal',
    status VARCHAR(20) DEFAULT 'pending',
    scheduled_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Per-channel delivery tracking
CREATE TABLE notification_channels (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    notification_id UUID REFERENCES notifications(id) ON DELETE CASCADE,
    channel VARCHAR(20) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    attempts INT DEFAULT 0,
    last_error TEXT,
    sent_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

## 🚀 Quick Start

### Prerequisites

- **Docker** and **Docker Compose** (v2.x)
- **Go 1.23+** (for local development)

### Start Everything

```bash
cd docker

# 1. Start infrastructure (PostgreSQL, Redis, Kafka, Prometheus, Grafana)
docker-compose up -d

# 2. Start application services
docker-compose -f docker-compose.services.yml up --build -d

# Rebuild a single service after code changes
docker-compose -f docker-compose.services.yml up --build -d api-service
```

This starts the full stack:
- **PostgreSQL** — `:15432`
- **Redis** — `:16379`
- **Kafka** — `:19092`
- **API Service** — `:18080`
- **WebSocket Gateway** — `:18083`
- **Email Service** — `:15051` (gRPC)
- **SMS Service** — `:15052` (gRPC)
- **Push Service** — `:15053` (gRPC)
- **Worker Service** — `:19090` (metrics)
- **Prometheus** — `:19094`
- **Grafana** — `:13000` (admin/admin)

### Verify Services

```bash
# Health check
curl http://localhost:18080/health

# Expected response:
# {"status":"ok","service":"api-service","timestamp":"..."}
```

## 📡 API Reference

### Authentication

Generate a JWT token:

```bash
curl -X POST http://localhost:18080/api/v1/auth/token \
  -H "Content-Type: application/json" \
  -d '{"user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"}'
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_at": "2026-03-12T11:35:29Z"
}
```

Use the token in subsequent requests:
```bash
export TOKEN="<your-token>"
```

### Create Notification

```bash
curl -X POST http://localhost:18080/api/v1/notifications \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
    "title": "Order Confirmed",
    "message": "Your order #12345 has been confirmed and is being processed.",
    "priority": "high",
    "channels": ["email", "sms", "push"]
  }'
```

Response:
```json
{
  "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
  "title": "Order Confirmed",
  "message": "Your order #12345 has been confirmed and is being processed.",
  "priority": "high",
  "status": "pending",
  "channels": ["email", "sms", "push"],
  "created_at": "2026-03-11T11:35:29Z"
}
```

### Batch Create Notifications

```bash
curl -X POST http://localhost:18080/api/v1/notifications/batch \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "notifications": [
      {
        "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
        "title": "Flash Sale!",
        "message": "50% off all items for the next 2 hours",
        "priority": "critical",
        "channels": ["push", "email"]
      },
      {
        "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
        "title": "New Feature",
        "message": "Check out our new dashboard",
        "priority": "low",
        "channels": ["email"]
      }
    ]
  }'
```

### Get Notification

```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:18080/api/v1/notifications/<notification-id>
```

### List Notifications

```bash
# With pagination and filters
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:18080/api/v1/notifications?page=1&page_size=20&status=pending"
```

### Scheduled Notifications

```bash
curl -X POST http://localhost:18080/api/v1/notifications \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
    "title": "Scheduled Reminder",
    "message": "Your appointment is tomorrow at 10 AM",
    "priority": "normal",
    "channels": ["sms", "push"],
    "scheduled_at": "2026-03-12T04:00:00Z"
  }'
```

### User Preferences

```bash
# Get preferences
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:18080/api/v1/users/a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11/preferences

# Update preferences
curl -X PUT http://localhost:18080/api/v1/users/a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11/preferences \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '[
    {"channel": "email", "enabled": true},
    {"channel": "sms", "enabled": false},
    {"channel": "push", "enabled": true, "quiet_hours_start": "22:00", "quiet_hours_end": "08:00"}
  ]'
```

## 🔌 WebSocket Usage

### Connect

```javascript
// JavaScript client
const token = "your-jwt-token";
const ws = new WebSocket(`ws://localhost:18083/ws?token=${token}`);

ws.onopen = () => {
    console.log('Connected to notification stream');
};

ws.onmessage = (event) => {
    const notification = JSON.parse(event.data);
    console.log('Received:', notification);
    // {
    //   notification_id: "...",
    //   user_id: "...",
    //   title: "Order Confirmed",
    //   message: "Your order has been confirmed",
    //   priority: "high",
    //   channel: "push",
    //   timestamp: "2026-03-11T11:35:29Z"
    // }
};

ws.onclose = () => {
    console.log('Disconnected');
};
```

### Using wscat (CLI)

```bash
# Install wscat
npm install -g wscat

# Connect (replace with your token)
wscat -c "ws://localhost:18083/ws?token=$TOKEN"
```

## 📊 Observability

### Prometheus Metrics

Available at each service's `/metrics` endpoint:

| Metric | Type | Description |
|--------|------|-------------|
| `notifications_created_total` | Counter | Total notifications created |
| `notifications_processed_total` | Counter | Processed notifications by channel & status |
| `notification_processing_duration_seconds` | Histogram | Processing latency per channel |
| `http_requests_total` | Counter | HTTP requests by method, path, status |
| `http_request_duration_seconds` | Histogram | HTTP request latency |
| `websocket_active_connections` | Gauge | Active WebSocket connections |
| `kafka_consumer_lag` | Gauge | Kafka consumer lag |

### Grafana Dashboard

Open `http://localhost:13000` (admin/admin) to see the pre-configured dashboard:

- **Notifications/sec** — Creation and processing rates
- **Delivery Success Rate** — Per-channel success percentage
- **Processing Latency** — p95/p99 latency histograms
- **HTTP Request Rate** — API traffic breakdown
- **WebSocket Connections** — Active real-time connections
- **Kafka Consumer Lag** — Queue backlog monitoring

## 🔧 Configuration

All services are configured via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP server port |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `notification` | Database user |
| `DB_PASSWORD` | `notification` | Database password |
| `DB_NAME` | `notification_db` | Database name |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `KAFKA_BROKERS` | `localhost:9092` | Kafka broker addresses |
| `JWT_SECRET` | `...` | JWT signing secret |
| `GRPC_EMAIL_ADDR` | `localhost:50051` | Email service gRPC address |
| `GRPC_SMS_ADDR` | `localhost:50052` | SMS service gRPC address |
| `GRPC_PUSH_ADDR` | `localhost:50053` | Push service gRPC address |
| `LOG_FORMAT` | `console` | Log format (`console` or `json`) |
| `LOG_LEVEL` | `info` | Log level |

## ☸️ Kubernetes Deployment

```bash
# Create namespace and config
kubectl apply -f deploy/kubernetes/namespace.yaml
kubectl apply -f deploy/kubernetes/config.yaml

# Deploy all services
kubectl apply -f deploy/kubernetes/manifests.yaml

# Check status
kubectl -n notification-system get pods
kubectl -n notification-system get services
```

## 🧪 Load Testing

```bash
# Install hey (HTTP load generator)
go install github.com/rakyll/hey@latest

# Get a token first
TOKEN=$(curl -s -X POST http://localhost:18080/api/v1/auth/token \
  -H "Content-Type: application/json" \
  -d '{"user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"}' | jq -r '.token')

# Load test - 1000 requests, 50 concurrent
hey -n 1000 -c 50 \
  -m POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11","title":"Load Test","message":"Testing","priority":"normal","channels":["email"]}' \
  http://localhost:18080/api/v1/notifications
```

## 🔑 Key Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| HTTP Framework | Fiber v2 | High performance, Express-like API |
| Logging | Zerolog | Zero-allocation structured JSON logging |
| Message Queue | Kafka | Distributed, durable, partition-based scaling |
| Database | PostgreSQL (pgxpool) | Native Go driver, connection pooling |
| Cache/Pub-Sub | Redis | In-memory speed, pub/sub for WebSocket fan-out |
| Inter-Service | gRPC | Type-safe, efficient binary protocol |
| Metrics | Prometheus | Industry standard, pull-based |
| Auth | JWT (HS256) | Stateless, scalable authentication |

## 📈 Scalability Design

- **Workers scale horizontally** — Kafka consumer groups auto-balance partitions
- **Multiple WebSocket servers** — Redis pub/sub ensures all connected clients receive notifications regardless of which server they're connected to
- **Connection pooling** — PostgreSQL (`pgxpool`) and Redis connection pools sized for throughput
- **Async processing** — All notification delivery is asynchronous via Kafka
- **Batch support** — Batch API endpoints and Kafka batch publishing for high throughput
- **Rate limiting** — Token bucket rate limiter protects the API

## 🛡️ Reliability

- **Retry with exponential backoff** — Failed deliveries retry up to 3 times with 2x backoff
- **Dead Letter Queue** — Failed messages after max retries are sent to a DLQ for investigation
- **Graceful shutdown** — All services handle SIGINT/SIGTERM for clean shutdown
- **Health checks** — Every service exposes `/health` endpoints
- **Container restart policies** — Docker Compose uses `restart: on-failure`

## 📄 License

MIT
