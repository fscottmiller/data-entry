# Database Schema Documentation

## Overview

The application uses SQLite as its database engine with a **generic storage model**. Instead of creating tables for each user-defined schema, we use two generic tables that store schemas and data as JSON documents.

## Database Location

- **Development**: `~/.data-entry-app/data.db`
- **Configurable**: Via environment variable (future enhancement)

## Schema Design Philosophy

### Why Generic Storage?

1. **Flexibility**: Users can define arbitrary schemas without database migrations
2. **Simplicity**: No dynamic SQL generation or table creation
3. **Schema Evolution**: Changing schemas doesn't require ALTER TABLE operations
4. **Security**: No risk of SQL injection from user-defined table/column names
5. **Import/Export**: Straightforward JSON-based backup and restore

### Trade-offs

**Advantages:**
- ✅ Schema changes are simple JSON updates
- ✅ No complex migration logic for table structure
- ✅ All data easily serializable
- ✅ Perfect for hierarchical/nested data

**Disadvantages:**
- ❌ Slightly slower queries (JSON parsing overhead)
- ❌ No native foreign key constraints (enforced in application layer)
- ❌ Requires JSON functions for complex queries

## Tables

### schemas

Stores JSON Schema definitions that describe data structures.

```sql
CREATE TABLE schemas (
  id TEXT PRIMARY KEY,              -- UUID (e.g., "550e8400-e29b-41d4-a716-446655440000")
  name TEXT NOT NULL UNIQUE,        -- User-friendly name (e.g., "Workout")
  schema TEXT NOT NULL,             -- JSON Schema definition as JSON string
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  version INTEGER DEFAULT 1         -- Incremented on each update
);
```

**Columns:**

| Column | Type | Nullable | Description |
|--------|------|----------|-------------|
| `id` | TEXT | No | UUID v4 identifier |
| `name` | TEXT | No | Unique schema name, user-defined |
| `schema` | TEXT | No | JSON Schema definition (JSON string) |
| `created_at` | DATETIME | No | Timestamp when created (UTC) |
| `updated_at` | DATETIME | No | Timestamp when last updated (UTC) |
| `version` | INTEGER | No | Version number for tracking changes |

**Constraints:**
- Primary Key: `id`
- Unique: `name`

**Example Row:**

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "Workout",
  "schema": "{\"type\":\"object\",\"properties\":{\"name\":{\"type\":\"string\"},\"date\":{\"type\":\"string\",\"format\":\"date\"},\"sets\":{\"type\":\"array\",\"items\":{\"type\":\"object\",\"properties\":{\"reps\":{\"type\":\"integer\"},\"weight\":{\"type\":\"number\"}}}}}}",
  "created_at": "2025-11-25 10:00:00",
  "updated_at": "2025-11-25 10:00:00",
  "version": 1
}
```

**Parsed Schema Example:**

```json
{
  "type": "object",
  "properties": {
    "name": { "type": "string" },
    "date": { "type": "string", "format": "date" },
    "sets": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "reps": { "type": "integer" },
          "weight": { "type": "number" }
        }
      }
    }
  }
}
```

### objects

Stores all user data as JSON documents.

```sql
CREATE TABLE objects (
  id TEXT PRIMARY KEY,              -- UUID
  schema_id TEXT NOT NULL,          -- References schemas(id)
  data TEXT NOT NULL,               -- JSON data as string
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  deleted_at DATETIME,              -- NULL if not deleted (soft delete)
  version INTEGER DEFAULT 1,        -- Incremented on each update
  FOREIGN KEY (schema_id) REFERENCES schemas(id) ON DELETE RESTRICT
);
```

**Columns:**

| Column | Type | Nullable | Description |
|--------|------|----------|-------------|
| `id` | TEXT | No | UUID v4 identifier |
| `schema_id` | TEXT | No | References schemas.id |
| `data` | TEXT | No | JSON data matching the schema (JSON string) |
| `created_at` | DATETIME | No | Timestamp when created (UTC) |
| `updated_at` | DATETIME | No | Timestamp when last updated (UTC) |
| `deleted_at` | DATETIME | Yes | Timestamp when soft-deleted (NULL if active) |
| `version` | INTEGER | No | Version number for conflict resolution |

**Constraints:**
- Primary Key: `id`
- Foreign Key: `schema_id` → `schemas(id)` ON DELETE RESTRICT
  - Cannot delete a schema if objects reference it

**Example Row:**

```json
{
  "id": "660e8400-e29b-41d4-a716-446655440000",
  "schema_id": "550e8400-e29b-41d4-a716-446655440000",
  "data": "{\"name\":\"Monday Workout\",\"date\":\"2025-11-25\",\"sets\":[{\"reps\":10,\"weight\":135},{\"reps\":8,\"weight\":155}]}",
  "created_at": "2025-11-25 10:00:00",
  "updated_at": "2025-11-25 10:00:00",
  "deleted_at": null,
  "version": 1
}
```

**Parsed Data Example:**

```json
{
  "name": "Monday Workout",
  "date": "2025-11-25",
  "sets": [
    { "reps": 10, "weight": 135 },
    { "reps": 8, "weight": 155 }
  ]
}
```

## Indexes

### idx_objects_schema_id

```sql
CREATE INDEX idx_objects_schema_id ON objects(schema_id);
```

**Purpose**: Speed up queries filtering by schema (e.g., "get all workouts").

**Used by**:
- `GET /api/schemas/:id/objects`
- `GET /api/objects?schema_id=...`

### idx_objects_created_at

```sql
CREATE INDEX idx_objects_created_at ON objects(created_at);
```

**Purpose**: Speed up queries sorting by creation time.

**Used by**:
- Listing objects in chronological order
- Date-range queries (future)

### idx_objects_deleted_at

```sql
CREATE INDEX idx_objects_deleted_at ON objects(deleted_at);
```

**Purpose**: Speed up queries filtering out deleted objects.

**Used by**:
- All object list queries (WHERE deleted_at IS NULL)

## JSON Indexing (Future Enhancement)

SQLite supports JSON indexes for frequently-queried fields:

```sql
-- Example: Index on "name" field in object data
CREATE INDEX idx_object_name
ON objects(json_extract(data, '$.name'));

