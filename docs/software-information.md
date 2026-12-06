# Project Software Information

## Purpose

This document serves as a baseline ...

## Software Architecture (Go backend)

```mermaid
flowchart TB
    subgraph Backend["Backend Application — Go"]
        Server["HTTP Server"]

        subgraph HTTP["Transport Layer"]
            Router["Router"]
            Middleware["HTTP Middlewares"]
            Handlers["HTTP Handlers"]
        end

        subgraph Core["Application Layer"]
            Auth["JWT Authentication"]
            Validation["Request Validation"]
            Services["Business Logic / Services"]
        end

        subgraph Infrastructure["Infrastructure Layer"]
            Config["Configuration / Environment Variables"]
            Logger["Structured Logger"]
        end

        subgraph Data["Data Layer"]
            Repository["Repositories"]
            Modal["Data Modals"]
        end
    end
    
    Server --> Router
    Router --> Middleware
    Middleware --> Handlers

    Handlers --> Auth
    Handlers --> Validation
    Handlers --> Services


    Services --> Repository
    Repository --> Modal

    Config -.-> Server
    Logger -.-> Server
```
