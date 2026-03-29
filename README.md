# Product Service

Product catalog microservice built with Golang, MongoDB, gRPC, and deployed on Google Kubernetes Engine (GKE).

## Features

- **REST API**: HTTP endpoints for product CRUD operations
- **gRPC API**: High-performance RPC for inter-service communication
- **MongoDB**: NoSQL database for flexible product catalog
- **Docker**: Containerized application
- **Kubernetes**: GKE deployment with health checks
- **Cloud Build**: CI/CD pipeline
- **Istio**: Service mesh ready

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin (HTTP), gRPC
- **Database**: MongoDB
- **Cloud**: Google Cloud Platform (GKE)
- **Container**: Docker
- **Orchestration**: Kubernetes

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/products` | Create product |
| GET | `/api/v1/products` | List products |
| GET | `/api/v1/products/:id` | Get product by ID |
| GET | `/api/v1/products/sku/:sku` | Get product by SKU |
| PUT | `/api/v1/products/:id` | Update product |
| DELETE | `/api/v1/products/:id` | Delete product |

## Quick Start

```bash
# Clone repository
git clone https://github.com/Akhila0678/product-service.git
cd product-service

# Install dependencies
go mod download

# Run MongoDB
docker run -d -p 27017:27017 --name mongodb mongo:7

# Run service
go run cmd/server/main.go
```

The service starts on `http://localhost:8081`

## Docker

```bash
docker build -t product-service .
docker run -p 8081:8081 product-service
```

## GCP Deployment

```bash
# Build and push
docker build -t gcr.io/PROJECT_ID/product-service:v1 .
docker push gcr.io/PROJECT_ID/product-service:v1

# Deploy to GKE
kubectl apply -f deployments/kubernetes/
```

## License

MIT
