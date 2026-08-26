# Warehouse Management System (WMS) — System Design & Architecture

> **Project**: WMS-GO
> **Backend**: Go
> **Frontend**: Next.js (TypeScript)
> **Document Version**: 1.0
> **Date**: 2026-08-26

---

## 1. Executive Summary

The Warehouse Management System (WMS) is a web-based platform that manages end-to-end warehouse operations — receiving, putaway, inventory, picking, packing, shipping, and reporting. The system is built as a two-tier application:

- **Backend** (`wms-backend`): Go REST API following Clean/Hexagonal Architecture.
- **Frontend** (`wms-frontend`): Next.js 14+ App Router with server components and React Query for data fetching.

The system is designed for **single-warehouse, multi-tenant-ready** deployments, with extensibility for multi-warehouse rollouts.

---

## 2. Functional Requirements

### 2.1 Core Modules

| # | Module | Description |
|---|--------|-------------|
| 1 | **Authentication & RBAC** | Login, JWT-based session, roles (Admin, Manager, Supervisor, Operator, Viewer). |
| 2 | **Master Data** | Products (SKU), Categories, UoM, Suppliers, Customers, Warehouses, Locations (bins/zones). |
| 3 | **Inventory Management** | Stock-on-hand, stock by location, lot/batch tracking, serial numbers, expiry dates, stock adjustments. |
| 4 | **Inbound (Receiving)** | Purchase Orders, ASN (Advance Shipping Notice), Goods Receipt, Putaway tasks, Quality Inspection. |
| 5 | **Outbound (Shipping)** | Sales Orders, Wave Planning, Pick Lists, Pack & Ship, Carrier integration hooks. |
| 6 | **Internal Operations** | Stock transfers, cycle counts, physical inventory, kitting, assembly/disassembly. |
| 7 | **Reporting & Analytics** | Stock valuation, movement history, ABC analysis, aging stock, operator productivity, dashboards. |
| 8 | **Audit & Notifications** | Audit log of every stock movement, in-app notifications, optional email alerts. |

### 2.2 Key User Stories (MVP)

- **Receiving clerk** scans inbound PO, records received quantity against expected, creates putaway task.
- **Forklift operator** opens putaway task on tablet, scans destination bin, confirms putaway.
- **Picker** opens assigned pick list, follows optimized path, scans SKU + bin to confirm pick.
- **Manager** views dashboard: inbound today, outbound today, low-stock alerts, productivity KPIs.
- **Admin** creates users, assigns roles, configures warehouse layout, manages master data.

---

## 3. Non-Functional Requirements

| Concern | Target |
|--------|--------|
| API response (p95) | < 200 ms for read endpoints, < 500 ms for writes |
| Throughput | 200 req/s sustained per backend instance |
| Availability | 99.5% uptime target |
| Data integrity | ACID transactions for all stock movements; audit trail immutable |
| Security | OWASP Top-10 mitigation, JWT with short TTL + refresh, RBAC on every endpoint |
| Observability | Structured logs, request tracing, metrics (Prometheus), error tracking (Sentry) |
| Scalability | Stateless API behind a load balancer; horizontal scaling supported |
| Browser support | Last 2 versions of Chrome, Edge, Firefox, Safari |

---

## 4. High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                          Browser / Tablet / Mobile                  │
└─────────────────────────────────────────────────────────────────────┘
                                   │ HTTPS
                                   ▼
┌─────────────────────────────────────────────────────────────────────┐
│              Next.js Frontend (App Router, RSC + CSR)               │
│   • Auth pages   • Dashboards   • Ops UI   • Reports                │
└─────────────────────────────────────────────────────────────────────┘
                                   │ REST + JSON (HTTPS)
                                   ▼
