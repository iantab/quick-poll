# Quick Poll

Create shareable polls, vote, and view results with live bar charts.

## Stack

- **Frontend** — React + TypeScript + Vite (in `client/`)
- **Backend** — Go net/http (in `server/`)
- **Database** — PostgreSQL 16
- **Hosting** — AWS Amplify

## Prerequisites

- [Go](https://go.dev/) 1.22+
- [Bun](https://bun.sh/)
- [Docker](https://www.docker.com/) (for PostgreSQL)

## Getting Started

1. **Copy the env file** and fill in your values:

   ```
   cp .env.example .env
   ```

   Required variables:
   ```
   DATABASE_URL=postgres://user:password@localhost:5432/quickpoll?sslmode=disable
   POSTGRES_USER=user
   POSTGRES_PASSWORD=password
   POSTGRES_DB=quickpoll
   ```

2. **Start PostgreSQL:**

   ```
   docker compose up -d
   ```

3. **Run the backend:**

   ```
   cd server
   go run .
   ```

   The API starts on `http://localhost:8080`.

4. **Run the frontend:**

   ```
   cd client
   bun install
   bun run dev
   ```

   The app starts on `http://localhost:5173`.

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/polls` | Create a poll |
| GET | `/api/polls/:slug` | Get a poll |
| POST | `/api/polls/:slug/vote` | Cast a vote |
| GET | `/api/polls/:slug/results` | Get poll results |

## Production Build

```
cd client
bun run build
```

The static output in `client/dist/` can be deployed to any static host. The backend serves the API and the frontend is served separately (e.g. via Amplify).
