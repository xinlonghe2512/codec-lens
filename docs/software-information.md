# Project Software Information

## Purpose

This document serves as a baseline ...

## Software Architecture (Go backend)

```mermaid
flowchart TB
    subgraph Entry["Entry Points"]
        HTTP["HTTP Server"]
        Worker["Background Worker"]
    end

    subgraph Transport["Transport Layer"]
        Router["Router"]
        Middleware["Middlewares"]
        Handlers["HTTP Handlers"]
    end

    subgraph Application["Application Layer"]
        Auth["AuthService"]
        User["UserService"]
        Email["EmailService"]
        JobHandler["EmailHandler"]
        Ports["Application Interfaces / Ports"]
    end

    subgraph Domain["Domain Layer"]
        Models["Domain Models"]
        Rules["Business Rules"]
    end

    subgraph Infrastructure["Infrastructure / Adapters"]
        DB["Database"]
        Repo["Repository Implementations"]
        Queue["Job Queue"]
        Provider["Email Provider"]
        Token["Token Manager"]
        Password["Password Hasher"]
        Config["Configuration"]
        Logger["Logger"]
    end

    HTTP --> Router
    Router --> Middleware
    Middleware --> Handlers

    Handlers --> Auth
    Handlers --> User

    Auth --> Ports
    User --> Ports
    Email --> Ports

    Auth --> Models
    User --> Models

    Repo -. implements .-> Ports
    Queue -. implements .-> Ports
    Provider -. implements .-> Ports
    Token -. implements .-> Ports
    Password -. implements .-> Ports

    Repo --> DB

    Email --> Queue
    Queue --> Worker
    Worker --> JobHandler
    JobHandler --> Provider

    Models --> Rules

    Config -.-> HTTP
    Config -.-> Infrastructure
    Logger -.-> Application
    Logger -.-> Transport
```

### Overall Architecture Explaination

- The whole application can be viewed in four (4) different layers.

### Component Decisions Explaination

- Infrastructure Layer serves as the centralised layer where ALL components within it are initialized and created at server before being being passed (injected) as parameters to rest of the compoents for usage.

## Architectural Rules Enforcement

| No. | Rule | Explanation |
| :--- | :--- | :--- |
| 1 | HTTP Handlers can ONLY call services | HTTP handlers should not contain business orchestration. |
| 2 | Services depend on interfaces | Application logic should not be coupled to concrete infrastructure. |
| 3 | Repositories implement interfaces | Database implementations should satisfy application-owned contracts. |
| 4 | Workers are independent entry points | Background processing should not be coupled to HTTP handlers. |
| 5 | main.go wires dependencies | Concrete implementations are assembled at the application boundary. |
