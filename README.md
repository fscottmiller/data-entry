# Data Entry Application

Define data structures with JSON Schema and enter records through generated forms. Data stays in a local SQLite database. The production build bundles the React frontend and Go backend into one executable.

## Features

- Create, edit and delete schemas and records.
- Enter nested objects and arrays inline, with controls for adding, removing and reordering array items.
- Validate record writes against the selected schema. Editing a schema does not migrate or revalidate existing records.
- Look up object references and import or export data through the REST API.

## Quick start

Install Go 1.26.12+ and Node.js 22.12+ on a supported release line.

```sh
(cd frontend && npm ci)
scripts/start-dev.sh
```

Open http://localhost:5173. See the [quick start guide](QUICKSTART.md) for a first schema and object, or the [development guide](docs/DEVELOPMENT.md) for manual startup and checks.

| Script | Purpose |
| --- | --- |
| `scripts/status.sh` | Check the dev servers and database |
| `scripts/stop-dev.sh` | Stop both dev servers |
| `scripts/reset-db.sh` | Reset the database after confirmation and a backup; stop the server first |
| `scripts/build.sh` | Build the production executable |

## Example: Workout tracking

Create a schema named **Workout**:

```json
{
  "type": "object",
  "properties": {
    "name": { "type": "string", "minLength": 1 },
    "date": { "type": "string", "format": "date" },
    "sets": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "exercise": { "type": "string" },
          "reps": { "type": "integer", "minimum": 1 },
          "weight": { "type": "number", "minimum": 0 }
        },
        "required": ["exercise", "reps"]
      }
    }
  },
  "required": ["name", "date"]
}
```

Open **Objects**, choose **+ New Object**, and select **Workout**. Add sets with **+ Add Item** and enter exercise names as text. See [Frontend components](docs/COMPONENTS.md) for the supported schema fields.

## Production build

After installing frontend dependencies, run from the repository root:

```sh
scripts/build.sh
./backend/data-entry-app
```

Open http://localhost:8080. The app listens on loopback only and is intended for local use.

## Database and backups

The database is stored at `~/.data-entry-app/data.db`. Stop the backend before running either command:

```sh
./backend/data-entry-app backup /path/to/backup.db
./backend/data-entry-app restore /path/to/backup.db
```

Backup writes a verified SQLite snapshot, replacing the destination if it exists. Restore replaces the local database only after verification. Restart the backend after the command finishes. The API also supports [JSON import/export and SQLite download](docs/API.md#importexport-endpoints).

## Observability (optional)

New Relic APM instrumentation is strictly opt-in. When `NEW_RELIC_LICENSE_KEY` is unset or empty, the agent does not start and makes no network calls.

| Environment variable | Required | Default | Description |
| --- | --- | --- | --- |
| `NEW_RELIC_LICENSE_KEY` | Yes (to enable) | — | New Relic ingest license key |
| `NEW_RELIC_APP_NAME` | No | `data-entry` | Application name reported to New Relic |

When enabled, free-tier-safe defaults are enforced: log forwarding and Infinite Tracing are disabled, distributed tracing uses conservative event caps (200 transaction events, 200 span events, 100 custom events), raw SQL queries are not captured, and `Authorization`/`Cookie` headers and request bodies are excluded.

## Documentation

- [Architecture](docs/ARCHITECTURE.md)
- [REST API and examples](docs/API.md)
- [SQLite storage and backups](docs/DATABASE.md)
- [Frontend components](docs/COMPONENTS.md)
- [Development and CI checks](docs/DEVELOPMENT.md)
