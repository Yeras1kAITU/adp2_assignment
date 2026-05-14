# Assignment 2 - gRPC Migration for Medical Scheduling Platform

## Project Overview and Purpose

This project is a two-service medical scheduling platform that manages doctors and appointments. The system demonstrates a migration from REST to gRPC while preserving Clean Architecture principles. The purpose is to show how microservices can communicate efficiently using gRPC, with clear service boundaries, data ownership, and proper error handling.

## How to Install protoc and Go gRPC Plugins

### Installation Steps

**Linux (Ubuntu/Debian):**
```bash
# Install protoc
sudo apt-get update
sudo apt-get install -y protobuf-compiler

# Install Go plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Add to PATH
export PATH="$PATH:$(go env GOPATH)/bin"
```

**Windows:**
```bash
choco install protoc

go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

# How to Regenerate Stubs from .proto Files
## From the project root directory:

## Generate Doctor Service protos
```bash
cd doctor-service
protoc --go_out=. --go_opt=paths=source_relative \
--go-grpc_out=. --go-grpc_opt=paths=source_relative \
proto/doctor.proto
```

## Generate Appointment Service protos
```bash
cd ../appointment-service
protoc --go_out=. --go_opt=paths=source_relative \
--go-grpc_out=. --go-grpc_opt=paths=source_relative \
proto/appointment.proto
```

# Startup Order (Doctor Service must start first)
## Terminal 1 - Start Doctor Service:
```bash
cd doctor-service
go mod tidy
go run cmd/doctor-service/main.go
```

## Terminal 2 - Start Appointment Service:
```bash
cd appointment-service
go mod tidy
go run cmd/appointment-service/main.go
```

# Service Responsibilities and Data Ownership
## Doctor Service (Port 8081)
### Owns:
- Doctor profiles (ID, full_name, specialization, email, created_at, updated_at)

### Responsibilities:
- Create new doctors with unique email validation
- Retrieve doctor information by ID
- List all registered doctors
- Enforce business rules: full_name required, email required and unique

## Appointment Service (Port 8082)
### Owns:
- Appointment records (ID, title, description, doctor_id, status, created_at, updated_at)

### Responsibilities:
- Create appointments with doctor existence validation (calls Doctor Service)
- Retrieve appointment information by ID 
- List all appointments 
- Update appointment status with transition rules 
- Enforce business rules: title required, doctor_id required, valid status values (new, in_progress, done), no done→new transitions

## Data Ownership Principle: Each service owns its own data completely. Appointment Service never stores doctor data and cannot access Doctor Service's storage directly.

## Proto Contract Description

### Doctor Service (`doctor/proto/doctor.proto`)

| RPC Method | Request | Response | Business Rule | gRPC Status Code |
|-----------|---------|----------|---------------|------------------|
| CreateDoctor | full_name, specialization, email | DoctorResponse (id, full_name, specialization, email) | full_name required, email required and unique | InvalidArgument, AlreadyExists |
| GetDoctor | id | DoctorResponse | Return doctor if ID exists | NotFound |
| ListDoctors | empty | ListDoctorsResponse (repeated DoctorResponse) | Return all stored doctors | OK |

### Appointment Service (`appointment/proto/appointment.proto`)

| RPC Method | Request | Response | Business Rule | gRPC Status Code |
|-----------|---------|----------|---------------|------------------|
| CreateAppointment | title, description, doctor_id | AppointmentResponse (id, title, description, doctor_id, status, created_at, updated_at) | title required, doctor_id required, doctor must exist in Doctor Service | InvalidArgument, FailedPrecondition, Unavailable |
| GetAppointment | id | AppointmentResponse | Return appointment if ID exists | NotFound |
| ListAppointments | empty | ListAppointmentsResponse (repeated AppointmentResponse) | Return all stored appointments | OK |
| UpdateAppointmentStatus | id, status | AppointmentResponse | status must be new/in_progress/done, cannot transition from done to another status | InvalidArgument, NotFound |

## Inter-service Communication

### When Appointment Service Calls Doctor Service

The Appointment Service calls the Doctor Service in the following scenarios:

1. **Before creating an appointment** - To validate that the referenced doctor exists
2. **Not called for GET, LIST, or UPDATE operations** - Only creation requires validation

## Architecture Diagram
```plaintext
┌─────────────────────────────────────────────────────────────────────────┐
│                         gRPC Client (grpcurl)                           │
└─────────────┬─────────────────────────────┬─────────────────────────────┘
              │                             │
              │ gRPC (port 8081)            │ gRPC (port 8082)
              ▼                             ▼
