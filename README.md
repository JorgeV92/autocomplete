# autocomplete

A text autocomplete suggestion search inspired by the Google search bar.

The frontend is a small React app and the backend is a Go service that now loads suggestion data from PostgreSQL. On first startup, the backend seeds the database from `backend/data/seed.json` when the `suggestions` table is empty.

### 1. Start PostgreSQL

The quickest way is Docker Compose:

```bash
docker compose up -d postgres
```

This starts PostgreSQL on `localhost:5432` with:

- database: `autocomplete`
- user: `postgres`
- password: `postgres`

### 2. Run the backend

```bash
cd backend
go run ./cmd/server
```

By default, the backend uses:

```bash
DATABASE_URL=postgres://postgres:postgres@localhost:5432/autocomplete?sslmode=disable
SEED_FILE=data/seed.json
PORT=8080
```

The backend runs on `http://localhost:8080`.

### 3. Run the frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend runs on `http://localhost:5173`.

## How the data works

- PostgreSQL is now the source of truth for suggestions.
- On backend startup, the app creates the `suggestions` table if it does not exist.
- If the table is empty, the backend seeds it from `backend/data/seed.json`.
- After that, adding or updating suggestions should be done in PostgreSQL rather than by editing the JSON file.

### Example: add a suggestion with psql

```bash
psql "postgres://postgres:postgres@localhost:5432/autocomplete?sslmode=disable" \
  -c "INSERT INTO suggestions (text, frequency, last_seen) VALUES ('postgres autocomplete', 80, NOW()) ON CONFLICT (text) DO UPDATE SET frequency = EXCLUDED.frequency, last_seen = EXCLUDED.last_seen;"
```

### Example: inspect the stored suggestions

```bash
psql "postgres://postgres:postgres@localhost:5432/autocomplete?sslmode=disable" \
  -c "SELECT text, frequency, last_seen FROM suggestions ORDER BY frequency DESC LIMIT 10;"
```

## Test the app

### Health check the backend

```bash
curl "http://localhost:8080/api/health"
```

### Test autocomplete directly

```bash
curl "http://localhost:8080/api/suggest?q=aut&limit=8"
```

### Test in the browser

- Open `http://localhost:5173`
- Type prefixes like `aut`, `graph`, or `comp`
- Confirm suggestions appear below the search field

## Development checks

### Backend tests

```bash
cd backend
go test ./...
```

### Frontend build

```bash
cd frontend
npm run build
```

## Environment variables

- `DATABASE_URL`: PostgreSQL connection string for the backend
- `SEED_FILE`: JSON file used only for first-time database seeding
- `PORT`: backend HTTP port
- `VITE_API_BASE_URL`: optional frontend override for the backend URL
