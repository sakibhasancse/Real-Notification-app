$ErrorActionPreference = "Stop"

$services = "api-service", "worker-service", "websocket-gateway", "email-service", "sms-service", "push-service", "admin-api"

Write-Host "Building local Docker images..."
foreach ($service in $services) {
    Write-Host "Building $service..."
    docker build -t "notification-system/$service`:latest" -f "../../$service/Dockerfile" ../../
}

Write-Host "Applying Kubernetes manifests..."
kubectl apply -f namespace.yaml
kubectl apply -f config.yaml
kubectl apply -f manifests.yaml
kubectl apply -f observability.yaml

Write-Host "All components applied! You can check the status using: kubectl get pods -n notification-system"
