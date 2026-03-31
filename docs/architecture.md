# Architecture Diagram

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
