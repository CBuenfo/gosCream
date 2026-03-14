# Goscream

Full-stack application built with:

-   **Go** (REST API)
-   **Next.js** (Frontend)
-   **PostgreSQL 16**
-   **Docker Compose**
-   **Auth0 Authentication**

The entire system runs with a single Docker command.

------------------------------------------------------------------------

## 🏗 Architecture

Defined in `docker-compose.yml`:

-   **db** → PostgreSQL 16\
-   **backend** → Go API (live reload via `air`)\
-   **frontend** → Next.js (hot reload enabled)

All services communicate over Docker's internal network.

------------------------------------------------------------------------

## 🚀 Quick Start

### 1️⃣ Requirements

You only need:

-   Docker\
-   Docker Compose (included in Docker Desktop)

No local installation of Go, Node, or PostgreSQL is required.

------------------------------------------------------------------------

### 2️⃣ Clone the Repository

``` bash
git clone https://git.alife.land/buenfo/gosCream.git
cd gosCream
```

------------------------------------------------------------------------

### 3️⃣ Start the Application

``` bash
docker compose up --build
```

------------------------------------------------------------------------

### 4️⃣ Access the Application

Frontend:\
http://localhost:3000

Backend API:\
http://localhost:8080

PostgreSQL:\
localhost:5432

Database credentials:

-   User: `postgres`\
-   Password: `password`\
-   Database: `mydb`

------------------------------------------------------------------------

## 🔐 Authentication (Auth0)

Configured inside `docker-compose.yml`:

-   Domain: `dev-f75i2sarizemxl3d.us.auth0.com`
-   Audience: `https://my-go-api`
-   App Base URL: `http://localhost:3000`

### Required Auth0 Settings

Allowed Callback URLs:

    http://localhost:3000/api/auth/callback

Allowed Logout URLs:

    http://localhost:3000

Allowed Web Origins:

    http://localhost:3000

------------------------------------------------------------------------

## 🗄 Database Behavior

-   PostgreSQL runs inside Docker\
-   Data is persisted using Docker volume (`pgdata`)\
-   Tables are auto-created on backend startup\
-   Dummy data is inserted automatically if tables are empty

To completely reset the database:

``` bash
docker compose down -v
docker compose up --build
```

------------------------------------------------------------------------

## 🔁 Development Mode

### Backend

-   Uses `air` for live reload\
-   Source mounted via `./backend:/app`

### Frontend

-   Uses `npm run dev`\
-   Source mounted via `./frontend:/app`\
-   `node_modules` isolated in container\
-   Hot reload enabled

------------------------------------------------------------------------

## 🛠 Useful Commands

Start everything:

``` bash
docker compose up
```

Stop containers:

``` bash
docker compose down
```

Reset database:

``` bash
docker compose down -v
```

View backend logs:

``` bash
docker compose logs backend
```

------------------------------------------------------------------------

## 🌐 Service Communication

Inside Docker:

-   Backend connects to DB using `DB_HOST=db`
-   Frontend calls backend using `http://backend:8080`

From your browser:

Use `http://localhost:3000`

------------------------------------------------------------------------

## ⚠️ Security Notice

The Auth0 client secret is defined inside `docker-compose.yml`.

For production:

-   Move secrets into a `.env` file\
-   Do not commit secrets to version control\
-   Use proper secret management

------------------------------------------------------------------------

## ✅ Summary

Run the entire stack with:

``` bash
docker compose up --build
```

You get:

-   PostgreSQL database\
-   Go backend with live reload\
-   Next.js frontend with hot reload\
-   Auth0 authentication\
-   Persistent database storage\
-   Automatic migrations and seed data

No additional setup required.
