# Post Article Backend API

RESTful API service for managing articles with MySQL persistence, input validation, status filtering, and pagination.

## Tech Stack

- **Language**: Go 1.26
- **Web Framework**: Gin (`github.com/gin-gonic/gin`)
- **ORM & Driver**: GORM (`gorm.io/gorm`) with MySQL driver (`gorm.io/driver/mysql`)
- **Database**: MySQL 8.4
- **Migrations**: `golang-migrate/migrate/v4`
- **Containerization**: Docker multi-stage build (`golang:1.26-alpine` -> `alpine:3.21`)

## Project Structure

```text
.
├── cmd/api/main.go
├── internal/
│   ├── config/
│   ├── database/
│   ├── handler/
│   ├── middleware/
│   ├── models/
│   ├── repository/
│   ├── router/
│   └── service/
├── migrations/
│   ├── 000001_create_posts_table.up.sql
│   ├── 000001_create_posts_table.down.sql
│   ├── 000002_seed_posts.up.sql
│   └── 000002_seed_posts.down.sql
├── postman/
│   └── Post_Article_API.postman_collection.json
├── .env.example
├── .env.prod.example
├── docker-compose.yml
├── docker-compose.prod.yml
└── Dockerfile
```

## Prerequisites

- Go `1.26+`
- Docker and Docker Compose (for local MySQL 8.4 or container builds)

## Local Development

1. Copy the example environment file:

```bash
cp .env.example .env
```

2. Start the local MySQL 8.4 container:

```bash
docker compose up -d
```

3. Run the API server:

```bash
go run ./cmd/api
```

On startup, the service automatically ensures the `article` database exists and applies SQL migrations from `migrations/`. The API listens on `http://localhost:8080` by default.

## Database Schema & Migration

Migrations live in `migrations/`, creating the `posts` table and seeding sample articles when the table is empty:

| Column | Type | Constraints |
| :--- | :--- | :--- |
| `Id` | `INT` | `AUTO_INCREMENT PRIMARY KEY` |
| `Title` | `VARCHAR(200)` | `NOT NULL` |
| `Content` | `TEXT` | `NOT NULL` |
| `Category` | `VARCHAR(100)` | `NOT NULL` |
| `Created_date` | `TIMESTAMP` | `NOT NULL DEFAULT CURRENT_TIMESTAMP` |
| `Updated_date` | `TIMESTAMP` | `NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP` |
| `Status` | `VARCHAR(100)` | `NOT NULL` (`publish`, `draft`, `thrash`) |

## API Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Service and database health check |
| `POST` | `/article/` | Create a new article |
| `GET` | `/article/:limit/:offset` | List articles with pagination (`?status=publish\|draft\|thrash` optional) and `X-Total-Count` header |
| `GET` | `/article/:id` | Get a single article by ID |
| `PUT` / `PATCH` / `POST` | `/article/:id` | Update an existing article by ID |
| `DELETE` | `/article/:id` | Permanently delete an article by ID |

### Validation Rules

- `title`: required, 20 to 200 characters
- `content`: required, minimum 200 characters
- `category`: required, 3 to 100 characters
- `status`: required, must be one of `publish`, `draft`, or `thrash`

## Running Tests

```bash
go vet ./...
go test -count=1 ./...
```

## Postman Collection

Import `postman/Post_Article_API.postman_collection.json` into Postman. It uses a `{{baseUrl}}` collection variable defaulting to `http://localhost:8080` and includes requests for creating, listing, filtering, updating, and deleting articles.

## Production Deployment

1. Prepare `.env.prod` on the target host based on `.env.prod.example`:

```bash
cp .env.prod.example .env.prod
```

2. Update `DB_PASSWORD` and `CORS_ALLOWED_ORIGINS` (for example `https://article.edawg.my.id`).

3. Start the production stack:

```bash
docker compose -f docker-compose.prod.yml up -d
```

The production compose binds the API container to `100.68.87.58:8091:8080` behind `https://api-article.edawg.my.id`.

### CI/CD Workflows

- `.github/workflows/ci.yml`: Runs `go vet`, `go test`, and `go build` on pushes and pull requests to `main`.
- `.github/workflows/cd.yml`: Builds and pushes the Docker image to `ghcr.io/edo6661/backend-sharing-vision` on pushes to `main`, connects via Tailscale, and deploys over SSH using `docker compose -f docker-compose.prod.yml up -d --force-recreate` with `docker inspect` verification.
