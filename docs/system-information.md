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
    subgraph System["System Architecture"]
        Frontend["Svelte Application"]
        Backend["Go Application"]
        Database["SQLite Database"]
    end

    Frontend -->|"HTTP / JSON API"| Backend
    Backend -->|"SQLite Driver"| Database
```