-- Example: Index on nested field
CREATE INDEX idx_object_set_count
ON objects(json_array_length(data, '$.sets'));
```

**When to add:**
- Performance profiling identifies slow queries
- Specific fields are frequently filtered/sorted

## Data Relationships

### Schema → Objects (One-to-Many)

- One schema can have many objects
- Enforced by foreign key: `objects.schema_id` → `schemas.id`
- Deletion prevented if objects exist

```
schemas (id: "schema-123")
   └─→ objects (schema_id: "schema-123") [many]
```

### Object → Object References (Stored in JSON)

- References between objects stored in the JSON data
- No database-level foreign keys
- Application-level enforcement

```
objects (id: "exercise-456")
   ↑
   └─ objects (data contains "exercise-456") [many]
```

**Reference Lookup Algorithm:**
1. Scan all objects
2. Parse JSON data
3. Search for target ID recursively
4. Build reference list

## Soft Delete Pattern

Objects use soft deletes:
- `deleted_at IS NULL`: Object is active
- `deleted_at IS NOT NULL`: Object is deleted

**Benefits:**
- Preserves data history
- Enables undo/restore functionality
- Required for future sync features

**Queries:**
- Always filter: `WHERE deleted_at IS NULL`
- Cleanup (future): Periodic hard delete of old soft-deleted objects

## Sync-Ready Fields

Fields designed for future multi-device sync:

| Field | Purpose |
|-------|---------|
| `created_at` | Track when object was created |
| `updated_at` | Track last modification time |
| `deleted_at` | Track soft deletes |
| `version` | Detect conflicts (optimistic locking) |

**Conflict Resolution Strategy (Future):**
- Last-write-wins using `updated_at`
- Version check for optimistic locking
- Merge strategies for collaborative editing

## Validation

### Schema-Level Validation

All data in `objects.data` must validate against the corresponding schema:

1. The object editor checks required fields before submitting
2. Server validates with santhosh-tekuri/jsonschema
3. Validation errors prevent insert/update

### Database-Level Validation

SQLite enforces:
- NOT NULL constraints
- PRIMARY KEY uniqueness
- FOREIGN KEY references
- CHECK constraints (future)

## Performance Characteristics

### Query Performance

| Operation | Performance | Notes |
|-----------|-------------|-------|
| Schema lookup by ID | O(1) | Indexed by primary key |
| Schema lookup by name | O(1) | Unique index |
| List all schemas | O(n) | n = number of schemas |
| Object lookup by ID | O(1) | Indexed by primary key |
| Objects by schema | O(n) | Indexed by schema_id |
| Object reference lookup | O(n*m) | n = objects, m = avg JSON depth |
| JSON field search | O(n) | Can be improved with JSON indexes |

### Storage

- **Schemas**: Typically small (< 10KB each)
- **Objects**: Varies widely (1KB - 1MB depending on data)
- **Database Size**: Grows linearly with object count
- **Compression**: SQLite auto-vacuums (future config)

## Backup and Restore

### File-Based Backup

```bash
# Backup
cp ~/.data-entry-app/data.db ~/backup-$(date +%Y%m%d).db

# Restore
cp ~/backup-20251125.db ~/.data-entry-app/data.db
```

### JSON Export/Import

```bash
# Export via API
curl http://localhost:8080/api/export > backup.json

# Import via API
curl -X POST http://localhost:8080/api/import \
  -H "Content-Type: application/json" \
  -d @backup.json
```

**Format:**

```json
{
  "schemas": [...],
  "objects": [...],
  "exported_at": "2025-11-25T10:30:00Z"
}
```

## Migration Strategies

### Schema Evolution

When a schema changes:

1. **Version Update**: `version` field incremented
2. **Object Migration**: All objects re-validated
3. **Transformation**: Data transformed to match new schema
4. **Validation**: All objects must validate or rollback

**Safe Changes (Automatic):**
- Add optional field
- Remove required constraint
- Increase max length/value

**Risky Changes (Require Approval):**
- Remove field (data loss)
- Change type (transformation)
- Add required field

### Database Schema Migration

If we ever need to change the `schemas` or `objects` table structure:

```sql
-- Example: Add new column
ALTER TABLE objects ADD COLUMN synced_at DATETIME;