┌─────────────────────────────────────────────────────────────────────┐
│                     Go API Gateway / Load Balancer                 │
│                          (nginx / Caddy / Cloud LB)                 │
└─────────────────────────────────────────────────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────────┐
│                        Go Backend Services                         │
│   ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐       │
│   │  Auth   │ │Inventory│ │ Inbound │ │Outbound │ │Reports  │  ...  │
│   └────┬────┘ └────┬────┘ └────┬────┘ └────┬────┘ └────┬────┘       │
│        │           │           │           │           │            │
│   ┌────┴───────────┴───────────┴───────────┴───────────┴────┐       │
│   │              Domain Layer (Business Rules)              │       │
│   └────┬───────────┬───────────┬───────────┬───────────┬────┘       │
│   ┌────┴────┐ ┌─────┴────┐ ┌───┴────┐ ┌─────┴────┐ ┌────┴────┐      │
│   │Postgres │ │  Redis   │ │Object  │ │ Message  │ │External │      │
│   │ (OLTP)  │ │ (cache/  │ │Storage │ │  Queue   │ │  APIs   │      │
│   │         │ │ session) │ │ (S3/   │ │ (RabbitMQ│ │ (carriers│     │
│   │         │ │          │ │ local) │ │ / NATS)  │ │ / ERP)   │     │
│   └─────────┘ └──────────┘ └────────┘ └──────────┘ └──────────┘     │
└─────────────────────────────────────────────────────────────────────┘
```

### Architecture Style

- **Backend**: Clean Architecture / Hexagonal (ports & adapters) — `handler → service → repository → DB`.
- **Frontend**: Server-side rendering for marketing/auth, client-side for operational UIs; React Query for server state.
- **Communication**: Synchronous REST/JSON; asynchronous via message queue for long-running tasks (reports, integrations).

---

## 5. Tech Stack

### 5.1 Backend (Go 1.22+)

| Layer | Choice | Rationale |
|-------|--------|-----------|
| HTTP framework | **Gin** | Mature, fast, large ecosystem, easy middleware. |
| ORM | **GORM** | Productive, supports raw SQL escape hatch, good migration story. |
| Migrations | **golang-migrate** | Versioned SQL migrations, CLI integration. |
| Validation | **go-playground/validator** | Tag-based, integrates with Gin. |
| Auth | **golang-jwt/jwt v5** | JWT access + refresh tokens. |
| Password hashing | **bcrypt (golang.org/x/crypto)** | Standard, salted. |
| Config | **envconfig + .env** | Simple, 12-factor friendly. |
| Logging | **zerolog** | Structured JSON logging, fast. |
| Tracing | **OpenTelemetry** | Vendor-neutral. |
| Metrics | **Prometheus client_golang** | Industry standard. |
| Cache | **go-redis v9** | Redis client. |
| Queue | **RabbitMQ (amqp091-go)** | Reliable, mature; optional in MVP. |
| Docs | **swaggo/swag** | Auto-generated OpenAPI from comments. |
| Testing | **testify**, **gomock**, **dockertest** | Unit + integration. |
| Linting | **golangci-lint** | Aggregated linters. |
| Live reload (dev) | **air** | Hot reload for `main`. |

### 5.2 Frontend (Next.js 14+, App Router)

| Concern | Choice |
|---------|--------|
| Language | TypeScript (strict mode) |
| Styling | Tailwind CSS |
| UI primitives | shadcn/ui + Radix UI |
| Data fetching | TanStack Query (React Query) v5 |
| Forms | React Hook Form + Zod |
| Tables | TanStack Table v8 |
| Charts | Recharts |
| Auth client | Custom (JWT in httpOnly cookie) |
| State | Zustand for UI state only; server state in React Query |
| Icons | lucide-react |
| Linting/format | ESLint + Prettier |
| Testing | Vitest + Testing Library + Playwright (E2E) |

### 5.3 Infrastructure

| Component | Dev | Prod |
|-----------|-----|------|
| DB | PostgreSQL 16 (Docker) | PostgreSQL 16 managed |
| Cache | Redis 7 (Docker) | Redis 7 managed |
| Object storage | MinIO (Docker) | S3 / compatible |
| Reverse proxy | Caddy | nginx / Cloud LB |
| Container | Docker + docker-compose | Kubernetes / ECS / Fly.io |
| CI/CD | GitHub Actions | Same |

---

## 6. Backend Architecture (Go)

### 6.1 Clean Architecture Layers

```
┌─────────────────────────────────────────┐
│  cmd/                                   │  ← main.go, wiring
├─────────────────────────────────────────┤
│  internal/                              │
│    handler/   ← HTTP layer (Gin)       │
│    middleware/                          │
│    service/   ← business rules          │
│    domain/    ← entities, value objects │
│    repository/ ← DB / cache interfaces  │
│    infra/     ← DB, Redis, JWT, mailer  │
│    config/    ← env loading             │
│    dto/       ← request/response shapes │
│    pkg/       ← shared utilities        │
└─────────────────────────────────────────┘
```

**Dependency rule**: outer layers depend on inner ones; inner layers have no awareness of Gin, GORM, or HTTP.

### 6.2 Project Layout

```
wms-backend/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   ├── domain/
│   │   ├── entity/
│   │   │   ├── user.go
│   │   │   ├── product.go
│   │   │   ├── location.go
│   │   │   ├── inventory.go
│   │   │   ├── purchase_order.go
│   │   │   ├── sales_order.go
│   │   │   ├── movement.go
│   │   │   └── ...
│   │   ├── repository/   (interfaces only)
│   │   └── service/      (interfaces only)
│   ├── service/
│   ├── handler/
│   │   ├── auth_handler.go
│   │   ├── product_handler.go
│   │   ├── inventory_handler.go
│   │   └── ...
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── rbac.go
│   │   ├── logger.go
│   │   ├── recover.go
│   │   └── cors.go
│   ├── repository/
│   │   └── postgres/
│   ├── infra/
│   │   ├── db/
│   │   ├── cache/
│   │   ├── jwt/
│   │   └── logger/
│   └── dto/
├── migrations/                  (golang-migrate)
├── docs/                        (swag-generated)
├── scripts/
│   ├── seed.go
│   └── make-admin.go
├── test/
│   ├── integration/
│   └── e2e/
├── .env.example
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── go.mod
```

### 6.3 Request Lifecycle

```
HTTP Request
  ↓
