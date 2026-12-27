# Architecture

Data Entry is a single-user application for defining JSON Schemas and entering records through generated forms.

## Runtime

- **Frontend:** React, TypeScript, React Router and TanStack Query. In development, Vite serves the UI on `http://localhost:5173` and Axios calls the API at `http://localhost:8080/api`.
- **Backend:** A Go/Fiber server listens on `127.0.0.1:8080`. It accepts loopback hosts and requests with no Origin, a matching same-origin Origin, or the Vite development origin. There is no authentication; do not expose the server to a network.
- **Production:** Vite writes to `backend/dist/frontend`, which the Go build embeds. The UI and API then share an origin. Client-side routes fall back to `index.html`; missing assets and API endpoints return 404.

## Data flow

1. The schema editor submits a name and JSON Schema string. The backend compiles it before saving; external `$ref` URLs are disabled.
2. The object editor renders fields from the chosen schema and submits a JSON document with the schema ID. The API validates the document against the current schema before storing it.
3. Schemas and objects are stored as JSON text in SQLite. Editing a schema does not rewrite or revalidate existing objects.
4. An object deletion is a soft delete. The backend checks for matching object ID strings in other active records before deleting. Separately, SQLite prevents deleting a schema while any object row uses it.

## Source layout

| Path | Responsibility |
| --- | --- |
| `backend/main.go` | Database startup, middleware, route registration and embedded frontend |
| `backend/handlers/` | REST handlers and JSON Schema validation |
| `backend/db/` | SQLite initialization, queries and import/export |
| `backend/models/` | API and storage models |
| `frontend/src/components/` | Schema and object screens and generated forms |
| `frontend/src/hooks/` | TanStack Query queries and mutations |
| `frontend/src/services/api.ts` | Axios client and typed API calls |

See the [API](API.md), [database](DATABASE.md) and [development](DEVELOPMENT.md) notes for details.
