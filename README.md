# Boilerplate GoFiber HexArch

A robust boilerplate project using [Fiber](https://github.com/gofiber/fiber) for building high-performance web applications with Hexagonal Architecture principles.

---

## 🧱 Project Structure

This project follows Hexagonal Architecture, separating core logic from infrastructure and framework dependencies.

```
.
├── cmd/                    # Application entrypoint
│   └── main.go             # App starts here
├── internal/               # Application core logic and adapters
│   ├── adapters/           # Frameworks and external drivers
│   │   ├── app/            # Application-specific logic
│   │   ├── core/           # Business logic, use cases
│   │   ├── framework/      # Fiber, MongoDB, EventManager, gRPC, etc.
│   │   └── infrastructure/ # Database, messaging, tracing, etc.
│   └── ports/              # Interfaces (Ports) used by the core logic
├── proto/                  # gRPC or Protobuf definitions
├── router/                 # HTTP routing setup
├── util/                   # Shared utility functions
└── go.mod                  # Go module definition
```

---

## 🚀 Getting Started

### Prerequisites

- Go 1.23.1+
- MongoDB
- RabbitMQ
- Redis
- OpenTelemetry Collector (optional)
- Protobuf

### Setup

```bash
git clone <your_repo>
cd boilerplate-gofiber-hexarch

# Install dependencies
go mod tidy
```

Create a `.env` file with your environment configurations (MongoDB, RabbitMQ, Redis, OTEL, etc.).

---

## 🧰 Major Dependencies

| Package                                       | Description                    |
|----------------------------------------------|--------------------------------|
| `github.com/gofiber/fiber/v2`                | Fast HTTP web framework        |
| `go.mongodb.org/mongo-driver`                | MongoDB driver                 |
| `github.com/rabbitmq/amqp091-go`             | RabbitMQ client                |
| `go.opentelemetry.io/otel`                   | Observability (metrics/traces) |
| `github.com/spf13/viper`                     | Config management              |
| `github.com/joho/godotenv`                   | Load env files                 |
| `github.com/golang/mock`                     | Mocking for unit testing       |
| `gitlab.edot.id/edot/core-api/...`           | Internal core API SDKs         |

---

## 📦 Features

- Hexagonal Architecture (Ports and Adapters)
- High-performance HTTP server with Fiber
- MongoDB integration
- RabbitMQ integration via custom SDK
- OpenTelemetry tracing and metrics
- Configurable via `.env` and Viper
- Mocking support for unit tests

---

## 🧪 Run the Application

```bash
go run cmd/server/main.go
```

---

## 🧪 Running Unit Tests

```bash
make test
```

## 🧪 Running Fuzz Tests

App-level fuzz tests:

```bash
make app-product-fuzz-test
```

Core-level fuzz tests:

```bash
make core-product-fuzz-test
```

To generate mocks:

```bash
mockgen -source=internal/ports/your_interface.go -destination=internal/mocks/your_interface_mock.go
```

---

## 📡 API Documentation

Base URL: http://localhost:4000

Fiber Port: 4000

Native Port: 4001

All endpoints require a Bearer token

### Create Product

POST /products/v1

```json
{
  "code": "P001",
  "name": "Product 001"
}
```

### Edit Product

PUT /products/v1/:id

```json
{
  "code": "P001",
  "name": "Product 001",
  "status": "inactive"
}
```

### Delete Product

DELETE /products/v1/:id

### Get Product By ID

GET /products/v1/:id

### Get Product List

GET /products/v1

### Bulk Create Products

POST /products/v1/bulk

```bash
[
  {
    "code": "P001",
    "name": "Product 001"
  }
]
```

---

## 📈 Observability

This project integrates OpenTelemetry for distributed tracing and metrics:

- `github.com/gofiber/contrib/otelfiber/v2`
- `go.opentelemetry.io/otel`
- `sdk-otel-go`

You can connect this to a local OTEL Collector or any supported backend (Jaeger, Tempo, etc.).

---

## 📬 Message Queue Integration

Supports RabbitMQ using:

- `github.com/rabbitmq/amqp091-go`
- `sdk-mq-go` for simplified abstraction
- `sdk-event-manager-go` for event handling (if )

---

## ⚠️ To use `sdk-event-manager-go`, your service must:
- Connect to the same MongoDB database that is being watched by the event manager.
- Connect to RabbitMQ instance that is configured in the event manager.

---

## 🔒 License

This project is proprietary. Please contact the Edot R&D team for access or licensing information.

---

## 👨‍💻 Author

Maintained by Edot R&D Team.