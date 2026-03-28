# Staxa Demo: Fiber + PostgreSQL — Contact Manager

A fullstack contact manager application built with **Go Fiber** and **PostgreSQL**, designed as a demo/starter template for the [Staxa PaaS platform](https://staxa.dev).

## Tech Stack

- **Framework**: [Fiber v2](https://gofiber.io/) (Go 1.22)
- **Database**: PostgreSQL 16
- **Template Engine**: Go `html/template` via Fiber's template engine
- **Database Driver**: [pgx v5](https://github.com/jackc/pgx)

## Features

- Full CRUD for contacts (name, email, phone, notes)
- Server-rendered HTML with clean, responsive UI
- JSON API endpoints (`/api/contacts`)
- Health check endpoint (`/healthz`) with DB connectivity verification
- Auto-migration and seed data on first startup
- Multi-stage Docker build for minimal image size

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | — | PostgreSQL connection string |
| `PORT` | No | `3000` | Server port |

## Local Development

```bash
# Ensure PostgreSQL is running and create a database
createdb fiber_postgres

# Set environment and run
export DATABASE_URL="postgresql://postgres:postgres@localhost:5432/fiber_postgres?sslmode=disable"
go mod download
go run .
```

The app will be available at http://localhost:3000.

## Run with Docker

```bash
docker build -t staxa-demo-fiber-postgres .
docker run -e DATABASE_URL="postgresql://postgres:postgres@host.docker.internal:5432/fiber_postgres" -p 3000:3000 staxa-demo-fiber-postgres
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/contacts` | List all contacts |
| `POST` | `/api/contacts` | Create a contact |
| `GET` | `/api/contacts/:id` | Get one contact |
| `PUT` | `/api/contacts/:id` | Update a contact |
| `DELETE` | `/api/contacts/:id` | Delete a contact |
| `GET` | `/healthz` | Health check |

## Deployment on Staxa

This app is designed for deployment on the Staxa platform. Staxa will:
- Build the Docker image using its Buildah pipeline
- Inject `DATABASE_URL` at runtime
- Route traffic to port 3000
- Serve the app on a `*.tenants.staxa.dev` subdomain
