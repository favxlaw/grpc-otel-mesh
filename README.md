# grpc-otel-mesh

Four Go services wired together over gRPC with end-to-end OpenTelemetry tracing, a Jaeger backend, and an HTTP gateway that ties it all together.

The purpose is to have a working system you can run locally, send real requests through, and observe in Jaeger. It is a full trace from HTTP ingress through gRPC fan-out to upstream validation and stock reservation. Each service is an isolated Go module with its own go.mod, so the dependency surface and build context for each container stays minimal. Running the stack gives you a live service dependency graph and waterfall traces that show exactly where time is spent and where failures originate.

## Architecture

The gateway accepts HTTP requests and translates them to gRPC calls against order-service. Order-service fans out concurrently to user-service (to validate the requesting user) and inventory-service (to check stock availability), then calls inventory-service a second time to reserve stock once both checks pass. All four services export spans to the OTel Collector, which forwards them to Jaeger.

```
  HTTP client
      |
      v
  gateway :8080
      |
      | gRPC
      v
  order-service :50051
      |
      +------ gRPC ------> user-service :50053
      |                     (ValidateUser)
      +------ gRPC ------> inventory-service :50052
                            (CheckStock)
      |
      | gRPC (after both checks pass)
      v
  inventory-service :50052
  (ReserveStock)

  All services --> OTel Collector :4317 --> Jaeger :4317
```

**gateway** — HTTP server (`net/http`). Translates `POST /orders` and `GET /orders/{id}` to gRPC calls on order-service. Maps gRPC status codes back to HTTP status codes on the response.

**order-service** — gRPC server. Owns the order state (in-memory map). Runs user validation and stock check concurrently via `errgroup`, then calls ReserveStock sequentially once both pass.

**inventory-service** — gRPC server. Holds a thread-safe stock map populated from an environment variable at startup. Re-validates available quantity under the write lock on reservation to close the check-then-act race.

**user-service** — gRPC server. Holds a user map populated from an environment variable at startup. Returns `valid=false` (not an error) for inactive users; returns `codes.NotFound` if the user ID does not exist.

## Prerequisites

- Go 1.22
- Docker
- Docker Compose

## Running it

```bash
git clone https://github.com/mabdullahsari/grpc-otel-mesh.git
cd grpc-otel-mesh
docker compose up --build
```

The stack seeds inventory and users via environment variables already set in `docker-compose.yml`. To override them before starting:

```bash
export INITIAL_STOCK="item-001:100,item-002:5,item-003:0"
export INITIAL_USERS="user-001:Alice Chen:alice@example.com:true,user-002:Bob Smith:bob@example.com:false"
```

Create an order:

```bash
curl -X POST http://localhost:8086/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user-001", "item_id": "item-001", "quantity": 2}'
```

Retrieve an order (replace `{id}` with the `order_id` from the response above):

```bash
curl http://localhost:8086/orders/{id}
```

Jaeger UI is at `http://localhost:16686`. Select any of the four service names from the Service dropdown and search for traces. The `CreateOrder` trace is the most interesting one — it shows the parallel upstream calls and the sequential reservation as distinct spans with accurate timing.

## Configuration

All configuration is via environment variables. Each service validates its config at startup and exits immediately if a required variable resolves to an empty string.

**gateway**

| Variable | Default | Description |
|---|---|---|
| `GATEWAY_PORT` | `8080` | Port the HTTP server listens on |
| `ORDER_SERVICE_ADDR` | `localhost:50051` | gRPC address of order-service |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317` | OTel Collector endpoint |
| `OTEL_SERVICE_NAME` | `gateway` | Service name reported in traces |

**order-service**

| Variable | Default | Description |
|---|---|---|
| `ORDER_PORT` | `50051` | Port the gRPC server listens on |
| `INVENTORY_SERVICE_ADDR` | `localhost:50052` | gRPC address of inventory-service |
| `USER_SERVICE_ADDR` | `localhost:50053` | gRPC address of user-service |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317` | OTel Collector endpoint |
| `OTEL_SERVICE_NAME` | `order-service` | Service name reported in traces |

**inventory-service**

