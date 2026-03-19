# Notification Infrastructure Platform - Architecture & AI Context

This document provides a comprehensive overview of the Notification Infrastructure Platform for future AI agents and developers. It explains the system design, the dynamic provider routing logic, the plugin adapters, and the database schema.

## System Overview
The platform is a multi-tenant, horizontally scalable notification system designed for production use. It supports dynamic configuration of external providers (SMTP, SES, SendGrid, Twilio, FCM) without requiring code deployments or service restarts, achieved via a Redis-backed configuration cache and a plugin/adapter architecture.

### Core Services
1. **admin-api** (Port 8082): Go Fiber REST API. Manages tenants, applications, API keys, templates, and **Dynamic Providers**. Contains the routes for the frontend dashboard.
2. **api-service** (Port 8080): Go Fiber REST API. The ingestion point for notifications. Validates requests, stores them in Postgres, and drops `NotificationEvent` messages onto Kafka topics.
3. **worker-service** (Port 8081): Consumes Kafka events. Implements exponential backoff, retry logic, and fallback mechanic orchestration. Makes gRPC calls to specific channel services.
4. **email-service** (Port 50051): gRPC Server. Loads the dynamically configured Email providers from Redis/Postgres and executes real deliveries via standard adapter plugins.
5. **sms-service** (Port 50052): gRPC Server. Executes SMS deliveries.
6. **push-service** (Port 50053): gRPC Server. Executes Push notifications via Firebase Cloud Messaging (FCM).
7. **websocket-gateway** (Port 8083): Real-time WebSocket server for in-app notifications. Subscribes to Redis pub/sub channels.
8. **dashboard** (Port 5173): React/TypeScript + Vite frontend. Provides administration, analytics, API Key generation, and Provider Configuration.

## Dynamic Provider Configuration Module

### The Problem it Solves
Traditionally, changing an SMTP password or switching from Twilio to MessageBird requires updating environment variables and restarting instances. This platform moves provider credentials and routing logic into the database, managed by the Admin UI. 

### The Flow
1. **Admin UI**: Admin adds a new Email provider (e.g., SendGrid). The `admin-api` encrypts the API Key using AES-256-GCM (`shared/crypto`) and stores it in the `provider_configs` table.
2. **Fallback Chains**: Operators configure a fallback chain (e.g., Try SES first, if it fails, try SendGrid).
3. **Delivery**:
   - `worker-service` receives an email request from Kafka.
   - It calls `email-service` via gRPC.
   - `email-service` calls `sharedRedis.GetCachedFallbackChain(ctx, accountID, "email")`.
   - It iterates through the chain:
     - Decrypts credentials.
     - Uses the Factory pattern (`adapters.NewSender()`) to instantiate the correct plugin (SMTP, SES, SendGrid).
     - Calls `sender.Send()`.
     - Records the success/failure to the `provider_health_status` table.
     - If it fails, it moves to the next provider in the chain.

## Core Plugin Architecture (Adapters)
To add a new provider (e.g., Mailgun), an AI agent only needs to:
1. Add "mailgun" to the `providerCredentialFields` in `admin-api/handlers/providers.go` list.
2. Add the Form fields in `dashboard/src/components/ProviderForm.tsx`.
3. Create `email-service/adapters/mailgun.go` implementing the `Sender` interface.
4. Add the `case "mailgun":` switch in `email-service/adapters/sender.go`.
*Note: No changes are required to the worker, the database schema, or the core routing logic.*

## Database Schema Highlights
- `notifications` and `notification_channels`: Tracks the status of every message.
- `provider_configs`: Stores dynamic providers. `credentials_encrypted` holds JSON credentials encrypted with `PROVIDER_ENCRYPTION_KEY`.
- `provider_health_status`: Real-time tracking of success/failure counts per provider.
- `fallback_order`: Integer column in `provider_configs` dictating the failover sequence.

## Technology Stack
- **Backend Language**: Go (Golang 1.23)
- **Frontend Language**: TypeScript + React + Vite + Tailwind CSS
- **Database**: PostgreSQL (pgx/v5)
- **Cache / PubSub**: Redis
- **Message Broker**: Kafka
- **Inter-service RPC**: gRPC / Protobuf
- **Containerization**: Docker & Docker Compose (`docker-compose up -d`)

## Key Directories
- `admin-api/`, `api-service/`, `email-service/`, `sms-service/`, `push-service/`, `worker-service/`
- `shared/` (Models, Config, Crypto, Redis, Postgres, Kafka Middleware)
- `dashboard/` (React Frontend)
- `docker/` (Composer files & init scripts)

## AI Agent Instructions
If asked to extend this project:
1. **Always use specific tools** (e.g., `grep_search` instead of `grep` inside bash).
2. Look at `shared/models/models.go` first when extending database structures.
3. Keep frontend changes visually rich, utilizing the modern aesthetic defined in `dashboard/index.css`.
4. When editing adapters, preserve the `ctx` cancellation logic.
