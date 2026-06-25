# Simple CRUD

Minimal CRUD app using React, Go, and Postgres.

## Structure

- `frontend/`: React app built with Vite
- `backend/`: Go HTTP API with four CRUD operations
- `docker-compose.yml`: Postgres database

## Postgres table

The backend creates this table automatically on startup:

```sql
CREATE TABLE IF NOT EXISTS items (
  value TEXT PRIMARY KEY
);
```

This keeps the database table to a single column. The string value itself is the unique key used for update and delete operations.

## Run Postgres

```bash
docker compose up -d
```

## Run the backend

```bash
cd backend
go mod tidy
go run .
```

The backend listens on `http://localhost:8080`.

If needed, override the default connection string with `DATABASE_URL`.

## Run the frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend runs on `http://localhost:5173` and talks to the backend on port `8080`.

## API

- `GET /api/items`: read all strings
- `POST /api/items`: create a string with `{ "value": "hello" }`
- `PUT /api/items/update`: update a string with `{ "oldValue": "hello", "value": "world" }`
- `DELETE /api/items/delete`: delete a string with `{ "value": "world" }`
