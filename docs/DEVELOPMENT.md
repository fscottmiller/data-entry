# Development guide

## Requirements

- Go 1.26.12 or newer.
- Node.js 22.12 or newer on a supported release line (CI uses Node 22).
- Bash and `lsof` for the start/stop/status scripts.

## Local development

Install frontend dependencies from the repository root:

```sh
(cd frontend && npm ci)
```

Run `scripts/start-dev.sh` from the repository root, or use two terminals:

```sh
cd backend
go run .
```

```sh
cd frontend
npm run dev
```

Open http://localhost:5173. The API is at http://localhost:8080/api. Vite reloads frontend changes; restart Go after backend changes.

Use `scripts/status.sh` to check the servers and `scripts/stop-dev.sh` to stop them. SQLite data is stored in `~/.data-entry-app/data.db`. To reset local data, stop the server and run `scripts/reset-db.sh`; it prompts and makes a backup first.

## Checks

Run the frontend checks first so the backend tests can exercise the embedded production files:

```sh
(cd frontend && npm run lint && npx tsc -b && npx vite build)
(cd backend && go vet ./... && go test -race ./...)
```

There is no frontend test script. The Go integration tests use temporary databases.

## Production build

From the repository root, run `scripts/build.sh`. It runs `npm run build` and then compiles the Go binary with the generated assets embedded. Start `backend/data-entry-app` and open http://localhost:8080.

See [Architecture](ARCHITECTURE.md), [API](API.md), [Database](DATABASE.md), and [Frontend components](COMPONENTS.md) for implementation details.