┌─────────────────────────────┐   ┌─────────────────────────────────────┐
│       Doctor Service        │   │        Appointment Service          │
│      gRPC Server :8081      │   │         gRPC Server :8082           │
├─────────────────────────────┤   ├─────────────────────────────────────┤
│ ┌─────────────────────────┐ │   │ ┌─────────────────────────────────┐ │
│ │     gRPC Handler Layer  │ │   │ │       gRPC Handler Layer        │ │
│ │   (doctor_server.go)    │ │   │ │   (appointment_server.go)       │ │
│ │   - Parse proto         │ │   │ │   - Parse proto                 │ │
│ │   - Call use case       │ │   │ │   - Call use case               │ │
│ │   - Return proto        │ │   │ │   - Return proto                │ │
│ └───────────┬─────────────┘ │   │ └───────────┬─────────────────────┘ │
│             │               │   │             │                       │
│ ┌───────────▼─────────────┐ │   │ ┌───────────▼─────────────────────┐ │
│ │      Use Case Layer     │ │   │ │        Use Case Layer           │ │
│ │   (doctor_usecase.go)   │ │   │ │   (appointment_usecase.go)      │ │
│ │   - Business logic      │ │   │ │   - Business logic              │ │
│ │   - Validation          │ │   │ │   - Validation                  │ │
│ │   - Email uniqueness    │ │   │ │   - Status transitions          │ │
│ └───────────┬─────────────┘ │   │ └───────────┬─────────────────────┘ │
│             │               │   │             │                       │
│ ┌───────────▼─────────────┐ │   │ ┌───────────▼─────────────────────┐ │
│ │    Repository Layer     │ │   │ │       Repository Layer          │ │
│ │  (doctor_repository)    │ │   │ │   (appointment_repository)      │ │
│ └───────────┬─────────────┘ │   │ └───────────┬─────────────────────┘ │
│             │               │   │             │                       │
│ ┌───────────▼─────────────┐ │   │ ┌───────────▼─────────────────────┐ │
│ │   In-Memory Database    │ │   │ │       In-Memory Database        │ │
│ └─────────────────────────┘ │   │ └─────────────────────────────────┘ │
└─────────────────────────────┘   └───────────────┬─────────────────────┘
                                                  │
                                                  │ gRPC Call (GetDoctor)
                                                  ▼
                                            ┌─────────────┐
                                            │   Doctor    │
                                            │   Service   │
                                            │    :8081    │
                                            └─────────────┘
