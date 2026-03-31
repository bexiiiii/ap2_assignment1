# AP2 Assignment 1: Doctor Appointment Microservices

This project implements a small medical scheduling platform composed of two REST-based services:

- `doctor-service` owns doctor profiles.
- `appointment-service` owns appointments and validates doctor existence through the Doctor Service over HTTP.

The code follows Clean Architecture inside each service. Handlers are thin, business rules stay in use cases, repositories own persistence concerns, and domain models do not depend on Gin or JSON transport types.

## Project Overview

The system demonstrates:

- bounded contexts with clear responsibilities,
- separate data ownership per service,
- synchronous REST communication between services,
- failure handling when the Doctor Service is unavailable,
- a structure that can be extended without moving business logic into HTTP handlers.

For local checking, `go run .` starts both services together:

- Doctor Service: `http://localhost:8081`
- Appointment Service: `http://localhost:8082`

The root launcher exists only to satisfy the single-command requirement from the assignment. The actual service entrypoints are still separated under `cmd/doctor-service` and `cmd/appointment-service`, so each service can run independently.

Each service can also be started independently:

```bash
go run ./cmd/doctor-service
go run ./cmd/appointment-service
```

## Architecture Diagram

Rendered diagram: [docs/architecture.svg](docs/architecture.svg)

The Mermaid source is also available in [docs/architecture.md](docs/architecture.md).

![Architecture Diagram](docs/architecture.svg)

```mermaid
flowchart LR
    Client[Client / Postman / curl]

    subgraph DoctorBC[Doctor bounded context]
        DoctorAPI[Doctor Service REST API]
        DoctorUC[Doctor Use Cases]
        DoctorRepo[(Doctor Repository)]
    end

    subgraph AppointmentBC[Appointment bounded context]
        AppointmentAPI[Appointment Service REST API]
        AppointmentUC[Appointment Use Cases]
        AppointmentRepo[(Appointment Repository)]
        DoctorHTTP[Outbound Doctor HTTP Client]
    end

    Client --> DoctorAPI
    Client --> AppointmentAPI

    DoctorAPI --> DoctorUC --> DoctorRepo
    AppointmentAPI --> AppointmentUC --> AppointmentRepo
    AppointmentUC --> DoctorHTTP -->|GET /doctors/{id}| DoctorAPI
```

## Service Responsibilities

### Doctor Service

Owns and manages doctor profile data:

- create doctor,
- get doctor by ID,
- list doctors,
- enforce required `full_name`,
- enforce required unique `email`.

### Appointment Service

Owns and manages appointment data:

- create appointment,
- get appointment by ID,
- list appointments,
- update appointment status,
- validate doctor existence through the Doctor Service,
- enforce allowed statuses: `new`, `in_progress`, `done`,
- prevent transition from `done` back to `new`.

## Folder Structure And Dependency Flow

```text
.
├── cmd/
│   ├── doctor-service/
│   └── appointment-service/
├── docs/
├── internal/
│   ├── doctor/
│   │   ├── app/
│   │   ├── model/
│   │   ├── repository/
│   │   ├── transport/http/
│   │   └── usecase/
│   └── appointment/
│       ├── app/
│       ├── client/httpclient/
│       ├── model/
│       ├── repository/
│       ├── transport/http/
│       └── usecase/
├── main.go
└── README.md
```

Dependency direction inside each service:

1. `transport/http` depends on `usecase`.
2. `usecase` depends on interfaces.
3. `repository` and `client/httpclient` implement those interfaces.
4. `app` wires the concrete dependencies together.
5. `model` stays framework-agnostic.

This keeps the delivery layer thin and preserves Dependency Inversion.

## Inter-Service Communication

The Appointment Service calls the Doctor Service over REST before creating an appointment and before updating appointment status.

HTTP contract used for validation:

- Request: `GET /doctors/{id}`
- `200 OK`: doctor exists, operation may continue
- `404 Not Found`: doctor does not exist, appointment operation is rejected
- network error / timeout / unexpected response: appointment operation is rejected with `503 Service Unavailable`

The Appointment Service never reads Doctor Service storage directly.

## Why This Is Not A Shared-Database Design

Each service has its own repository implementation and its own in-memory data store. The Appointment Service does not know how doctor data is stored. It only knows the Doctor Service HTTP contract. This preserves service boundaries and prevents hidden coupling through shared persistence.

## Failure Scenario

If the Doctor Service is unavailable while the Appointment Service validates a doctor:

- the appointment operation does not continue,
- the client receives a clear `503 Service Unavailable` response,
- the failure is logged inside the Appointment Service.

The project already uses an HTTP client timeout. In a production system, the next resilience steps would be:

- retry only for safe/idempotent operations when appropriate,
- circuit breaker to stop hammering an unhealthy dependency,
- better observability around dependency latency and error rate.

## Microservices Trade-Offs Compared With A Monolith

Benefits in this assignment:

- explicit bounded contexts,
- independent ownership of doctor and appointment data,
- clean demonstration of inter-service contracts,
- easier reasoning about where each business rule belongs.

Trade-offs:

- more operational complexity than a monolith,
- dependency on network reliability,
- additional failure modes such as timeouts and unavailable services,
- more boilerplate for communication and error handling.

## How To Run

### Option 1: Start both services together

```bash
go run .
```

### Option 2: Start services separately

Terminal 1:

```bash
go run ./cmd/doctor-service
```

Terminal 2:

```bash
go run ./cmd/appointment-service
```

Optional environment variables:

```bash
DOCTOR_SERVICE_ADDR=:8081
APPOINTMENT_SERVICE_ADDR=:8082
DOCTOR_SERVICE_URL=http://127.0.0.1:8081
```

## API Examples

The Postman collection is available in [docs/postman_collection.json](docs/postman_collection.json).

### Create a doctor

```bash
curl -X POST http://localhost:8081/doctors \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Dr. Aisha Seitkali",
    "specialization": "Cardiology",
    "email": "a.seitkali@clinic.kz"
  }'
```

### Get all doctors

```bash
curl http://localhost:8081/doctors
```

### Create an appointment

```bash
curl -X POST http://localhost:8082/appointments \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Initial cardiac consultation",
    "description": "Patient referred for palpitations and shortness of breath",
    "doctor_id": "doctor-1"
  }'
```

### Get all appointments

```bash
curl http://localhost:8082/appointments
```

### Update appointment status

```bash
curl -X PATCH http://localhost:8082/appointments/appointment-1/status \
  -H "Content-Type: application/json" \
  -d '{
    "status": "in_progress"
  }'
```

## Verification

Validated locally with:

```bash
go test ./...
go run .
```
