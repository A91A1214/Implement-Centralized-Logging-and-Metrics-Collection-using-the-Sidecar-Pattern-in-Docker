# Centralized Logging and Metrics Collection using Sidecar Pattern

This project demonstrates the Sidecar Pattern in a microservices architecture using Docker Compose. It includes three application services (User, Product, Order), each equipped with a logging sidecar and a metrics sidecar.

## Architecture

- **Application Services**: Simple Go web servers that write JSON logs to a shared volume and expose Prometheus metrics.
- **Logging Sidecar**: Tails the application's log file, enriches it with `service_name` and `environment`, and forwards it to a central aggregator.
- **Metrics Sidecar**: Scrapes the application's `/metrics` endpoint, adds labels, and re-exposes them on a dedicated port.
- **Log Aggregator**: A mock service that receives and stores logs from all sidecars.

## Prerequisites

- Docker
- Docker Compose

## Getting Started

1. Clone the repository.
2. Create a `.env` file from `.env.example`:
   ```bash
   cp .env.example .env
   ```
3. Start the application:
   ```bash
   docker compose up -d --build
   ```

## Verification

### 1. Health Checks
Check if all containers are healthy:
```bash
docker compose ps
```

### 2. Centralized Logging
Trigger a log entry by visiting an application service:
```bash
curl http://localhost:3001/
```
Verify the log in the aggregator:
```bash
curl http://localhost:8080/logs
```
You should see a JSON object enriched with `service_name` and `environment`.

### 3. Enriched Metrics
Fetch metrics from a metrics sidecar:
```bash
curl http://localhost:9101/metrics
```
Verify that the metrics contain the added labels `service_name="user-service"` and `environment="development"`.

## Project Structure

- `user-service/`, `product-service/`, `order-service/`: Application source and Dockerfiles.
- `logging-sidecar/`: Logic for tailing and forwarding logs.
- `metrics-sidecar/`: Logic for scraping and enriching metrics.
- `log-aggregator/`: Centralized log storage.
- `docker-compose.yml`: Orchestration of the entire stack.