```

### How the Communication Works
```plaintext
Appointment Service                    Doctor Service
|                                      |
|--- CreateAppointment Request ------->|
|                                      |
|  1. Parse request                    |
|  2. Call VerifyDoctorExists()        |
|                                      |
|------- GetDoctor RPC call ---------->|
|                                      |
|       (Check if doctor exists)       |
|                                      |
|<------ DoctorResponse or Error ------|
|                                      |
|  3. If doctor exists:                |
|     Create appointment               |
|  4. If doctor doesn't exist:         |
|     Return error to client           |
|                                      |
|<------ AppointmentResponse ----------|
|                                      |
```

### Error Propagation

When the Doctor Service returns an error, the Appointment Service maps it to appropriate gRPC status codes:

| Doctor Service Error | Appointment Service Returns |
|---------------------|---------------------------|
| Doctor not found (NotFound) | FailedPrecondition with message "doctor does not exist" |
| Service unreachable (Unavailable) | Unavailable with message "doctor service unavailable" |
| Network timeout | Unavailable |

## Failure Scenario

### What Happens When Doctor Service is Unavailable

If the Doctor Service is not running or unreachable when creating an appointment:

1. Appointment Service attempts to call `DoctorService.GetDoctor`
2. The gRPC connection fails
3. Appointment Service returns `codes.Unavailable` status
4. Client receives error: "doctor service unavailable: connection refused"
5. No appointment is created (operation fails safely)

**Example test:**
```bash
# Stop Doctor Service (Ctrl+C), then run:
grpcurl -plaintext -d '{
  "title": "Test",
  "description": "Test",
  "doctor_id": "any-id"
}' localhost:8082 appointment.AppointmentService/CreateAppointment
```

## Where Advanced Resilience Patterns Would Fit in Production
1. Timeout Policy
- Where it fits: In the gRPC client connection
- Purpose: Prevents hanging requests when Doctor Service is slow
- Implementation: grpc.WithTimeout(5 * time.Second)

2. Retry Strategy
- Where it fits: In Appointment Service's DoctorClient
- Purpose: Handles transient network failures (0.1% of cases)
- Implementation: Exponential backoff with max 3 retries (100ms, 200ms, 400ms)
- When to retry: Only on Unavailable, DeadlineExceeded (not on NotFound, InvalidArgument)

3. Circuit Breaker
- Where it fits: Wrapping the Doctor Service client
- Purpose: Prevents cascading failures when Doctor Service is down
- Implementation: After 3 consecutive failures, open circuit for 5 seconds
- Benefits: Allows partial system operation, prevents request flooding, automatic recovery

## Trade-off Discussion: REST vs gRPC
### Three Concrete Differences
1. Performance and Efficiency
- REST (JSON/HTTP1.1): Text-based serialization, verbose payloads (~200-300% overhead), no built-in compression, higher latency
- gRPC (Protobuf/HTTP2): Binary serialization, compact payloads (70-80% smaller), built-in compression, 7-10x faster serialization
- Choose gRPC when: Performance matters, internal services, high throughput requirements

2. Contract Enforcement and Type Safety
- REST: Uses OpenAPI/Swagger for documentation (optional), runtime error discovery, no compile-time validation
- gRPC: Strict .proto contract required, compile-time type safety, automatic client/server code generation
- Choose gRPC when: Teams need strong API contracts, multiple languages, prevent contract drift

3. Browser Support and Debugging
- REST: Native browser support (fetch, XMLHttpRequest), human-readable JSON, easy debugging with curl/Postman
- gRPC: Requires grpc-web or proxy (Envoy), binary format not human-readable, needs grpcurl for debugging
- Choose REST when: Building public browser APIs, teams prioritize easy debugging

## When to Choose REST vs gRPC
### Choose REST when:
- Building public APIs consumed by web browsers
- Simple CRUD operations with no performance requirements
- Teams are new to microservices and need easy debugging
- Human-readable payloads are important for debugging

### Choose gRPC when:
- Internal service-to-service communication
- High performance and low latency are critical
- Polyglot environment (services in different languages)
- Real-time streaming data needed (bidirectional streaming)
- Strong type safety and contract enforcement required

## Testing Commands (grpcurl)

### Install grpcurl
```bash
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
```
### Doctor Service Tests
Create a doctor:
```bash
grpcurl -plaintext -d '{
  "full_name": "Dr. Aisha Seitkali",
  "specialization": "Cardiology",
  "email": "a.seitkali@clinic.kz"
}' localhost:8081 doctor.DoctorService/CreateDoctor
```
List all doctors:
```bash
grpcurl -plaintext localhost:8081 doctor.DoctorService/ListDoctors
```
Get doctor by ID:
```bash
grpcurl -plaintext -d '{"id": "your-doctor-id"}' localhost:8081 doctor.DoctorService/GetDoctor
```
### Appointment Service Tests
Create an appointment:
```bash
grpcurl -plaintext -d '{
  "title": "Initial cardiac consultation",
  "description": "Patient referred for palpitations",
  "doctor_id": "your-doctor-id"
}' localhost:8082 appointment.AppointmentService/CreateAppointment
```
List all appointments:
```bash
grpcurl -plaintext localhost:8082 appointment.AppointmentService/ListAppointments
```
Get appointment by ID:
```bash
grpcurl -plaintext -d '{"id": "your-appointment-id"}' localhost:8082 appointment.AppointmentService/GetAppointment
```
Update appointment status:
```bash
grpcurl -plaintext -d '{
  "id": "your-appointment-id",
  "status": "in_progress"
}' localhost:8082 appointment.AppointmentService/UpdateAppointmentStatus
```
### Error Test Cases
Duplicate email:
```bash
grpcurl -plaintext -d '{
  "full_name": "Another Doctor",
  "specialization": "Neurology",
  "email": "a.seitkali@clinic.kz"
}' localhost:8081 doctor.DoctorService/CreateDoctor
```
Invalid doctor ID:
```bash
grpcurl -plaintext -d '{
  "title": "Test",
  "description": "Test",
  "doctor_id": "invalid-id"
}' localhost:8082 appointment.AppointmentService/CreateAppointment
```
Invalid status transition:
```bash
grpcurl -plaintext -d '{
  "id": "appointment-id",
  "status": "invalid"
}' localhost:8082 appointment.AppointmentService/UpdateAppointmentStatus
```
## Troubleshooting
Port already in use
```bash
lsof -i :8081  # Find process using port 8081
kill -9 <PID>   # Kill the process
```
Module not found
```bash
cd doctor-service && go mod tidy
cd ../appointment-service && go mod tidy
```
grpcurl not installed
```bash
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
```
Reflection not working
Ensure reflection is registered in both services:
```bash
import "google.golang.org/grpc/reflection"
reflection.Register(grpcServer)
```

# Assignment 3 - Message Queue & Database Migrations

## Project Overview (What changed from Assignment 2)

This project extends Assignment 2 by adding:

1. **Asynchronous Event-Driven Communication** - After every successful write operation (CreateDoctor, CreateAppointment, UpdateAppointmentStatus), the responsible service publishes a domain event to a message broker. A new third service (Notification Service) subscribes to these events and reacts to them.

2. **Persistent Storage with PostgreSQL** - In-memory maps are replaced with PostgreSQL databases. Each service has its own isolated database with schema managed exclusively through versioned migration files using golang-migrate.

3. **New Notification Service** - A standalone subscriber service that listens for events and logs them as structured JSON to stdout.

**Why these changes:** To demonstrate real-world microservice patterns including asynchronous communication, event-driven architecture, data persistence, and service decoupling.

## Broker Choice: NATS

**Chosen Broker:** NATS (Core)

**Reasons for choosing NATS:**
- Simple setup (single binary, no complex configuration)
- Lightweight and fast for stateless notifications
- Built-in Pub/Sub model without needing to declare exchanges/queues
- Perfect for development and testing environments
- Lower resource consumption compared to RabbitMQ

**Why not RabbitMQ:** For this assignment, durability and guaranteed delivery are not critical requirements. NATS provides sufficient reliability with much simpler configuration.

## Environment Variables

### Doctor Service
| Variable | Default Value | Description |
|----------|---------------|-------------|
| `DATABASE_URL` | `postgres://postgres:password@localhost:5432/doctor_db?sslmode=disable` | PostgreSQL connection string |
| `NATS_URL` | `nats://localhost:4222` | NATS broker connection URL |
| `GRPC_PORT` | `:8081` | gRPC server port |

