# Agritech Backend System

## Business Logic Overview

### 1. Hybrid Logistik (Cowak vs Charter)
- **Cowak (Pooling)**: Shared truck space. Cheaper, scheduled routes.
- **Charter (Sewa Penuh)**: Exclusive truck. Faster, expensive, on-demand.

### 2. "The Brain" Logic
System determines the option based on:
- **Route Availability**: Is there a fixed "Trayek" for this path?
- **Capacity**: Is there space left in the "Cowak" truck?
- **Weight/Volume**: If too big/heavy, force Charter.

### 3. Labeling System
Format: `[DEST]-[SEQ]-[PKG]`
- **DEST**: Destination Code (e.g., PWK, JKT)
- **SEQ**: Drop-off sequence (Sorted by First-In-Last-Out logic for loading)
- **PKG**: Package identifier (A, B, C)

## Tech Stack
- **Language**: Go (Golang)
- **Framework**: Fiber (High Performance)
- **Database**: PostgreSQL
- **Queue**: Asynq (Redis)
- **Container**: Docker

## Getting Started

1. **Start Infrastructure**:
   ```bash
   docker-compose up -d
   ```

2. **Run Backend**:
   ```bash
   go run cmd/api/main.go
   ```
