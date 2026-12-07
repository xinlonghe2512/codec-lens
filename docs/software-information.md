# Project Software Information

## Purpose

This document serves as a baseline ...

## Software Architecture (Go backend)

```mermaid
flowchart TB
    subgraph Backend["Backend Application — Go"]
        subgraph Infrastructure["Infrastructure Layer"]
            Utilities["Utility Functions<br>(e.g. JSON formatter)"]
            Libraries["External Libraries<br>(e.g. SDK Clients, Managers etc.)"]
            Configs["Configurations<br>(Environment Variables)"]
            Logger["Logger<br>(Tracing)"]
        end

        Server["HTTP<br>Server"]

        subgraph Transport["Transport Layer"]
            Router["Router"]
            Middlewares["Middlewares"]
            Handlers["Handlers<br>(Controllers)"]
        end

        subgraph Application["Application Layer"]
            Services["Services"]
            Jobs["Jobs<br>(Asynchronous)"]
        end

        subgraph Data["Data Layer"]
            Repositories["Repositories"]
            DomainModels["Domain Models"]
        end
    end
    
    Server --> Router
    Router <-.-> Middlewares
    Middlewares --> Libraries

    Router --> Handlers
    Handlers --> Services

    Services <--> Jobs
    Services --> Repositories
    Services --> Libraries
    Repositories --> DomainModels

    Configs -.-> Server
    Configs -.-> Libraries
    Logger -.-> Server
```

### Overall Architecture Explaination

- The whole application can be viewed in four (4) different layers.

### Component Decisions Explaination

- Infrastructure Layer serves as the centralised layer where ALL components within it are initialized and created at server before being being passed (injected) as parameters to rest of the compoents for usage.
