# Quick Poll

Create shareable polls, vote, and view results with live bar charts.

## Stack

- **Frontend** — React + TypeScript + Vite (in `client/`), hosted on AWS Amplify
- **Backend** — Go net/http (in `server/`), deployed as AWS Lambda via SAM
- **Database** — PostgreSQL on [Neon](https://neon.tech/)

## Prerequisites

- [Go](https://go.dev/) 1.22+
- [Bun](https://bun.sh/)
- [Docker](https://www.docker.com/) (for local PostgreSQL)
- [AWS SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html) (for deployment)

## Local Development

1. **Create a `.env` file** in the project root:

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

   The app starts on `http://localhost:5173`. The Vite dev server proxies `/api` requests to the backend.

## Deploying

### Backend (AWS Lambda + SAM)

1. **Build and deploy:**

   ```
   sam build
   sam deploy --guided
   ```

   SAM will prompt you for a stack name and the `DatabaseURL` parameter (your Neon connection string).

2. After deployment, SAM outputs the **Function URL** — this is your API endpoint.

### Frontend (AWS Amplify)

1. Push the repo to GitHub and connect it to Amplify.

2. Set the build settings in Amplify:
   - **Base directory:** `client`
   - **Build command:** `bun run build`
   - **Output directory:** `dist`

3. Add a rewrite rule in Amplify (Hosting > Rewrites and redirects):

   | Source | Target | Type |
   |--------|--------|------|
   | `/api/<*>` | `<your-function-url>/api/<*>` | 200 (Rewrite) |
   | `/<*>` | `/index.html` | 200 (Rewrite) |

   The first rule proxies API calls to Lambda. The second enables client-side routing.

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/polls` | Create a poll |
| GET | `/api/polls/:slug` | Get a poll |
| POST | `/api/polls/:slug/vote` | Cast a vote |
| GET | `/api/polls/:slug/results` | Get poll results |
