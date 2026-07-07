# 📚 Bookstore REST API

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](./LICENSE)
[![CI](https://github.com/muhammadibnudmk/bookstore-api/actions/workflows/ci.yml/badge.svg)](https://github.com/muhammadibnudmk/bookstore-api/actions/workflows/ci.yml)

A production-style REST API for bookstore management, featuring JWT authentication,
book CRUD with pagination, and a clean layered architecture. Containerized with
Docker and orchestrated with Docker Compose.

---

## 📖 Description

The **Bookstore REST API** lets you manage a catalog of books and authenticate
users. Clients register and log in to receive a JSON Web Token (JWT), then use
that token to create, update, and delete books. Public endpoints allow listing
and viewing books without authentication.

Built with **Go (Gin)** on the server, **GORM** as the ORM, and **PostgreSQL 16**
as the data store. The whole stack runs with a single `docker-compose up --build`.

---

## ✨ Features

The API exposes **8 endpoints**:

| Method | Endpoint              | Auth | Description                              |
|:------:|-----------------------|:----:|------------------------------------------|
| GET    | `/health`             |  –   | Health check                             |
| POST   | `/api/v1/register`    |  –   | Register a new user                      |
| POST   | `/api/v1/login`       |  –   | Authenticate and receive a JWT           |
| GET    | `/api/v1/books`       |  –   | List books (paginated)                   |
| GET    | `/api/v1/books/:id`   |  –   | Get a single book by ID                  |
| POST   | `/api/v1/books`       | 🔒   | Create a new book                        |
| PUT    | `/api/v1/books/:id`   | 🔒   | Update an existing book                  |
| DELETE | `/api/v1/books/:id`   | 🔒   | Delete a book                            |

- 🔒 Protected routes require an `Authorization: Bearer <token>` header.
- Pagination via `?page=1&limit=10` on `GET /api/v1/books`.
- Passwords are hashed with **bcrypt**; tokens are signed with **HS256**.
- Standardized JSON responses: `{"data": ...}`, `{"error": "..."}`, and
  `{"data": [...], "meta": {"page", "limit", "total"}}` for lists.

---

## 🛠 Tech Stack

- **Go 1.25+** — language and runtime
- **Gin** — HTTP web framework
- **GORM** — ORM
- **PostgreSQL 16** — database
- **golang-jwt/v5** — JWT authentication
- **Docker & Docker Compose** — containerization and orchestration
- **Swagger** — API documentation

---

## ✅ Prerequisites

- **Docker** and **Docker Compose** (recommended path)
- **Go 1.25+** — only if you intend to build or run the app locally without Docker

---

## 🚀 Quick Start

```bash
# 1. Clone the repository
git clone https://github.com/muhammadibnudmk/bookstore-api.git
cd bookstore-api

# 2. Create your environment file and edit secrets (JWT_SECRET!)
cp .env.example .env
$EDITOR .env

# 3. Build and run the whole stack (db + api)
docker-compose up --build
```

Once running, verify the API is healthy:

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

### Example: register, log in, and create a book

```bash
# Register a user
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Ibnu","email":"ibnu@test.com","password":"secret123"}'

# Log in to get a token
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ibnu@test.com","password":"secret123"}' | sed 's/.*"token":"\([^"]*\)".*/\1/')

# Create a book (protected)
curl -X POST http://localhost:8080/api/v1/books \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title":"Laskar Pelangi","author":"Andrea Hirata","isbn":"9789793062792","price":95000}'
```

---

## 📚 API Documentation

All endpoints are documented in the **Swagger UI**:

> **http://localhost:8080/swagger/index.html**

The interactive UI lets you **Authorize** (paste a JWT obtained from `/api/v1/login`)
and "Try it out" on any endpoint — including the protected book CUD routes.

A quick reference of all routes is provided in the [Features](#-features) table above.

### Regenerating Swagger docs

Swagger annotations live above each handler in `handlers/*.go` and the general API
info in `main.go`. After editing annotations, regenerate the committed `docs/` package:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g main.go -o docs
```


---

## 🗂 Project Structure

```
bookstore-api/
├── config/              # Database connection + .env loading (GORM)
├── handlers/            # Gin HTTP handlers (book.go, auth.go)
├── middleware/          # JWT auth middleware
├── models/              # GORM models (Book, User)
├── routes/              # Route registration under /api/v1
├── tests/               # Table-driven tests (in-memory SQLite)
├── docs/                # Generated Swagger specification
├── .github/workflows/   # CI pipeline (build, vet, test)
├── .env.example         # Template environment file
├── Dockerfile           # Multi-stage build (static binary)
├── docker-compose.yml   # db + api services
├── go.mod
└── main.go              # Application entry point
```

### Layered architecture

- **`main.go`** loads `.env`, connects the database, runs migrations, wires routes, and starts the server.
- **`config/`** owns the PostgreSQL connection (with retry logic).
- **`models/`** defines the data model and domain logic (e.g., password hashing).
- **`handlers/`** contains HTTP request handling and validation.
- **`middleware/`** guards protected routes with JWT verification.
- **`routes/`** maps URLs to handlers under `/api/v1`.

---

## 🧪 Testing

Tests use an in-memory **SQLite** database (isolated from PostgreSQL) so they run
fast and require no external services.

```bash
go test ./... -v
```

To run only the book or auth tests:

```bash
go test ./tests/ -v -run TestGetBooks
go test ./tests/ -v -run TestRegister
```

The suite covers pagination, CRUD success/failure paths, JWT registration and
login, and the protected-route middleware (valid / missing / expired tokens).

---

## 📄 License

Distributed under the **MIT License**. See [`LICENSE`](./LICENSE) for details.
