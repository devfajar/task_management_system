# Task Management System (TMS) API

A robust, production-ready Task Management System REST API backend built in **Go (Golang)** using the **Gin Web Framework**, **PostgreSQL**, **pgx/v5**, and **sqlc**.

The system is designed with **Clean Architecture** principles, providing a flexible Jira/Linear/Trello-style project and task management workflow featuring Kanban boards, dynamic fractional positioning, fine-grained Role-Based Access Control (RBAC), security audit logging, and modern JWT authentication with refresh token rotation and token versioning.

---

## Table of Contents

- [Features](#features)
- [Architecture & Directory Structure](#architecture--directory-structure)
- [Tech Stack](#tech-stack)
- [Prerequisites](#prerequisites)
- [Environment Variables](#environment-variables)
- [Installation & How to Run](#installation--how-to-run)
  - [1. Clone Repository](#1-clone-repository)
  - [2. Setup PostgreSQL Database](#2-setup-postgresql-database)
  - [3. Configure Environment](#3-configure-environment)
  - [4. Run the Application](#4-run-the-application)
    - [Option A: Direct Run (Development)](#option-a-direct-run-development)
    - [Option B: Build and Run Binary (Production)](#option-b-build-and-run-binary-production)
    - [Option C: Run with Docker & Docker Compose](#option-c-run-with-docker--docker-compose)
  - [5. Seed Initial Admin User (RBAC Setup)](#5-seed-initial-admin-user-rbac-setup)
- [Database Migrations](#database-migrations)
- [Database Query Generation (sqlc)](#database-query-generation-sqlc)
- [API Documentation](#api-documentation)
  - [Authentication](#authentication)
  - [Users](#users)
  - [Roles & Permissions (RBAC)](#roles--permissions-rbac)
  - [Projects](#projects)
  - [Boards](#boards)
  - [Columns](#columns)
  - [Tasks](#tasks)
- [Redis Caching & Scalability](#redis-caching--scalability)
- [Quick Start Guide & Example Workflow](#quick-start-guide--example-workflow)
- [License](#license)

---

## Features

- **Authentication & Security**:
  - Secure password hashing using bcrypt.
  - Short-lived HS256 JWT Access Tokens and persistent Refresh Tokens with rotation.
  - Single device logout and global multi-device logout (`/auth/logout_all`) via user `token_version`.
- **Dynamic Role-Based Access Control (RBAC)**:
  - Configurable roles (`admin`, `member`, etc.) and permissions (`projects.create`, `tasks.update`, etc.).
  - Claims embedded directly in the JWT access token and evaluated per-route via middleware.
- **Projects, Boards & Columns**:
  - Multi-project support with project ownership and soft/force deletion.
  - Boards per project (Kanban / Scrum workflow support).
  - Customizable columns per board with WIP (Work-in-Progress) limits and fractional position ordering.
- **Task Management**:
  - Full task lifecycle (`new`, `in_progress`, `done`, `blocked`).
  - Estimates tracking: Story points, original estimate seconds, remaining estimate seconds.
  - Priority levels, assignees, and due dates.
  - **Drag-and-Drop / Fractional Indexing**: Fluid reordering between adjacent cards without massive row re-indexing using midpoint float math (`(left + right) / 2.0`).
- **Performance & Scalability (Redis Caching)**:
  - In-memory caching for frequently accessed read endpoints (`projects`, `boards`, `columns`, `tasks`, `users`, `roles`, `permissions`).
  - Scoped per user (`tms:cache:user:{user_id}:{method}:{uri}`) with a 1-day (24 hours) TTL.
  - Sub-millisecond response times with `X-Cache: HIT` and `X-Cache: MISS` headers.
  - Automatic cache invalidation upon any mutating operations (`POST`, `PUT`, `PATCH`, `DELETE`) to ensure team data consistency.
- **Security & Audit Logs**:
  - Administrative actions (such as force deletes) logged with user ID, target entity, client IP, and User-Agent.
  - Soft-deletes across all primary entities with restore support for users.

---

## Architecture & Directory Structure

The project follows Clean / Layered Architecture:

```text
task_management_system/
├── cmd/
│   └── app/
│       └── main.go                 # Application entry point, dependency injection & routing
├── configs/
│   └── config.go                   # Environment variable loading & configuration parsing
├── database/
│   ├── migrate.go                  # Embedded schema migration runner (golang-migrate)
│   ├── migrations/                 # Sequential SQL migration files (.up.sql / .down.sql)
│   └── queries/                    # SQL query definitions used by sqlc
├── internal/
│   ├── db/                         # Auto-generated type-safe database queries & models (sqlc)
│   ├── delivery/
│   │   └── http/
│   │       ├── handler/            # HTTP Gin request handlers (Auth, User, Task, Board, etc.)
│   │       └── middleware/         # Auth, JWT verification, and RBAC permission checks
│   ├── entities/                   # Domain entities / models
│   ├── repository/                 # Data access layer interfacing with PostgreSQL (pgxpool)
│   └── usecases/                   # Application business logic interfaces & implementations
├── pkg/
│   ├── helper/                     # Helpers (password hashing, PGX conversions, tokens)
│   └── utils/                      # JWT token generation, parsing, and claims validation
├── .env.example                    # Template for environment configuration
├── go.mod                          # Go module dependencies
├── go.sum                          # Go checksums
├── sqlc.yaml                       # sqlc configuration file
└── README.md                       # Project documentation
```

---

## Tech Stack

| Component | Technology / Library |
| :--- | :--- |
| **Language** | [Go (Golang)](https://go.dev/) (1.24+) |
| **HTTP Framework** | [Gin Web Framework](https://github.com/gin-gonic/gin) |
| **Database** | [PostgreSQL](https://www.postgresql.org/) (v14+) |
| **Database Driver & Pool** | [pgx/v5](https://github.com/jackc/pgx/v5) (`pgxpool`) |
| **In-Memory Cache** | [Redis](https://redis.io/) via [go-redis/v9](https://github.com/redis/go-redis) |
| **Query Generator** | [sqlc](https://sqlc.dev/) |
| **Database Migrations** | [golang-migrate/migrate/v4](https://github.com/golang-migrate/migrate) via `embed.FS` |
| **JWT** | [golang-jwt/jwt/v5](https://github.com/golang-jwt/jwt) |
| **Password Hashing** | [golang.org/x/crypto/bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) |
| **Configuration** | [godotenv](https://github.com/joho/godotenv) |

---

## Prerequisites

Ensure you have the following installed on your system:

- **Go**: Version `1.22` or higher (Go `1.24` is recommended).
- **PostgreSQL**: Version `14` or higher running locally or in Docker.
- **Redis**: Version `6` or higher running locally or in Docker.
- **Git**

---

## Environment Variables

The application reads configuration from a `.env` file in the root directory or from system environment variables.

| Variable | Description | Default | Required |
| :--- | :--- | :--- | :--- |
| `HTTP_ADDR` | Host address and port to bind server | `:8080` | No |
| `GIN_MODE` | Gin mode (`debug`, `release`, `test`) | `release` | No |
| `DATABASE_URL` | PostgreSQL connection string | - | **Yes** |
| `MIGRATE_ON_START`| Run database migrations on startup (`true`/`false`) | `true` | No |
| `JWT_SECRET` | Secret key used to sign HMAC-SHA256 JWTs | - | **Yes** |
| `JWT_ISSUER` | JWT Issuer identification claim | `tms` | No |
| `ACCESS_TOKEN_TTL` | Access token lifetime duration | `15m` | No |
| `REFRESH_TOKEN_TTL`| Refresh token lifetime duration | `720h` (30 days) | No |
| `REDIS_ADDR` | Redis server address | `localhost:6379` | No |
| `REDIS_PASSWORD` | Redis password (if authentication enabled) | `""` | No |
| `REDIS_DB` | Redis database index | `0` | No |
| `CACHE_TTL` | Cache duration for read endpoints per user | `24h` (1 day) | No |

---

## Installation & How to Run

### 1. Clone Repository

```bash
git clone https://github.com/devfajar/task-management-system.git
cd task-management-system
```

### 2. Setup PostgreSQL Database

Ensure PostgreSQL is running. Create a database named `task_management_system`:

```bash
# Using psql
psql -U postgres -c "CREATE DATABASE task_management_system;"
```

Or using Docker:

```bash
docker run --name tms-postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=task_management_system -p 5432:5432 -d postgres:16-alpine
```

### 3. Configure Environment

Copy `.env.example` to `.env` and fill in your values:

```bash
cp .env.example .env
```

Edit `.env`:

```ini
# HTTP
HTTP_ADDR=:8080
GIN_MODE=debug

# Database
DATABASE_URL=postgres://postgres:postgres@localhost:5432/task_management_system?sslmode=disable

# Migration
MIGRATE_ON_START=true

# JWT Configuration
JWT_SECRET=supersecretkeyshouldbelongandsecure12345
JWT_ISSUER=tms
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=720h
```

### 4. Run the Application

#### Option A: Direct Run (Development)

```bash
go run cmd/app/main.go
```

When started, the application automatically runs all pending database migrations (`MIGRATE_ON_START=true`) and starts listening on the configured `HTTP_ADDR`.

#### Option B: Build and Run Binary (Production)

```bash
# Build binary
go build -o bin/server cmd/app/main.go

# Run
./bin/server
```

You should see logs indicating:
```text
HTTP listening on :8080 (mode=debug)
```

#### Option C: Run with Docker & Docker Compose

You can run the backend along with isolated PostgreSQL and Redis containers using Docker:

##### 1. Using Docker Compose (Recommended)

From the `task_management_system` directory:

```bash
# Build and start all backend services in detached mode
docker compose up --build -d

# View real-time logs
docker compose logs -f backend

# Stop services
docker compose down
```

This starts:
- **`postgres`** on host port `5433` (internal `5432`) with healthcheck.
- **`redis`** on host port `6380` (internal `6379`) with healthcheck.
- **`backend`** on port `8080`, waiting for Postgres and Redis to be healthy before executing embedded migrations and booting the HTTP server.

##### 2. Standalone Docker Build

```bash
# Build the multi-stage Docker image
docker build -t tms-backend .

# Run container (connecting to host PostgreSQL and Redis)
docker run --name tms-backend-app \
  -p 8080:8080 \
  -e DATABASE_URL="postgres://postgres:postgres@host.docker.internal:5432/task_management_system?sslmode=disable" \
  -e REDIS_ADDR="host.docker.internal:6379" \
  -e JWT_SECRET="supersecretkeyshouldbelongandsecure12345_tms" \
  -e MIGRATE_ON_START="true" \
  tms-backend
```

### 5. Seed Initial Admin User (RBAC Setup)

> [!TIP]
> **Automated Seeding**: When `MIGRATE_ON_START=true`, database migration `000011_seed_initial_admin.up.sql` automatically creates the initial administrator user (`admin@example.com` / `password123`) and binds the `admin` role with all 14 RBAC permissions!

If you need to manually inspect or re-seed the administrator directly in PostgreSQL:

```bash
psql -h localhost -U postgres -d task_management_system << 'EOF'
-- 1. Insert admin user with valid bcrypt cost 12 hash for 'password123'
-- (Note: pgcrypto extension is already activated in migration 000001)
INSERT INTO users (id, username, email, password, is_active, token_version)
VALUES (
  '9014c55b-d478-4967-8206-bf188e5ba37b',
  'admin',
  'admin@example.com',
  crypt('password123', gen_salt('bf', 12)),
  true,
  1
) ON CONFLICT ((LOWER(email))) DO UPDATE 
SET password = EXCLUDED.password;

-- 2. Create 'admin' role if not exists
INSERT INTO roles (id, key, name)
VALUES (
  gen_random_uuid(),
  'admin',
  'Administrator'
) ON CONFLICT (key) DO NOTHING;

-- 3. Grant all 14 permissions to 'admin' role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.key = 'admin'
ON CONFLICT DO NOTHING;

-- 4. Assign 'admin' role to user
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u, roles r
WHERE u.email = 'admin@example.com' AND r.key = 'admin'
ON CONFLICT DO NOTHING;
EOF
```

> [!NOTE]
> In Go, passwords are hashed with bcrypt cost 12 (`helper.Hash` in `pkg/helper/password.go`). The PostgreSQL expression `crypt('password123', gen_salt('bf', 12))` or the pre-generated bcrypt hash `$2b$12$vUsOKRUARVl6lKrnqpkG6eDc.ENBOZ5tVpCKnfJXqPWJCZgNmj2Ei` produces valid bcrypt hashes compatible with Go's `bcrypt.CompareHashAndPassword`.

---

## Database Migrations

Migrations are stored in [`database/migrations/`](database/migrations/) and embedded into the Go binary via `embed.FS`.

When `MIGRATE_ON_START=true`, migrations run automatically when the application boots up.

Migration files include:
1. `000001_users`: Users table and unique email index.
2. `000002_rbac_schema`: Roles, permissions, user_roles, and role_permissions tables.
3. `000003_rbac_seed_permission`: Seeds `users.force_delete`.
4. `000004_auth_refresh_token`: Refresh tokens table and user `token_version`.
5. `000005_security_audit`: Audit logging table.
6. `000006_projects_tasks`: Projects and Tasks tables.
7. `000007_seed_project_task_permissions`: Seeds base project and task permissions.
8. `000008_boards_columns_schema`: Boards, Columns, Story points, Checklists, Labels, and Time tracking.
9. `000009_pos_helper`: Next-position generator SQL helper functions.
10. `000010_board_column_permission`: Seeds board and column permissions.

---

## Database Query Generation (sqlc)

If you modify SQL queries in [`database/queries/`](database/queries/) or database migrations in [`database/migrations/`](database/migrations/), regenerate the Go database models and query functions with `sqlc`:

```bash
# Install sqlc if not installed
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Regenerate Go code in internal/db/
sqlc generate
```

---

## API Documentation

All routes are prefixed with `/api/v1`. Protected routes require the `Authorization` header:
```text
Authorization: Bearer <ACCESS_TOKEN>
```

### Authentication

The system implements a secure dual-token authentication flow with **Refresh Token Rotation** and **Token Versioning** for instant multi-device session revocation.

#### Token Architecture & Security Specifications
- **Access Token**:
  - Format: HMAC-SHA256 (HS256) JWT
  - Expiry: `15m` (configurable via `ACCESS_TOKEN_TTL`)
  - Payload: Contains `uid` (User UUID), `sub`, `roles` (array), `perms` (array), `tokenVersion` (int), `iat`, and `exp`.
  - Transmission: Sent in HTTP header as `Authorization: Bearer <ACCESS_TOKEN>`.
- **Refresh Token**:
  - Format: Cryptographically secure random URL-safe string.
  - Expiry: `720h` / 30 days (configurable via `REFRESH_TOKEN_TTL`).
  - Storage: Stored in the `refresh_tokens` PostgreSQL table with cascade deletion.
  - Rotation: Using a refresh token permanently consumes it; a brand new refresh token and access token pair are returned.
- **Password Hashing**:
  - Algorithm: **bcrypt** with **cost factor 12** (`const cost = 12` in `pkg/helper/password.go`).
  - Compatible with PostgreSQL `pgcrypto` (`crypt('password', gen_salt('bf', 12))`).

---

#### Authentication Endpoints

| Method | Endpoint | Auth Required | Description |
| :--- | :--- | :---: | :--- |
| `POST` | `/api/v1/auth/login` | No | Authenticate user credentials and issue dual tokens |
| `POST` | `/api/v1/auth/refresh` | No | Rotate refresh token and issue a fresh access token |
| `POST` | `/api/v1/auth/logout` | No | Revoke a single refresh token (single device logout) |
| `POST` | `/api/v1/auth/logout-all` | **Yes** (Bearer) | Increment `token_version` to invalidate all active JWTs globally |
| `POST` | `/api/v1/auth/logout_all` | **Yes** (Bearer) | Alias for `/api/v1/auth/logout-all` |

---

#### 1. Login (`POST /api/v1/auth/login`)

Authenticates the user with email and plain-text password.

**Request:**
```http
POST /api/v1/auth/login HTTP/1.1
Content-Type: application/json

{
  "email": "admin@example.com",
  "password": "password123"
}
```

**Success Response (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOiI5MDE0YzU1Yi1kNDc4LTQ5NjctODIwNi1iZjE4OGU1YmEzN2IiLCJyb2xlcyI6WyJhZG1pbiJdLCJwZXJtcyI6WyJib2FyZHMuY3JlYXRlIiwiYm9hcmRzLmRlbGV0ZSIsImJvYXJkcy51cGRhdGUiLCJjb2x1bW5zLmNyZWF0ZSIsImNvbHVtbnMuZGVsZXRlIiwiY29sdW1ucy51cGRhdGUiLCJwcm9qZWN0cy5jcmVhdGUiLCJwcm9qZWN0cy5kZWxldGUiLCJwcm9qZWN0cy51cGRhdGUiLCJ0YXNrcy5hc3NpZ24iLCJ0YXNrcy5jcmVhdGUiLCJ0YXNrcy5kZWxldGUiLCJ0YXNrcy51cGRhdGUiLCJ1c2Vycy5mb3JjZV9kZWxldGUiXSwidG9rZW5WZXJzaW9uIjoxLCJpc3MiOiJ0bXMiLCJzdWIiOiI5MDE0YzU1Yi1kNDc4LTQ5NjctODIwNi1iZjE4OGU1YmEzN2IiLCJleHAiOjE3OTAwMDUxODYsImlhdCI6MTc5MDAwNDI4Nn0.signature",
  "refresh_token": "BYWIC_YRkVaKcWcQo_pFAs7rK1CipBNwSkDRspiFfv0",
  "token_type": "Bearer"
}
```

**Error Response (401 Unauthorized):**
```json
{
  "error": "invalid email or password"
}
```

---

#### 2. Refresh Token Rotation (`POST /api/v1/auth/refresh`)

Exchanges an active refresh token for a new access token and a newly rotated refresh token.

**Request:**
```http
POST /api/v1/auth/refresh HTTP/1.1
Content-Type: application/json

{
  "refresh_token": "BYWIC_YRkVaKcWcQo_pFAs7rK1CipBNwSkDRspiFfv0"
}
```

**Success Response (200 OK):**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "WGNwcUBDszNJK29tE11mn-zBO2vBSoiFwabv1GKsdLE",
  "token_type": "Bearer"
}
```

> [!SECURITY]
> **Replay Attack Prevention**: The previous refresh token (`BYWIC_...`) is deleted from PostgreSQL during rotation. Attempting to submit the old refresh token again immediately returns `401 Unauthorized` (`{"error": "refresh token revoked"}`).

---

#### 3. Single-Device Logout (`POST /api/v1/auth/logout`)

Revokes the specified refresh token, ending the session on that specific device/client without disturbing sessions on other devices.

**Request:**
```http
POST /api/v1/auth/logout HTTP/1.1
Content-Type: application/json

{
  "refresh_token": "WGNwcUBDszNJK29tE11mn-zBO2vBSoiFwabv1GKsdLE"
}
```

**Success Response (204 No Content):**
```http
HTTP/1.1 204 No Content
```

---

#### 4. Global Multi-Device Logout (`POST /api/v1/auth/logout-all`)

Invalidates **all** active user sessions across all browsers and devices immediately.

**Request:**
```http
POST /api/v1/auth/logout-all HTTP/1.1
Authorization: Bearer <ACCESS_TOKEN>
```

**Success Response (204 No Content):**
```http
HTTP/1.1 204 No Content
```

**Mechanism**:
1. Atomically executes `UPDATE users SET token_version = token_version + 1 WHERE id = $1`.
2. Any existing JWT access tokens (even if unexpired) contain the older `tokenVersion`.
3. The JWT middleware validates the claim `tokenVersion == current_db_token_version`.
4. Subsequent requests using the previous JWT are instantly rejected:
```json
HTTP/1.1 401 Unauthorized
{
  "error": "token revoked"
}
```

---

### Users

| Method | Endpoint | Auth Required | Permission | Description |
| :--- | :--- | :---: | :--- | :--- |
| `POST` | `/api/v1/users` | **Yes** | - | Register / Create a new user |
| `GET` | `/api/v1/users` | **Yes** | - | List users (`?limit=20&offset=0`) |
| `GET` | `/api/v1/users/:id` | **Yes** | - | Get user profile by UUID |
| `PUT` | `/api/v1/users/:id` | **Yes** | - | Update user profile (`username`, `email`, `is_active`) |
| `PATCH`| `/api/v1/users/:id/password` | **Yes** | - | Update user password |
| `DELETE`| `/api/v1/users/:id` | **Yes** | - | Soft delete user |
| `DELETE`| `/api/v1/users/:id/force` | **Yes** | `user:force_delete` | Hard delete user with audit log |
| `POST` | `/api/v1/users/:id/restore` | **Yes** | - | Restore soft-deleted user |

---

### Roles & Permissions (RBAC)

| Method | Endpoint | Auth Required | Description |
| :--- | :--- | :---: | :--- |
| `POST` | `/api/v1/roles` | **Yes** | Create role (`{"key": "admin", "name": "Administrator"}`) |
| `GET` | `/api/v1/roles` | **Yes** | List all roles |
| `DELETE` | `/api/v1/roles/:id` | **Yes** | Delete role |
| `POST` | `/api/v1/roles/assign` | **Yes** | Assign role to user (`{"user_id": "...", "role_key": "..."}`) |
| `POST` | `/api/v1/roles/revoke` | **Yes** | Revoke role from user (`{"user_id": "...", "role_key": "..."}`) |
| `POST` | `/api/v1/permissions` | **Yes** | Create permission (`{"key": "...", "description": "..."}`) |
| `GET` | `/api/v1/permissions` | **Yes** | List all permissions |
| `POST` | `/api/v1/permissions/grant` | **Yes** | Grant permission to role (`{"role_key": "...", "perm_key": "..."}`) |
| `POST` | `/api/v1/permissions/revoke`| **Yes** | Revoke permission from role (`{"role_key": "...", "perm_key": "..."}`) |

---

### Projects

| Method | Endpoint | Auth Required | Permission | Description |
| :--- | :--- | :---: | :--- | :--- |
| `POST` | `/api/v1/projects` | **Yes** | `projects.create` | Create a new project |
| `GET` | `/api/v1/projects` | **Yes** | - | List projects (`?limit=20&offset=0`) |
| `GET` | `/api/v1/projects/:id` | **Yes** | - | Get project by ID |
| `PUT` | `/api/v1/projects/:id` | **Yes** | `projects.update` | Update project details |
| `DELETE`| `/api/v1/projects/:id` | **Yes** | `projects.delete` | Soft delete project |
| `DELETE`| `/api/v1/projects/:id/force` | **Yes** | `projects.delete` | Hard delete project with audit log |

#### Create Project Request
```json
{
  "name": "Backend Refactor",
  "description": "Improve API performance and observability",
  "owner_id": "3fa85f64-5717-4562-b3fc-2c963f66afa6" // optional; defaults to authenticated user
}
```

---

### Boards

| Method | Endpoint | Auth Required | Permission | Description |
| :--- | :--- | :---: | :--- | :--- |
| `POST` | `/api/v1/boards` | **Yes** | `boards.create` | Create board in project |
| `GET` | `/api/v1/boards?project_id=:id` | **Yes** | - | List boards for a project |
| `GET` | `/api/v1/boards/:board_id` | **Yes** | - | Get board by ID |
| `DELETE`| `/api/v1/boards/:board_id` | **Yes** | `boards.delete` | Soft delete board |
| `DELETE`| `/api/v1/boards/:board_id/force` | **Yes** | `boards.delete` | Hard delete board |

---

### Columns

| Method | Endpoint | Auth Required | Permission | Description |
| :--- | :--- | :---: | :--- | :--- |
| `POST` | `/api/v1/boards/:board_id/columns` | **Yes** | `projects.update` | Create column for a board |
| `GET` | `/api/v1/boards/:board_id/columns` | **Yes** | - | List columns for a board |
| `PUT` | `/api/v1/columns/:id` | **Yes** | `projects.update` | Update column (`name`, `wip_limit`, `position`) |
| `DELETE`| `/api/v1/columns/:id` | **Yes** | `projects.update` | Soft delete column |

#### Create Column Request
```json
{
  "name": "In Progress",
  "wip_limit": 5,
  "position": 1024.0
}
```

---

### Tasks

| Method | Endpoint | Auth Required | Permission | Description |
| :--- | :--- | :---: | :--- | :--- |
| `POST` | `/api/v1/tasks` | **Yes** | `tasks.create` | Create a task |
| `GET` | `/api/v1/tasks/:id` | **Yes** | - | Get single task details |
| `GET` | `/api/v1/columns/:column_id/tasks` | **Yes** | - | List tasks in a column (`?limit=50&offset=0`) |
| `PUT` | `/api/v1/tasks/:id` | **Yes** | `tasks.update` | Update task fields (title, desc, status, etc.) |
| `PATCH`| `/api/v1/tasks/:id/estimates` | **Yes** | `tasks.update` | Update estimates (original / remaining seconds) |
| `PUT` | `/api/v1/tasks/:id/move` | **Yes** | `tasks.update` | Move task to another column |
| `PUT` | `/api/v1/tasks/:id/reorder` | **Yes** | `tasks.update` | Reorder task between neighbors using fractional indexing |
| `DELETE`| `/api/v1/tasks/:id` | **Yes** | `tasks.delete` | Soft delete a task |

#### Create Task Request
```json
{
  "project_id": "97e6822c-a059-4598-a53b-f6becebf9e47",
  "board_id": "78b40810-7e8e-49b0-94e8-8b209673410c",
  "column_id": "a67119e8-460d-4001-94df-74f4b2382f6e",
  "title": "Design Database Schema",
  "description": "Define tables for users, roles, tasks and columns",
  "status": "in_progress",
  "priority": 1,
  "assignee_id": "18cfbb4a-a924-42f0-94e0-4ef8dc87dfbf",
  "due_date": "2026-10-01T12:00:00Z",
  "story_points": 5.0,
  "original_estimate_seconds": 14400,
  "remaining_estimate_seconds": 7200
}
```

#### Reorder Task Request (Drag and Drop Positioning)
```json
{
  "left_pos": 1024.0,
  "right_pos": 2048.0
}
```

---

## Redis Caching & Scalability

To achieve high throughput, sub-millisecond response latency, and massive horizontal scalability, the system integrates **Redis in-memory caching** for frequently accessed read endpoints (`GET`).

### Key Features & Design

1. **User-Scoped Isolation**:
   - Each cache key is partitioned by the authenticated user's ID:
     ```text
     tms:cache:user:{user_id}:{HTTP_METHOD}:{REQUEST_URI}
     ```
   - Example: `tms:cache:user:9014c55b-d478-4967-8206-bf188e5ba37b:GET:/api/v1/projects`
   - Preserves user isolation and respects RBAC permissions and user-specific view filters.

2. **1-Day Time-To-Live (TTL)**:
   - All read endpoint responses are cached with a **24-hour (1 day)** expiration by default (`CACHE_TTL=24h`).
   - Responses served directly from RAM achieve **< 1ms latency**.

3. **HTTP Cache Status Headers**:
   - `X-Cache: HIT` – The response was served directly from the Redis in-memory cache without querying PostgreSQL.
   - `X-Cache: MISS` – The cache key was missing or expired; the database was queried and the result was stored in Redis for subsequent requests.

4. **Automatic Cache Invalidation on Mutations**:
   - Whenever any user performs a mutating write operation (`POST`, `PUT`, `PATCH`, `DELETE`) on projects, boards, columns, or tasks, the invalidation middleware purges affected cache keys in a background goroutine.
   - Ensures data consistency across team members collaborating on the same Kanban boards and tasks without stale data.

---

## Quick Start Guide & Example Workflow

Here is an end-to-end example using `curl`:

### 1. Login to get JWT Token
Log in using the seeded administrator account (`admin@example.com` / `password123`):

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"password123"}'
```
*Extract the `access_token` from the JSON response:*

```bash
export TOKEN="<YOUR_ACCESS_TOKEN>"
```

### 2. Register Additional Users (Authenticated)
Now that you have an administrative JWT token, you can create other team members:

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"username":"devfajar","email":"dev@example.com","password":"mypassword123"}'
```

### 3. Setup Roles and Permissions (First Time Setup)
Create admin role, grant permissions, and assign to the user:
```bash
# Create role
curl -X POST http://localhost:8080/api/v1/roles \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"key":"admin","name":"Admin"}'

# Grant projects & tasks permissions to role
curl -X POST http://localhost:8080/api/v1/permissions/grant \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"role_key":"admin","perm_key":"projects.create"}'

curl -X POST http://localhost:8080/api/v1/permissions/grant \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"role_key":"admin","perm_key":"tasks.create"}'

# Assign role to user
curl -X POST http://localhost:8080/api/v1/roles/assign \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"<USER_UUID>","role_key":"admin"}'
```
*(After updating roles/permissions, refresh your token or log in again to generate a new JWT with updated permission claims).*

### 4. Create Project
```bash
curl -X POST http://localhost:8080/api/v1/projects \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Sprint 1","description":"Initial product release"}'
```

---

## License

This project is licensed under the [MIT License](LICENSE).
