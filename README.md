# NetSentinel

A lightweight network monitoring dashboard built with Go and Vue 3.

## Quick Start

```bash
docker-compose up -d
```

Access the dashboard at `http://localhost:8080`

## Features

- ICMP Ping and TCP port monitoring
- Real-time latency charts with node filtering
- Auto-refresh every 5 seconds
- Dark mode support
- Manual trigger for immediate checks
- SQLite database with automatic cleanup

## Tech Stack

**Backend:**
- Go 1.24+ with Gin framework
- SQLite with WAL mode
- ICMP via pro-bing library

**Frontend:**
- Vue 3 (Composition API)
- TypeScript (Strict mode)
- Tailwind CSS
- Apache ECharts

**Deployment:**
- Docker Compose
- Nginx reverse proxy

## Architecture

```
nginx:8080 → frontend (Vue SPA)
           → /api/* → backend:8080 (Go)
```

## Development

Backend:
```bash
cd server
go mod download
go run main.go
```

Frontend:
```bash
cd web
npm install
npm run dev
```

## Notes

- Backend requires `NET_RAW` and `NET_ADMIN` capabilities for ICMP
- Stats are retained for 24 hours, older data is auto-cleaned
- API returns last 1 hour of data to prevent frontend lag
