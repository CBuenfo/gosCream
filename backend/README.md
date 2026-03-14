# Goscream Backend

Go-based REST API for the Goscream project.

This README describes how to run the backend **locally without Docker**.

------------------------------------------------------------------------

## 🏗 Tech Stack

-   Go
-   PostgreSQL
-   Auth0 (JWT validation)

------------------------------------------------------------------------

## 📦 Requirements

You must have installed locally:

-   Go (1.22+ recommended)
-   PostgreSQL (running instance)
-   Git

Verify Go installation:

``` bash
go version
```

------------------------------------------------------------------------

## 🗄 Database Setup

Make sure PostgreSQL is running.

Create the database:

``` sql
CREATE DATABASE mydb;
```

Default expected credentials:

-   User: `postgres`
-   Password: `password`
-   Database: `mydb`
-   Port: `5432`

------------------------------------------------------------------------

## 🔧 Environment Variables

Set the following environment variables before running the backend.

### macOS / Linux

``` bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=password
export DB_NAME=mydb
export DATABASE_URL=postgres://postgres:password@localhost:5432/mydb?sslmode=disable

export AUTH0_DOMAIN=https://dev-f75i2sarizemxl3d.us.auth0.com/
export AUTH0_AUDIENCE=https://my-go-api
```

### Windows (PowerShell)

``` powershell
setx DB_HOST localhost
setx DB_PORT 5432
setx DB_USER postgres
setx DB_PASSWORD password
setx DB_NAME mydb
setx DATABASE_URL postgres://postgres:password@localhost:5432/mydb?sslmode=disable

setx AUTH0_DOMAIN https://dev-f75i2sarizemxl3d.us.auth0.com/
setx AUTH0_AUDIENCE https://my-go-api
```

------------------------------------------------------------------------

## 🚀 Running the Backend

From the backend directory:

``` bash
cd backend
go mod download
go run ./cmd/api
```

The API will start on:

    http://localhost:8080

------------------------------------------------------------------------

## 🧱 Migrations & Seeding

On startup, the backend:

1.  Connects to PostgreSQL
2.  Creates tables if they do not exist
3.  Inserts dummy data if tables are empty

No manual SQL setup is required beyond creating the database.

------------------------------------------------------------------------

## 🔐 Authentication

Protected routes require a valid Auth0 access token.

Include in requests:

    Authorization: Bearer <access_token>

The token must match:

-   AUTH0_DOMAIN
-   AUTH0_AUDIENCE

------------------------------------------------------------------------

## 📂 Project Structure

    backend/
    │
    ├── cmd/api        → Application entry point
    ├── internal/
    │   ├── database   → DB connection & migrations
    │   ├── models     → Data models
    │   ├── service    → Business logic
    │   └── handlers   → HTTP handlers
    ├── go.mod
    └── go.sum

------------------------------------------------------------------------

## 🧪 Troubleshooting

### Cannot connect to database

Ensure:

    DB_HOST=localhost

and PostgreSQL is running.

------------------------------------------------------------------------

### Port already in use

Check if something is running on port 8080:

``` bash
lsof -i :8080
```

Kill the process or change the port in your code.

------------------------------------------------------------------------

## ✅ Summary

To run the backend locally:

``` bash
cd backend
go mod download
go run ./cmd/api
```

Ensure PostgreSQL is running and environment variables are set
correctly.
