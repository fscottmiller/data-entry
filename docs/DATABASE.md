# Database

The backend creates `~/.data-entry-app/data.db` on startup and opens one SQLite connection with foreign keys enabled and a 5-second busy timeout. Application-defined schemas and records are stored as JSON text rather than as separate SQL tables.

## Tables

| Table | Columns | Constraints |
| --- | --- | --- |
| `schemas` | `id`, `name`, `schema`, `created_at`, `updated_at`, `version` | Primary key on `id`; unique `name` |
| `objects` | `id`, `schema_id`, `data`, `created_at`, `updated_at`, `deleted_at`, `version` | Primary key on `id`; `schema_id` references `schemas.id` with `ON DELETE RESTRICT` |

Objects have indexes on `schema_id`, `created_at` and `deleted_at`. The table definitions are in [`backend/db/database.go`](../backend/db/database.go).

## Validation and deletion

- Schema creation and updates compile the JSON Schema before saving. Record creation and updates validate the data against the current schema. A schema edit increments its version but does not change existing records. Startup creates missing tables and indexes; there is no automatic migration system.
- Ordinary object reads omit records whose `deleted_at` is set. These rows still prevent deleting their schema. An attempted deletion returns HTTP 409 if any object row still uses the schema.
- Object-to-object relationships are not foreign keys. For reference lookup and object deletion, the backend scans other active records for strings matching the target object ID.
- JSON import checks that schemas compile and that each object has an ID, an existing schema ID and valid JSON data. It does not validate each object against its schema.

## Inspecting data

```sh
sqlite3 ~/.data-entry-app/data.db
```

```sql
SELECT name, version FROM schemas ORDER BY name;

SELECT id, data, created_at
FROM objects
WHERE schema_id = 'YOUR_SCHEMA_ID' AND deleted_at IS NULL
ORDER BY created_at DESC;

SELECT id, json_extract(data, '$.name') AS name
FROM objects
WHERE deleted_at IS NULL;
```

## Backups

- For a full backup, stop the backend and copy `data.db`. To restore it, keep the backend stopped while replacing the file, then restart.
- `GET /api/export` returns all schemas and non-deleted objects as JSON. `POST /api/import` accepts an export without replacing existing rows; see the [API guide](API.md#importexport-endpoints) for validation and conflict behavior.
- `GET /api/export/db` downloads the SQLite file. There is no SQLite upload endpoint.
