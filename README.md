# 🍕 Pizza Operator

This is a simple Kubernetes Operator built using Operator SDK and Go. It manages a custom resource called `Pizza`, and ensures that a specified number of Pods (pizzas!) are always running.

## ✨ Features

- Watches for custom `Pizza` resources
- Creates Pods based on the `replicas` field
- Updates Pizza status with the number of running Pods
- Includes a basic unit test using envtest

## 🛠️ Stack

- Go 1.21+
- Operator SDK v1.33+
- controller-runtime v0.17+
- Kubernetes 1.25+
- envtest for unit testing

## 📁 Project Structure

```
pizza-operator/
├── api/                   # API definition for Pizza CRD
├── config/                # Manifests and samples
├── controllers/           # Reconcile logic for Pizza controller
├── main.go                # Main entrypoint
├── Makefile               # Build and deploy commands
└── README.md              # This file
```

## 🚀 Quick Start

```bash
# Initialize and build
make generate
make manifests

# Build and push Docker image
make docker-build docker-push IMG=<your-registry>/pizza-operator:latest

# Deploy to your cluster
make deploy IMG=<your-registry>/pizza-operator:latest

# Apply sample Pizza resource
kubectl apply -f config/samples/food_v1alpha1_pizza.yaml
```

## 🧪 Run Tests

```bash
make test
```

## 📄 License

MIT License

---

Created on 2025-08-07