| Variable | Default | Description |
|---|---|---|
| `INVENTORY_PORT` | `50052` | Port the gRPC server listens on |
| `INITIAL_STOCK` | _(empty)_ | Seed stock: `item-id:qty,item-id:qty` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317` | OTel Collector endpoint |
| `OTEL_SERVICE_NAME` | `inventory-service` | Service name reported in traces |

**user-service**

| Variable | Default | Description |
|---|---|---|
| `USER_PORT` | `50053` | Port the gRPC server listens on |
| `INITIAL_USERS` | _(empty)_ | Seed users: `id:name:email:active,...` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `localhost:4317` | OTel Collector endpoint |
| `OTEL_SERVICE_NAME` | `user-service` | Service name reported in traces |

## What the traces show

A successful `CreateOrder` trace has a root span on gateway, a child span on order-service for the handler, and then two child spans from order-service that start at almost the same wall-clock time — one to user-service and one to inventory-service. These two spans run in parallel because order-service fans them out via `errgroup`; the width of their overlap in the Jaeger waterfall is the actual concurrency saving over a sequential implementation. After both complete, a third span to inventory-service appears for `ReserveStock`, sequential by design because it writes state and depends on both checks having passed.

A failed trace tells you which upstream caused the failure without reading the code. If the user span ends with a gRPC `NOT_FOUND` or `FAILED_PRECONDITION` status, the order was rejected at the validation stage. If both upstream spans succeed but the `ReserveStock` span carries a `RESOURCE_EXHAUSTED` status, stock was available when checked but was consumed by a concurrent request before the reservation was written — the TOCTOU window that the write-lock re-check in inventory-service is there to handle. Either way, the span that carries the error tag is unambiguous in the Jaeger UI.

## Project layout

```
grpc-otel-mesh/
|
|- proto/                          # Source .proto files and generated code (canonical copy)
|   |- orders/
|   |   |- orders.proto            # Order service contract
|   |   |- orders.pb.go            # Generated message types
|   |   |- orders_grpc.pb.go       # Generated gRPC client/server interfaces
|   |- inventory/
|   |   |- inventory.proto         # Inventory service contract
|   |   |- inventory.pb.go
|   |   |- inventory_grpc.pb.go
|   |- users/
|       |- users.proto             # User service contract
|       |- users.pb.go
|       |- users_grpc.pb.go
|
|- services/
|   |
|   |- gateway/
|   |   |- main.go                 # Startup, signal handling, graceful shutdown
|   |   |- config.go               # Config struct, env var loading, Validate()
|   |   |- handler.go              # HTTP handlers for POST /orders and GET /orders/{id}
|   |   |- client.go               # gRPC connection to order-service with OTel interceptor
|   |   |- telemetry.go            # OTel tracer provider setup
|   |   |- proto/orders/           # Local copy of orders generated code
|   |   |- go.mod
|   |   |- Dockerfile
|   |
|   |- order/
|   |   |- main.go                 # Startup, signal handling, graceful shutdown
|   |   |- config.go               # Config struct, env var loading, Validate()
|   |   |- server.go               # OrderService implementation, errgroup fan-out
|   |   |- clients.go              # gRPC connections to inventory and user services
|   |   |- telemetry.go            # OTel tracer provider setup
|   |   |- proto/orders/           # Local copy of orders generated code (server side)
|   |   |- proto/inventory/        # Local copy of inventory generated code (client side)
|   |   |- proto/users/            # Local copy of users generated code (client side)
|   |   |- go.mod
|   |   |- Dockerfile
|   |
|   |- inventory/
|   |   |- main.go                 # Startup, signal handling, graceful shutdown
|   |   |- config.go               # Config struct, env var loading, Validate()
|   |   |- server.go               # InventoryService implementation, delegates to store
|   |   |- store.go                # Thread-safe stock map, TOCTOU-safe reservation
|   |   |- telemetry.go            # OTel tracer provider setup
|   |   |- proto/inventory/        # Local copy of inventory generated code
|   |   |- go.mod
|   |   |- Dockerfile
|   |
|   |- user/
|       |- main.go                 # Startup, signal handling, graceful shutdown
|       |- config.go               # Config struct, env var loading, Validate()
|       |- service.go              # UserService implementation and thread-safe user store
|       |- telemetry.go            # OTel tracer provider setup
|       |- proto/users/            # Local copy of users generated code
|       |- go.mod
|       |- Dockerfile
|
|- otel-collector-config.yaml      # Collector config: OTLP receiver, Jaeger exporter
|- docker-compose.yml              # Full stack: all four services, collector, Jaeger
|- go.work                         # Workspace linking all four service modules
|- .gitignore
```