Middleware (CORS, RequestID, Logger, Recover, Auth, RBAC)
  ↓
Handler (parse → validate DTO → call Service)
  ↓
Service (business rules, transactions)
  ↓
Repository (GORM / Redis)
  ↓
DB / Cache
  ↓
Service (map entity → DTO)
  ↓
Handler (JSON response, status code)
  ↓
Middleware (access log, metrics)
  ↓
HTTP Response
```

### 6.4 Cross-Cutting Concerns

- **Logging**: zerolog with request ID propagated via context.
- **Errors**: typed domain errors (`ErrNotFound`, `ErrConflict`, `ErrForbidden`) mapped to HTTP codes by a central error handler.
- **Validation**: struct tags + custom validators; DTOs are distinct from entities.
- **Transactions**: `service` opens a tx, passes it through `repository.WithTx(ctx)` to repos.
- **Concurrency**: optimistic locking on `inventory` row (`version` column) + `SELECT … FOR UPDATE` for hot paths.
- **Idempotency**: POSTs that change inventory accept an `Idempotency-Key` header.

---

## 7. Frontend Architecture (Next.js)

### 7.1 App Router Structure

```
wms-frontend/
├── app/
│   ├── (auth)/
│   │   ├── login/
│   │   └── layout.tsx
│   ├── (dashboard)/
│   │   ├── layout.tsx           ← sidebar, header, auth gate
│   │   ├── page.tsx             ← dashboard home
│   │   ├── inventory/
│   │   │   ├── page.tsx
│   │   │   ├── [sku]/page.tsx
│   │   │   └── adjustments/
│   │   ├── inbound/
│   │   │   ├── purchase-orders/
│   │   │   ├── receiving/
│   │   │   └── putaway/
│   │   ├── outbound/
│   │   │   ├── sales-orders/
│   │   │   ├── picking/
│   │   │   └── shipping/
│   │   ├── master-data/
│   │   │   ├── products/
│   │   │   ├── locations/
│   │   │   ├── suppliers/
│   │   │   └── customers/
│   │   ├── reports/
│   │   ├── users/
│   │   └── settings/
│   ├── api/                     ← Next.js route handlers (only if proxying)
│   ├── layout.tsx
│   └── globals.css
├── components/
│   ├── ui/                      ← shadcn primitives
│   ├── forms/
│   ├── tables/
│   └── layout/
├── lib/
│   ├── api/                     ← typed fetchers, one per resource
│   ├── auth/
│   ├── query/                   ← React Query client + keys
│   ├── schemas/                 ← Zod schemas (mirror backend DTOs)
│   └── utils/
├── hooks/
├── stores/                      ← Zustand stores
├── public/
├── styles/
├── tailwind.config.ts
├── next.config.mjs
├── Dockerfile
└── package.json
```

### 7.2 Data-Fetching Pattern

- **Server Components**: read-only pre-rendered lists / dashboards (server-side fetch with `cache: 'no-store'`).
- **Client Components**: operational UIs (forms, scanners, live updates) use **React Query** mutations/queries.
- All API calls go through `lib/api/*.ts` which enforce DTO typing and surface typed errors.

### 7.3 Auth Flow (Frontend)

1. User submits credentials → POST `/api/v1/auth/login` → server returns access + refresh token.
2. Access token stored in memory (Zustand) and as `httpOnly` cookie for SSR.
3. Refresh token stored in `httpOnly`, `Secure`, `SameSite=Strict` cookie; rotated on use.
4. Axios/fetch interceptor refreshes on 401.
5. `<AuthGuard>` in `(dashboard)/layout.tsx` redirects unauthenticated users.

### 7.4 Forms & Validation

- Zod schemas shared between form validation and API client type generation.
- React Hook Form for ergonomics, dirty/touched tracking, and async validators (SKU uniqueness).

### 7.5 State Boundaries

| State kind | Where it lives |
|------------|---------------|
| Server data (products, stock, orders) | React Query cache |
| Auth state (current user, token) | Zustand (memory) + cookies |
| UI state (modals, filters, theme) | Zustand or component state |
| URL state (filters, pagination) | `searchParams` via Next.js navigation |

---

## 8. Database Design (PostgreSQL)

### 8.1 Conventions

- Tables named `snake_case`, plural (`purchase_orders`).
- Primary keys: `BIGSERIAL` or `UUID` (UUID for distributed-friendly entities).
- Timestamps: `created_at`, `updated_at`, `deleted_at` (soft-delete where useful).
- Money: `NUMERIC(15,4)` (never `FLOAT`).
- Quantities: `NUMERIC(15,4)` with explicit `uom`.
- All tables have `tenant_id` column for future multi-tenancy.

### 8.2 Core Tables (initial schema)

```
users
  id, tenant_id, email, password_hash, full_name, role,
  is_active, last_login_at, created_at, updated_at

roles                (id, code, name)              -- ADMIN, MANAGER, ...
user_roles           (user_id, role_id)

products
  id, tenant_id, sku, name, description, category_id, uom,
  weight, dimensions, barcode, is_lot_tracked, is_serial_tracked,
  min_stock, max_stock, is_active, created_at, updated_at

categories
  id, tenant_id, code, name, parent_id

suppliers  (id, tenant_id, code, name, contact, ...)
customers  (id, tenant_id, code, name, contact, ...)

warehouses
  id, tenant_id, code, name, address, is_active

locations
  id, tenant_id, warehouse_id, code, zone, aisle, rack, shelf, bin,
  capacity_volume, capacity_weight, location_type (RECEIVING|STORAGE|PICKING|SHIPPING),
  is_active

inventory
  id, tenant_id, product_id, location_id, lot_number, serial_number,
  quantity_on_hand, quantity_allocated, quantity_available (computed),
  uom, expiry_date, version, updated_at
  UNIQUE (product_id, location_id, lot_number, serial_number)

stock_movements                       -- immutable audit log
  id, tenant_id, product_id, location_id, movement_type (RECEIPT|PUTAWAY|PICK|TRANSFER|ADJUSTMENT|...),
  quantity, uom, reference_type, reference_id, lot_number, serial_number,
  reason, performed_by, performed_at

purchase_orders
  id, tenant_id, po_number, supplier_id, status (DRAFT|OPEN|RECEIVED|CLOSED|CANCELLED),
  expected_date, created_by, created_at, updated_at

purchase_order_lines
  id, purchase_order_id, product_id, expected_qty, received_qty, uom

goods_receipts
  id, tenant_id, purchase_order_id, receipt_number, status, received_by, received_at

goods_receipt_lines
  id, goods_receipt_id, purchase_order_line_id, product_id, received_qty, lot_number, expiry_date

putaway_tasks
  id, goods_receipt_line_id, product_id, quantity, suggested_location_id,
  actual_location_id, status (PENDING|IN_PROGRESS|COMPLETED), assigned_to, completed_at

sales_orders
  id, tenant_id, so_number, customer_id, status, order_date, requested_ship_date,
  ship_to_address, created_by

sales_order_lines
  id, sales_order_id, product_id, ordered_qty, allocated_qty, picked_qty, shipped_qty, uom

pick_lists
  id, sales_order_id, status, assigned_to, started_at, completed_at

pick_list_lines
  id, pick_list_id, product_id, location_id, quantity, picked_qty, lot_number, serial_number

shipments
  id, sales_order_id, tracking_number, carrier, shipped_at, status

transfers                       -- inter-location moves
  id, product_id, from_location_id, to_location_id, quantity, status, ...

cycle_counts
  id, warehouse_id, location_id (NULL = full warehouse), status, started_at, completed_at

cycle_count_lines
  id, cycle_count_id, product_id, lot_number, system_qty, counted_qty, variance

audit_log
  id, actor_id, action, entity_type, entity_id, before, after, ip, user_agent, created_at
```

### 8.3 Key Indexes

- `products (tenant_id, sku)` UNIQUE
- `locations (tenant_id, warehouse_id, code)` UNIQUE
- `inventory (product_id, location_id, lot_number, serial_number)` UNIQUE
- `stock_movements (tenant_id, product_id, performed_at DESC)`
- `purchase_orders (tenant_id, status)`
- `sales_orders (tenant_id, status)`

### 8.4 Stock Movement Rules

- Every quantity change writes **two** `stock_movements` rows (in + out) plus updates `inventory` in a single tx.
- Available stock = `on_hand - allocated`. Allocation happens when a pick list is created.

---

## 9. API Design

### 9.1 Conventions

- Base path: `/api/v1`
- Versioned URI; JSON only; UTF-8.
- Pagination: `?page=1&page_size=50` with `Link` headers (or cursor via `?cursor=...`).
- Filtering: `?status=OPEN&warehouse_id=...`
- Sorting: `?sort=created_at:desc`
- Errors: RFC 7807 (`application/problem+json`):

```json
{
  "type": "https://wms.example.com/errors/not-found",
  "title": "Resource not found",
  "status": 404,
  "code": "PRODUCT_NOT_FOUND",
  "detail": "Product with sku ABC-123 does not exist",
  "trace_id": "abc123..."
}
```

### 9.2 Endpoint Sketch (MVP)

```
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
POST   /api/v1/auth/logout
GET    /api/v1/me

# Master data
GET    /api/v1/products
POST   /api/v1/products
GET    /api/v1/products/{id}
PUT    /api/v1/products/{id}
DELETE /api/v1/products/{id}

GET    /api/v1/locations
POST   /api/v1/locations
...

# Inventory
GET    /api/v1/inventory?product_id=&location_id=
POST   /api/v1/inventory/adjustments
GET    /api/v1/inventory/movements?product_id=&from=&to=

# Inbound
GET    /api/v1/purchase-orders
POST   /api/v1/purchase-orders
POST   /api/v1/purchase-orders/{id}/receive
POST   /api/v1/purchase-orders/{id}/putaway-tasks
POST   /api/v1/putaway-tasks/{id}/complete

# Outbound
GET    /api/v1/sales-orders
POST   /api/v1/sales-orders
POST   /api/v1/sales-orders/{id}/allocate
POST   /api/v1/sales-orders/{id}/pick
POST   /api/v1/pick-lists/{id}/complete
POST   /api/v1/shipments

# Reports
GET    /api/v1/reports/stock-valuation
GET    /api/v1/reports/movements
GET    /api/v1/reports/aging
GET    /api/v1/reports/productivity

# Users
GET    /api/v1/users
POST   /api/v1/users
PUT    /api/v1/users/{id}/roles
```

### 9.3 Authentication

- `Authorization: Bearer <access_token>` on every protected endpoint.
- Access token TTL: 15 min. Refresh token TTL: 7 days, rotated on each refresh.
- RBAC middleware checks `user.role` ∈ required roles (decorator pattern on routes).

---

## 10. Security

| Concern | Control |
|---------|---------|
| Auth | JWT (RS256 in prod), bcrypt cost 12, rate-limited `/login` (5/min/IP) |
| Sessions | Refresh tokens stored hashed in DB; rotated; revocable |
| Transport | TLS 1.2+; HSTS in prod |
| Headers | `X-Content-Type-Options`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`, `Content-Security-Policy` |
| Input | Strict DTO validation (Zod/validator tags), parameter binding, no raw SQL interpolation |
| CSRF | Double-submit cookie on state-changing browser routes; tokens are not auto-attached to cross-origin requests |
| Audit | `audit_log` for all mutations to sensitive entities |
| Secrets | Env vars; never in repo; `.env.example` only |

---

## 11. Deployment Architecture

### 11.1 Local Dev (Docker Compose)

```yaml
services:
  postgres:   # 16
  redis:      # 7
  minio:      # S3-compatible
  api:        # Go backend, hot-reload via air
  web:        # Next.js dev server
  mailhog:    # email testing (optional)
```

### 11.2 Production

- `api` and `web` deployed as containers behind a load balancer / reverse proxy.
- DB: managed PostgreSQL with daily snapshots + PITR.
- Redis: managed, used for session/JWT-blocklist and query caching.
- Static frontend assets served via CDN; origin only for dynamic RSC.
- TLS terminated at the LB.
- Backups: DB automated; object storage versioned.

### 11.3 CI/CD

- PR pipeline: lint → unit tests → integration tests → build images → push to registry.
- Main pipeline: same, then deploy to staging → manual approval → deploy to prod.
- Migrations run as a separate one-shot job before deploying new `api` version.

---

## 12. Observability

- **Logs**: JSON to stdout, shipped to Loki/ELK; correlation ID per request.
- **Metrics**: `/metrics` Prometheus endpoint — request rate, error rate, latency, DB pool stats, cache hit rate.
- **Tracing**: OpenTelemetry over OTLP; sampled 10% baseline, 100% for errors.
- **Errors**: Sentry (backend + frontend).
- **Health**: `/healthz` (liveness), `/readyz` (DB + Redis ping).

---

## 13. Testing Strategy

| Layer | Tooling | Coverage target |
|-------|---------|----------------|
| Backend unit | testify | 70%+ on `service/` and `domain/` |
| Backend integration | dockertest + real Postgres/Redis | All endpoints happy path + main errors |
| Backend e2e | Go test + HTTP client | Critical flows (login, receive, pick) |
| Frontend unit | Vitest + Testing Library | Components and hooks |
| Frontend e2e | Playwright | Login, dashboard, key ops |
| Contract | Pact or hand-rolled schema check | API ↔ Zod schemas |

---

## 14. Configuration & Secrets

```
# .env.example
APP_ENV=development
APP_PORT=8080
APP_BASE_URL=http://localhost:8080
DATABASE_URL=postgres://wms:wms@localhost:5432/wms?sslmode=disable
REDIS_URL=redis://localhost:6379/0
JWT_ACCESS_SECRET=...
JWT_REFRESH_SECRET=...
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=168h
CORS_ALLOWED_ORIGINS=http://localhost:3000
LOG_LEVEL=debug
```

- Secrets injected at runtime (env, k8s secret, vault).
- `.env` is `.gitignore`d; only `.env.example` is committed.

---

## 15. Implementation Roadmap

### Phase 0 — Foundation (Week 1)
- [ ] Repo scaffold: backend + frontend with chosen tooling
- [ ] Docker Compose for Postgres + Redis
- [ ] CI pipeline skeleton
- [ ] Auth flow (login, refresh, me)

### Phase 1 — Master Data (Week 2)
- [ ] Products, Categories, Locations CRUD
- [ ] Suppliers & Customers CRUD
- [ ] Users & RBAC

### Phase 2 — Inventory Core (Week 3)
- [ ] Inventory model + movements ledger
- [ ] Adjustments (increase/decrease with reason)
- [ ] Transfers between locations
- [ ] Stock-by-location and stock-by-product queries

### Phase 3 — Inbound (Week 4)
- [ ] Purchase Orders
- [ ] Goods Receipts
- [ ] Putaway tasks (suggested location algorithm)
- [ ] Receiving UI on the frontend

### Phase 4 — Outbound (Week 5)
- [ ] Sales Orders
- [ ] Allocation engine
- [ ] Pick lists + scanner-friendly UI
- [ ] Pack & Ship

### Phase 5 — Operations & Reporting (Week 6)
- [ ] Cycle counts
- [ ] Dashboards (inbound/outbound today, low stock, KPIs)
- [ ] Reports: stock valuation, aging, movements, productivity

### Phase 6 — Hardening (Week 7)
- [ ] Performance pass, query optimization, indexing review
- [ ] Security review (OWASP)
- [ ] Observability (metrics, traces, alerts)
- [ ] Load test

---

## 16. Open Questions (need your input)

1. **Multi-tenant from day one** or single-tenant now, multi-tenant later? (affects schema — `tenant_id` on every row)
2. **Single warehouse** or **multi-warehouse** in MVP?
3. **Lot / serial / expiry** tracking — required in MVP or later?
4. **Barcode scanning** in the UI — webcam (html5-qrcode) or hardware scanner (keyboard wedge)? Both?
5. **Mobile-first** for operational UIs (putaway, picking), or desktop only for MVP?
6. **Auth model** — internal users only, or do customers/suppliers log in too?
7. **Internationalization** — English only, or multi-language from the start?
8. **Currency / multi-currency**?
9. **Hosting target** — self-hosted on a single VM, Docker Swarm, Kubernetes, or a managed platform (Fly.io, Render, AWS)?
10. **External integrations** in MVP — any ERP, accounting, or carrier integrations required on day one?

---

## 17. Glossary

- **SKU**: Stock Keeping Unit — a unique product identifier.
- **UoM**: Unit of Measure (each, kg, box, pallet).
- **Putaway**: Moving received goods from receiving area to storage location.
- **Pick list**: A document/UI guiding a picker through locations to collect items for an order.
- **Cycle count**: Periodic counting of a subset of inventory to verify accuracy.
- **Lot / Batch**: A group of units produced/received together; tracked together.
- **ASN**: Advance Shipping Notice — notification of upcoming delivery.
