# Project System Information

## Purpose

This document serves as a baseline ...

## System Operating Environments

1. OS / Runtime: Linux (including Debian/Ubuntu/Alpine containers and homelab hosts), Go 1.27+ runtime for development/builds, and ffprobe available in PATH (plus optional mediainfo).

2. Storage: Read-only access to the movie library directory (/media:ro) and read-write access to a persistent data directory (/data) for the SQLite database file.

3. Browser: Modern desktop/mobile web browsers supporting HTML5, Fetch/EventSource (SSE), and ES modules.

## System Architecture

```mermaid
flowchart TB
    subgraph Client["Presentation Layer"]
        Svelte["Svelte Frontend"]
        Browser["Web Browser"]
        Svelte --> Browser
    end

    subgraph Backend["Backend Application — Go"]
        Server["HTTP Server"]

        subgraph HTTP["HTTP Layer"]
            Router["Chi Router"]
            Middleware["HTTP Middleware"]
            Handlers["HTTP Handlers"]
        end

        subgraph Core["Application Layer"]
            Auth["JWT Authentication"]
            Validation["Request Validation"]
            Services["Business Logic / Services"]
        end

        subgraph Infrastructure["Infrastructure Layer"]
            Repository["Data Access Layer"]
            Config["Configuration"]
            Logger["Structured Logging"]
        end
    end

    subgraph Data["Data Layer"]
        SQLite[("SQLite Database")]
    end

    Browser -->|"HTTP / JSON API"| Server
    Server --> Router
    Router --> Middleware
    Middleware --> Handlers

    Handlers --> Auth
    Handlers --> Validation
    Handlers --> Services

    Services --> Repository
    Repository --> SQLite

    Config -.-> Server
    Logger -.-> Server
```
