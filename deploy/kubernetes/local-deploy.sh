#!/bin/bash
set -e

SERVICES=("api-service" "worker-service" "websocket-gateway" "email-service" "sms-service" "push-service" "admin-api")

echo "Building local Docker images..."
for SERVICE in "${SERVICES[@]}"; do
    echo "Building $SERVICE..."
    docker build -t "notification-system/$SERVICE:latest" -f "../../$SERVICE/Dockerfile" ../../
done

echo "Applying Kubernetes manifests..."
kubectl apply -f namespace.yaml
kubectl apply -f config.yaml
kubectl apply -f manifests.yaml
kubectl apply -f observability.yaml

echo "All components applied! You can check the status using: kubectl get pods -n notification-system"