-- Update version tracking
CREATE TABLE schema_version (version INTEGER);
INSERT INTO schema_version VALUES (1);
```

## Query Examples

### Get all objects for a schema

```sql
SELECT * FROM objects
WHERE schema_id = 'schema-uuid'
  AND deleted_at IS NULL
ORDER BY created_at DESC;
```

### Get objects created in date range

```sql
SELECT * FROM objects
WHERE created_at BETWEEN '2025-11-01' AND '2025-11-30'
  AND deleted_at IS NULL;
```

### Find objects with specific field value

```sql
SELECT * FROM objects
WHERE json_extract(data, '$.name') = 'Monday Workout'
  AND deleted_at IS NULL;
```

### Count objects by schema

```sql
SELECT s.name, COUNT(o.id) as count
FROM schemas s
LEFT JOIN objects o ON s.id = o.schema_id AND o.deleted_at IS NULL
GROUP BY s.id;
```

### Find objects referencing a specific ID

```sql
SELECT * FROM objects
WHERE deleted_at IS NULL
  AND data LIKE '%target-uuid%';
```

*Note: This is a simple string search. More sophisticated reference lookup is done in application code.*

## Security Considerations

### SQL Injection

**Protection:**
- All queries use parameterized statements
- No string concatenation for SQL
- User input never directly in SQL

**Example (Safe):**

```go
query := "SELECT * FROM objects WHERE id = ?"
row := db.QueryRow(query, userInput)
```

**Example (Unsafe - Never Do This):**

```go
// NEVER DO THIS
query := fmt.Sprintf("SELECT * FROM objects WHERE id = '%s'", userInput)
```

### JSON Injection

**Protection:**
- All JSON validated before storage
- JSON Schema enforcement
- No eval() or similar dynamic code execution

## Monitoring and Maintenance

### Database Size Monitoring

```sql
-- Check database size
SELECT page_count * page_size as size_bytes
FROM pragma_page_count(), pragma_page_size();
```

### Index Usage Statistics

```sql
-- SQLite doesn't have built-in index usage stats
-- Use EXPLAIN QUERY PLAN to verify index usage
EXPLAIN QUERY PLAN
SELECT * FROM objects WHERE schema_id = 'test';
```

### Vacuum and Optimize

```sql
-- Reclaim space and optimize
VACUUM;

-- Rebuild indexes
REINDEX;

-- Analyze for query optimization
ANALYZE;
```

**Schedule**: Should be run periodically (manual or automated future enhancement)

## Future Enhancements

### Full-Text Search

```sql
CREATE VIRTUAL TABLE objects_fts USING fts5(
  id UNINDEXED,
  data
);

-- Sync with objects table via triggers
```

### Audit Log

```sql
CREATE TABLE audit_log (
  id TEXT PRIMARY KEY,
  table_name TEXT,
  record_id TEXT,
  operation TEXT, -- INSERT, UPDATE, DELETE
  user_id TEXT,   -- Future: multi-user
  timestamp DATETIME,
  old_data TEXT,
  new_data TEXT
);
```

### Partitioning

For large datasets, partition by:
- Schema type
- Date ranges
- Active vs archived

## Troubleshooting

### Database Locked

**Symptom**: "database is locked" errors

**Cause**: Another process has a write lock

**Solutions:**
- Close other connections
- Enable WAL mode: `PRAGMA journal_mode=WAL;`
- Increase busy timeout: `PRAGMA busy_timeout=5000;`

### Corrupted Database

**Symptom**: Cannot open database file

**Recovery:**
```bash
# Try SQLite recovery
sqlite3 data.db ".recover" > recovered.sql
sqlite3 new-data.db < recovered.sql

# Restore from backup
cp backup.db data.db
```

### Slow Queries

**Diagnosis:**
```sql
EXPLAIN QUERY PLAN SELECT ...;
```

**Solutions:**
- Add JSON indexes for frequently-queried fields
- Analyze and vacuum database
- Consider pagination for large result sets

## Schema Definition

Full SQL for database initialization:

```sql
-- schemas table
CREATE TABLE IF NOT EXISTS schemas (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  schema TEXT NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  version INTEGER DEFAULT 1
);

-- objects table
CREATE TABLE IF NOT EXISTS objects (
  id TEXT PRIMARY KEY,
  schema_id TEXT NOT NULL,
  data TEXT NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  deleted_at DATETIME,
  version INTEGER DEFAULT 1,
  FOREIGN KEY (schema_id) REFERENCES schemas(id) ON DELETE RESTRICT
);

-- indexes
CREATE INDEX IF NOT EXISTS idx_objects_schema_id ON objects(schema_id);
CREATE INDEX IF NOT EXISTS idx_objects_created_at ON objects(created_at);
CREATE INDEX IF NOT EXISTS idx_objects_deleted_at ON objects(deleted_at);
```