### Appointment Service
| Variable | Default Value | Description |
|----------|---------------|-------------|
| `DATABASE_URL` | `postgres://postgres:password@localhost:5433/appointment_db?sslmode=disable` | PostgreSQL connection string |
| `NATS_URL` | `nats://localhost:4222` | NATS broker connection URL |
| `GRPC_PORT` | `:8082` | gRPC server port |
| `DOCTOR_SERVICE_URL` | `localhost:8081` | Doctor Service gRPC address |

### Notification Service
| Variable | Default Value | Description |
|----------|---------------|-------------|
| `NATS_URL` | `nats://localhost:4222` | NATS broker connection URL |

## Infrastructure Setup

### Start all infrastructure with Docker Compose

Create `docker-compose.yml`:

```yaml
version: '3.8'
services:
  doctor-db:
    image: postgres:15
    environment:
      POSTGRES_DB: doctor_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    ports:
      - "5432:5432"
  
  appointment-db:
    image: postgres:15
    environment:
      POSTGRES_DB: appointment_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: password
    ports:
      - "5433:5432"
  
  nats:
    image: nats:latest
    ports:
      - "4222:4222"
      - "8222:8222"
    command: -js
```

**Start infrastructure:**
```bash
docker-compose up -d
```

**Stop infrastructure:**
```bash
docker-compose down
```

### Start individual containers manually

```bash
# PostgreSQL for Doctor Service
docker run -d --name doctor-db -e POSTGRES_DB=doctor_db -e POSTGRES_PASSWORD=password -p 5432:5432 postgres:15

# PostgreSQL for Appointment Service
docker run -d --name appointment-db -e POSTGRES_DB=appointment_db -e POSTGRES_PASSWORD=password -p 5433:5432 postgres:15

# NATS Broker
docker run -d --name nats-broker -p 4222:4222 -p 8222:8222 nats:latest -js
```

## Migration Instructions

### Automatic Migrations (Recommended)

