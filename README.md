# E-Commerce & Inventory REST API

A backend REST API service written in Go for managing an online household appliances store, including product catalog, inventory stock tracking, supplier management, customer profiles, and binary product image storage.

## Tech Stack
* **Backend:** Go 1.26, Standard Library (`net/http`, `encoding/json`, `log/slog` / `log`), `google/uuid`
* **Database:** PostgreSQL (`pgx/v5` with `pgxpool`), SQL migrations
* **API & Documentation:** RESTful JSON API, OpenAPI 2.0 / Swagger UI (`swaggo/swag`, `http-swagger`)
* **Build & Testing:** GNU Make, Go `testing`

## Key Engineering Highlights
* **Clean Layered Architecture:** Built a modular 4-layer architecture (`api`, `service`, `repository`, `domain`) using pure Go dependency injection, ensuring strict separation between HTTP transport models (DTOs), domain entities, and database persistence.
* **Comprehensive Domain & Data Integrity:** Implemented full CRUD operations and business validation across 5 core entities (Clients, Products, Suppliers, Addresses, and Images), supporting complex queries such as supplier-to-product filtering and dynamic stock adjustments.
* **Binary Media Storage:** Designed dedicated endpoints (`application/octet-stream`) for uploading, updating, and streaming binary product images directly from PostgreSQL (`BYTEA`), paired with transactional delete/update flows.
* **Interactive Swagger Documentation:** Integrated automated OpenAPI specification generation (`swag init`) served at `/swagger/index.html` and configured a `Makefile` for automated builds and testing.

## Quick Start

### Prerequisites
* Go 1.26+
* PostgreSQL 14+

### Database Setup & Run
```bash
# Create database and apply schema
createdb online_store
psql -d online_store -f migrations/001_init.sql

# Build and start the server (runs on http://localhost:8080)
make run
```
Once running, interactive API documentation is available at `http://localhost:8080/swagger/index.html`.
