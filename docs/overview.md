# Project Overview

## Purpose

This document serves as a baseline ...

## Problem Statement

Media servers and home labs often store hundreds of video files across mixed containers, codecs, HDR formats, and subtitle types. This makes it difficult to spot incompatible streams, bloated bitrates, or missing audio tracks without inspecting files manually.

## Main Objective

Create a lightweight, self-hosted web dashboard that scans local media libraries, extracts detailed stream-level codec and metadata information, stores results in an embedded database, and visualizes library health through a fast web UI—with a modular backend designed for future Jellyfin API integration.

## Target Audience

1. Homelab Administrator: Admin who configures media paths, triggers scans, audits codecs/containers/subtitles/bitrates, identifies re-encoding or compatibility issues, and manages Jellyfin integration.

2. Read-Only / Dashboard Viewer: End-user who browses movie inventory, filters by codec/resolution/audio/subtitle attributes, and views library summary statistics.

## Technical Scope

1. Concurrent Media Inspection Engine

    - Build a concurrent directory walker and bounded worker pool (errgroup) to inspect video files via ffprobe JSON output without loading full multi-gigabyte media files into memory.

    - Parse video codecs (H.264, HEVC, AV1), HDR metadata (color_transfer, Dolby Vision/HDR10 profiles), audio channels/formats, and subtitle streams.

    - Implement incremental scanning using file size and modification timestamps (mtime) so unchanged files are skipped on re-scans.

2. Embedded Persistence Layer

    - Design a normalized SQLite schema (modernc.org/sqlite or sqlc) to store media files, stream tracks, and scan history.

    - Support fast multi-attribute filtering and aggregate queries (e.g., codec distribution, total storage by resolution, image-based subtitle detection).

3. REST API & Real-Time Scan Progress

    - Expose clean REST endpoints for listing/filtering media items, viewing aggregate library statistics, and triggering background scans.

    - Implement Server-Sent Events (SSE) to stream live scan progress to the browser.

4. Interactive Web Dashboard

    - Build a searchable, filterable media table and summary dashboard highlighting codec breakdowns and potential playback/transcoding bottlenecks.

    - Bundle the frontend into a single deployable artifact (using Go embed.FS and Docker).

5. Jellyfin Integration

    - Connect to a Jellyfin server's REST API to match local file paths with Jellyfin item IDs and enrich the dashboard with watched status, artwork, and client playback compatibility insights.

## Tech Stack

- Frontend: Svelte, TypeScript, Vite, Tailwind CSS

- Backend: Go (net/http, os/exec, golang.org/x/sync/errgroup)

- Database: SQLite (CGO-free modernc.org/sqlite, sqlc)

- Media Tooling: ffprobe (ffmpeg), optional mediainfo

- Deployment: Docker & Docker Compose

## Expected Deliverables

1. Working Go backend with unit/integration tests (*_test.go + testdata/ fixtures)

2. Responsive web dashboard supporting search, multi-column filtering, and live scan progress

3. Single-command Docker setup (Dockerfile + docker-compose.yml) with read-only media volume support

4. Architecture & API documentation (including schema design for Jellyfin sync)

## Prerequiste

- Basic familiarity with TypeScript, Go and SQL.

- Basic understanding of REST APIs, JSON, and modern frontend development.

- Interest in systems programming, media pipelines, or self-hosted infrastructure.

## Design and Implementation Constraints

1. Single-Binary / Low-Overhead Footprint: Prefer static/CGO-free Go SQLite (modernc.org/sqlite) and embedded frontend assets so deployment requires minimal runtime dependencies.

2. Non-Destructive Inspection: CodecLens MUST NOT modify, rename, or delete source movie files during scanning.

3. Bounded Concurrency: Media probing spawns external subprocesses (ffprobe) and MUST cap concurrent workers to prevent CPU/I/O saturation on homelab hardware.

## Assumptions & Dependencies

1. Movie files are organized under a configurable root directory (or set of directories) accessible to the application process.

2. ffprobe outputs valid JSON when invoked with -v quiet -print_format json -show_format -show_streams.

3. A reachable Jellyfin instance and valid API token (X-Emby-Token) are provided if Jellyfin sync is enabled.