Migrations run automatically when each service starts. The services use `golang-migrate` to apply all pending `.up.sql` files from the `migrations/` directory.

### Manual Migration with migrate CLI

**Install migrate CLI:**
```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

**Apply migrations (up):**
```bash
# Doctor Service
migrate -path doctor-service/migrations -database "postgres://postgres:password@localhost:5432/doctor_db?sslmode=disable" up

# Appointment Service
migrate -path appointment-service/migrations -database "postgres://postgres:password@localhost:5433/appointment_db?sslmode=disable" up
```

**Rollback migrations (down):**
```bash
# Doctor Service (rollback 1 migration)
migrate -path doctor-service/migrations -database "postgres://postgres:password@localhost:5432/doctor_db?sslmode=disable" down 1

# Appointment Service (rollback 1 migration)
migrate -path appointment-service/migrations -database "postgres://postgres:password@localhost:5433/appointment_db?sslmode=disable" down 1
```

### Migration Files Location

**Doctor Service:**
- `doctor-service/migrations/000001_create_doctors.up.sql`
- `doctor-service/migrations/000001_create_doctors.down.sql`

**Appointment Service:**
- `appointment-service/migrations/000001_create_appointments.up.sql`
- `appointment-service/migrations/000001_create_appointments.down.sql`

## Service Startup Order

**Order matters!** Start services in this sequence:

### Terminal 1 - Start Infrastructure First
```bash
docker-compose up -d
```

### Terminal 2 - Start Doctor Service (Port 8081)
```bash
cd doctor-service
export DATABASE_URL="postgres://postgres:password@localhost:5432/doctor_db?sslmode=disable"
export NATS_URL="nats://localhost:4222"
go run cmd/doctor-service/main.go
```

### Terminal 3 - Start Appointment Service (Port 8082)
```bash
cd appointment-service
export DATABASE_URL="postgres://postgres:password@localhost:5433/appointment_db?sslmode=disable"
export NATS_URL="nats://localhost:4222"
export DOCTOR_SERVICE_URL="localhost:8081"
go run cmd/appointment-service/main.go
```

### Terminal 4 - Start Notification Service
```bash
cd notification-service
export NATS_URL="nats://localhost:4222"
go run cmd/notification-service/main.go
```

**Why this order:** Doctor Service must be available for Appointment Service's doctor validation. Notification Service can start anytime but should be running before events are published to see logs.

## Event Contract

### Event 1: `doctors.created`

| Field | Type | Description |
|-------|------|-------------|
| event_type | string | Fixed value: "doctors.created" |
| occurred_at | timestamp (RFC3339) | When the event occurred |
| id | string | Doctor's unique identifier |
| full_name | string | Doctor's full name |
| specialization | string | Medical specialty |
| email | string | Doctor's email address |

**Published by:** Doctor Service  
**Trigger:** After successful `CreateDoctor` RPC

**Full JSON Structure:**
```json
{
    "event_type": "doctors.created",
    "occurred_at": "2026-05-03T10:23:44Z",
    "id": "doc-1",
    "full_name": "Dr. Aisha Seitkali",
    "specialization": "Cardiology",
    "email": "a.seitkali@clinic.kz"
}
```

### Event 2: `appointments.created`

| Field | Type | Description |
|-------|------|-------------|
| event_type | string | Fixed value: "appointments.created" |
| occurred_at | timestamp (RFC3339) | When the event occurred |
| id | string | Appointment's unique identifier |
| title | string | Appointment title |
| doctor_id | string | ID of the assigned doctor |
| status | string | Current status (new/in_progress/done) |

**Published by:** Appointment Service  
**Trigger:** After successful `CreateAppointment` RPC

**Full JSON Structure:**
```json
{
    "event_type": "appointments.created",
    "occurred_at": "2026-05-03T10:24:01Z",
    "id": "appt-1",
    "title": "Initial cardiac consultation",
    "doctor_id": "doc-1",
    "status": "new"
}
```

### Event 3: `appointments.status_updated`

| Field | Type | Description |
|-------|------|-------------|
| event_type | string | Fixed value: "appointments.status_updated" |
| occurred_at | timestamp (RFC3339) | When the event occurred |
| id | string | Appointment's unique identifier |
| old_status | string | Previous status |
| new_status | string | New status |

**Published by:** Appointment Service  
**Trigger:** After successful `UpdateAppointmentStatus` RPC

**Full JSON Structure:**
```json
{
    "event_type": "appointments.status_updated",
    "occurred_at": "2026-05-03T10:25:10Z",
    "id": "appt-1",
    "old_status": "new",
    "new_status": "in_progress"
}
```

## Notification Service Explanation

### What It Does

The Notification Service is a standalone subscriber that:
1. Connects to NATS message broker with retry logic
2. Subscribes to all three event subjects: `doctors.created`, `appointments.created`, `appointments.status_updated`
3. Prints each received event as a structured JSON log to stdout
4. Has no gRPC server, no HTTP server, and no database

### How to Read Its Log Output

Each log line is a JSON object with three fields:

```json
{
    "time": "2026-05-03T10:23:44Z",
    "subject": "doctors.created",
    "event": {  }
}
```

### How to Verify Events Arrive During Live Demo

**Step 1:** Start all three services (Doctor, Appointment, Notification)

**Step 2:** In the Notification Service terminal, confirm it shows:
```
Subscribed to: doctors.created
Subscribed to: appointments.created
Subscribed to: appointments.status_updated
Notification Service is running. Waiting for events...
```

**Step 3.1:** Create a doctor using grpcurl in another terminal:
```bash
grpcurl -plaintext -d '{
  "full_name": "Test Doctor",
  "specialization": "Test",
  "email": "test@test.com"
}' localhost:8081 doctor.DoctorService/CreateDoctor
```

**Step 3.2:** Create an appointment using grpcurl in another terminal:
```bash
grpcurl -plaintext -d '{
  "title": "Consultation",
  "description": "Patient with temperature",
  "doctor_id": "ID"
}' localhost:8082 appointment.AppointmentService/CreateAppointment
```

**Step 4:** Check the Notification Service terminal – you should see a JSON log within 1 second:
```json
{"time":"2026-05-03T10:23:44Z","subject":"doctors.created","event":{ }}
```

**Step 5:** Create an appointment and update its status – each operation produces a corresponding log entry.

## Consistency Trade-offs

### What Happens When Broker is Unavailable

**Current (best-effort) behavior:**
- Doctor/Appointment Services: Log a warning but continue (RPC succeeds)
- Published events are lost until broker recovers
- Notification Service: Retries connection with exponential backoff, exits after 5 attempts

**Events that can be lost:**
- Any event published while broker is unavailable
- Events published after DB commit but before NATS publish (if service crashes)

### How Durable Delivery Would Improve Reliability

**1. Outbox Pattern**
- Store events in an `outbox` table within the same database transaction
- Separate publisher reads from outbox and sends to broker
- Guarantees: At-least-once delivery, no event loss on crash

**2. NATS JetStream (vs Core NATS)**
- Persistent message storage on disk
- Message replay and acknowledgment
- Exactly-once delivery with deduplication

**3. RabbitMQ with Publisher Confirms**
- Durable queues survive broker restart
- Publisher confirms guarantee message receipt
- Message acknowledgment prevents loss during consumer crash

**When to use each:**
- **Outbox Pattern:** When database and message broker must stay in sync
- **JetStream:** When using NATS and need persistence
- **RabbitMQ:** When complex routing and guaranteed delivery required

## Broker Comparison: NATS vs RabbitMQ

### Two Concrete Differences

**1. Message Persistence**
- **NATS Core:** No persistence. Messages are delivered only to subscribers currently connected. If no subscriber, message is dropped.
- **RabbitMQ:** Supports durable queues that survive broker restarts. Messages persist to disk and can survive subscriber disconnections.

**2. Complexity / Resource Usage**
- **NATS Core:** Simple setup (single 20MB binary). No exchange/queue configuration needed. Lower memory and CPU usage.
- **RabbitMQ:** Complex setup (Erlang VM, ~180MB Docker image). Requires exchange and queue declarations. Higher resource consumption.

### When to Choose Each Broker

**Choose NATS (Core) when:**
- Development and testing environments
- Stateless notifications (logs, metrics, analytics)
- Simple Pub/Sub with low latency requirements
- Resource-constrained environments
- Fire-and-forget delivery is acceptable

**Choose RabbitMQ when:**
- Production environments with critical events
- Complex routing (direct, topic, headers exchanges)
- Message durability is required
- Need to replay messages after subscriber disconnects
- Guaranteed delivery and acknowledgment patterns needed
- Integration with existing enterprise systems