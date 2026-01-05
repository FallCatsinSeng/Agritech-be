# Agritech Backend - Quick Start Guide

## Prerequisites
- Go 1.21+
- Docker & Docker Compose
- PostgreSQL 15 (via Docker or local)

## Installation

### 1. Clone & Setup
```bash
cd f:/Agritech
go mod tidy
```

### 2. Environment Variables
Copy `:
```bash
cp .env.example .env
```

Edit `.env` if needed (default values work for Docker setup).

### 3. Start Database
```bash
docker compose up -d
```

Wait for containers to start (~30 seconds).

### 4. Run Application
```bash
go run cmd/api/main.go
```

You should see:
```
✅ Database connected successfully
🔄 Running auto-migration...
✅ Migration completed successfully
🌱 Seeding VehicleTypes...
✅ VehicleTypes seeded successfully
🚀 Server starting on :3000
```

## Testing the API

### Health Check
```bash
curl http://localhost:3000/health
```

Expected:
```json
{
  "status": "healthy",
  "database": "connected"
}
```

### Shipping Estimate
```bash
curl -X POST http://localhost:3000/api/v1/shipping/estimate \
  -H "Content-Type: application/json" \
  -d '{
    "origin_lat": -7.5000,
    "origin_lon": 110.0000,
    "dest_lat": -6.9000,
    "dest_lon": 110.4000,
    "weight": 30,
    "delivery_date": "2025-12-27"
  }'
```

Expected Response:
```json
{
  "success": true,
  "data": {
    "service_type": "SOLO",
    "vehicle_type": "PICKUP",
    "price_solo": 120000,
    "price_pool": 120000,
    "distance_km": 85.3,
    "pool_size": 1,
    "delivery_date": "2025-12-27",
    "pool_cutoff": "2025-12-26 00:00:00",
    "message": "Belum ada pool. Harga dapat turun jika ada peserta lain."
  }
}
```

## Project Structure

```
f:/Agritech/
├── cmd/
│   └── api/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── database.go          # DB connection
│   ├── entity/
│   │   └── models.go            # GORM models
│   ├── handler/
│   │   └── shipping_handler.go # API handlers
│   ├── usecase/
│   │   ├── pool_matcher.go     # Route matching
│   │   ├── pricing_service.go  # Dynamic pricing
│   │   └── pool_manager.go     # Pool lifecycle
│   ├── migration/
│   │   └── migrate.go          # Auto-migration
│   └── seeder/
│       └── vehicle_seeder.go   # Seed data
├── pkg/
│   └── utils/
│       └── geo.go              # Haversine, distance calc
├── docker-compose.yml
├── go.mod
└── .env.example
```

## Troubleshooting

### Docker not starting
```bash
# Check Docker Desktop is running
docker --version

# Pull images manually
docker pull postgres:15-alpine
docker pull redis:7-alpine

# Try again
docker compose up -d
```

### Database connection error
- Make sure PostgreSQL container is running: `docker ps`
- Check logs: `docker logs agritech_db`
- Verify port 5432 is not in use

### Module errors
```bash
go clean -modcache
go mod tidy
```

## Next Steps

See [walkthrough.md](file:///C:/Users/Admin/.gemini/antigravity/brain/e445d186-5c8e-4c2a-9414-aa3b6e6ed194/walkthrough.md) for architecture details and [implementation_plan.md](file:///C:/Users/Admin/.gemini/antigravity/brain/e445d186-5c8e-4c2a-9414-aa3b6e6ed194/implementation_plan.md) for roadmap.
