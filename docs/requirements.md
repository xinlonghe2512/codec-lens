# Project Requirements

## Purpose

This document serves as a baseline specification for CodecLens, stating what should it perform in both functional and non-functional.

## Functional Requirements

### 1. Performance

| No. | Functional Requirements |
| :--- | :--- |
| FR-1.1 | The system SHALL recursively traverse configured root movie directories and identify candidate video files by configured extensions (e.g., .mkv, .mp4, .avi, .mov, .m4v, .ts, .webm). |
| FR-1.2 | For each discovered file, the system SHALL compare file_path, size_bytes, and mtime_ns against existing SQLite records. |
| FR-1.3 | Unchanged files (size_bytes and mtime_ns unchanged) SHALL be skipped during incremental scans unless a force rescan flag is explicitly requested. |
| FR-1.4 | When a file is modified or newly added, the system SHALL probe and upsert its metadata; when a previously indexed file no longer exists on disk, the system SHALL mark it missing or remove/archive the stale record per configuration. |

### 2. Performance

| No. | Functional Requirements |
| :--- | :--- |
| FR-2.5 | The system SHALL execute ffprobe using a bounded worker pool (e.g., errgroup with configurable worker limit and per-file timeout context) to extract container format, duration, overall bitrate, file size, and stream arrays. |
| FR-1.6 | For video streams, the system SHALL extract codec name, profile, level, width, height, frame rate, pixel format (pix_fmt), color space/primaries/transfer (color_transfer), and bitrate where available. |
| FR-1.7 | For audio streams, the system SHALL extract codec name, profile, channel count/layout, sample rate, language tag, title/disposition tags, and bitrate where available. |
| FR-1.8 | For subtitle streams, the system SHALL extract codec name (distinguishing text vs. image-based formats such as PGS/VobSub), language tag, and forced/default flags. |
| FR-1.9 | Where mediainfo is installed and enabled, the system MAY enrich records with commercial format/profile strings (e.g., Dolby Vision profiles, Atmos/DTS-HD commercial names). |
| FR-1.10 | If ffprobe fails or times out on a corrupt/unreadable file, the system SHALL log the error with file path, record a scan error status for that item, and continue scanning remaining files without aborting the batch. |

| No. | Functional Requirements |
| :--- | :--- |

## Non-Functional Requirements

### 1. Performance

| No. | Non-functional Requirements |
| :--- | :--- |
| NFR-1.1 | (Incremental Scan Speed): Re-scanning an unchanged library where no files modified size_bytes or mtime_ns SHOULD complete in a few seconds (excluding disk stat walk time). |
| NFR-1.2 | (UI Responsiveness): API list/filter queries on a library of up to 10,000 movies SHOULD respond in under 200 ms on typical homelab hardware. |
| NFR-1.3 | (Resource Control): Worker concurrency SHALL be configurable so background scans do not starve foreground HTTP requests or media streaming clients. |

### 2. Reliability and Availability

| No. | Non-functional Requirements |
| :--- | :--- |
| NFR-2.1 | Partial scan failures on individual corrupt files SHALL NOT crash the server or roll back previously committed valid movie records. |
| NFR-2.2 | Graceful shutdown (SIGINT/SIGTERM) SHALL cancel in-flight ffprobe contexts cleanly, close HTTP server connections, and checkpoint/close SQLite cleanly. |

### 3. Security

| No. | Non-functional Requirements |
| :--- | :--- |
| NFR-3.1 | Media directories SHALL operate cleanly when mounted read-only (ro). |
| NFR-3.2 | File paths passed to ffprobe SHALL be passed as discrete exec.CommandContext arguments (never interpolated into a shell string) to prevent command injection. |
| NFR-3.3 | Secrets/tokens (such as Jellyfin API keys) SHALL be supplied via environment variables or configuration files outside version control and never logged in plaintext. |

### 4. Maintainability and Testability

| No. | Non-functional Requirements |
| :--- | :--- |
| NFR-4.1 | Backend logic SHALL be organized into modular Go packages (internal/scanner, internal/store, internal/api, and future internal/jellyfin) with unit tests (*_test.go) and sample ffprobe JSON fixtures (testdata/). |
| NFR-4.2 | Schema changes SHALL be managed via ordered SQL migrations. |
