# WMS — Warehouse Management System

Monorepo for a Warehouse Management System.

- `wms-backend/` — Go REST API (Gin + GORM + Postgres)
- `wms-frontend/` — Next.js 14 web app (TypeScript + Tailwind + shadcn/ui)
- `docker-compose.yml` — Postgres + Redis + API + Web for local dev

## Quick start

```bash
# 1. Start DB + Redis
docker compose up -d postgres redis

# 2. Run backend
cd wms-backend
cp .env.example .env
make migrate
make seed          # creates admin@wms.local / admin123
make run

# 3. Run frontend (in another terminal)
cd wms-frontend
cp .env.example .env.local
npm install
npm run dev
```

- Backend: http://localhost:8080
- Frontend: http://localhost:3000
- Swagger UI: http://localhost:8080/swagger/index.html (after `make docs`)

## Default credentials

```
admin@wms.local / admin123
```

See `DESIGN.md` for the full system design.
