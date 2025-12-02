# API Documentation

## Base URL

```
http://localhost:8080/api
```

## Response Format

All API responses follow a consistent format:

### Success Response

```json
{
  "success": true,
  "data": { /* response data */ },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

### Error Response

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message",
    "details": [
      {
        "field": "field_name",
        "message": "Field-specific error"
      }
    ]
  },
  "timestamp": "2025-11-25T10:30:00Z"
}
```

## Error Codes

| Code | Description |
|------|-------------|
| `BAD_REQUEST` | Invalid request format or parameters |
| `NOT_FOUND` | Resource not found |
| `VALIDATION_ERROR` | Data validation failed |
| `VALIDATION_FAILED` | JSON Schema validation failed |
| `DATABASE_ERROR` | Database operation failed |
| `INVALID_SCHEMA` | Invalid JSON Schema format |
| `DELETE_FAILED` | Unable to delete (e.g., has references) |
| `IMPORT_ERROR` | Import operation failed |
| `EXPORT_ERROR` | Export operation failed |
| `INTERNAL_ERROR` | Unexpected server error |

---

## Schema Endpoints

### List All Schemas

```
GET /api/schemas
```

**Response:**

```json
{
  "success": true,
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "Workout",
      "schema": "{\"type\":\"object\",\"properties\":{...}}",
      "created_at": "2025-11-25T10:00:00Z",
      "updated_at": "2025-11-25T10:00:00Z",
      "version": 1
    }
  ],
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

### Get Schema by ID

```
GET /api/schemas/:id
```

**Parameters:**
- `id` (path): Schema UUID

**Response:**

```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Workout",
    "schema": "{\"type\":\"object\",\"properties\":{...}}",
    "created_at": "2025-11-25T10:00:00Z",
    "updated_at": "2025-11-25T10:00:00Z",
    "version": 1
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Error Responses:**
- `404 NOT_FOUND`: Schema does not exist

### Create Schema

```
POST /api/schemas
```

**Request Body:**

```json
{
  "name": "Workout",
  "schema": "{\"type\":\"object\",\"properties\":{\"name\":{\"type\":\"string\"},\"date\":{\"type\":\"string\",\"format\":\"date\"}}}"
}
```

**Fields:**
- `name` (required): Unique schema name
- `schema` (required): JSON Schema definition as string

**Response:**

```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Workout",
    "schema": "{...}",
    "created_at": "2025-11-25T10:00:00Z",
    "updated_at": "2025-11-25T10:00:00Z",
    "version": 1
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Error Responses:**
- `400 BAD_REQUEST`: Invalid request format
- `400 INVALID_SCHEMA`: Schema is not valid JSON
- `500 DATABASE_ERROR`: Database error (e.g., duplicate name)

### Update Schema

```
PUT /api/schemas/:id
```

**Parameters:**
- `id` (path): Schema UUID

**Request Body:**

```json
{
  "name": "Workout",
  "schema": "{\"type\":\"object\",\"properties\":{...}}"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Workout",
    "schema": "{...}",
    "created_at": "2025-11-25T10:00:00Z",
    "updated_at": "2025-11-25T11:00:00Z",
    "version": 2
  },
  "error": null,
  "timestamp": "2025-11-25T11:00:00Z"
}
```

**Notes:**
- Version number is automatically incremented
- Schema migration logic (future enhancement) will be triggered here

**Error Responses:**
- `404 NOT_FOUND`: Schema does not exist
- `400 INVALID_SCHEMA`: Schema is not valid JSON

### Delete Schema

```
DELETE /api/schemas/:id
```

**Parameters:**
- `id` (path): Schema UUID

**Response:**

```json
{
  "success": true,
  "data": {
    "deleted": true
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Error Responses:**
- `404 NOT_FOUND`: Schema does not exist
- `400 DELETE_FAILED`: Schema has objects (cannot delete)

### Get Schema Objects

```
GET /api/schemas/:id/objects
```

**Parameters:**
- `id` (path): Schema UUID

**Description:** Returns all objects that use this schema.

**Response:**

```json
{
  "success": true,
  "data": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440000",
      "schema_id": "550e8400-e29b-41d4-a716-446655440000",
      "data": "{\"name\":\"Monday Workout\",\"date\":\"2025-11-25\"}",
      "created_at": "2025-11-25T10:00:00Z",
      "updated_at": "2025-11-25T10:00:00Z",
      "version": 1
    }
  ],
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

---

## Object Endpoints

### List All Objects

```
GET /api/objects
```

**Query Parameters:**
- `schema_id` (optional): Filter by schema ID

**Examples:**
- `/api/objects` - Get all objects
- `/api/objects?schema_id=550e8400-e29b-41d4-a716-446655440000` - Get objects for specific schema

**Response:**

```json
{
  "success": true,
  "data": [
    {
      "id": "660e8400-e29b-41d4-a716-446655440000",
      "schema_id": "550e8400-e29b-41d4-a716-446655440000",
      "data": "{\"name\":\"Monday Workout\",\"date\":\"2025-11-25\",\"sets\":[{\"reps\":10,\"weight\":135}]}",
      "created_at": "2025-11-25T10:00:00Z",
      "updated_at": "2025-11-25T10:00:00Z",
      "deleted_at": null,
      "version": 1
    }
  ],
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

### Get Object by ID

```
GET /api/objects/:id
```

**Parameters:**
- `id` (path): Object UUID

**Response:**

```json
{
  "success": true,
  "data": {
    "id": "660e8400-e29b-41d4-a716-446655440000",
    "schema_id": "550e8400-e29b-41d4-a716-446655440000",
    "data": "{\"name\":\"Monday Workout\",\"date\":\"2025-11-25\",\"sets\":[{\"reps\":10,\"weight\":135}]}",
    "created_at": "2025-11-25T10:00:00Z",
    "updated_at": "2025-11-25T10:00:00Z",
    "deleted_at": null,
    "version": 1
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Error Responses:**
- `404 NOT_FOUND`: Object does not exist or is deleted

### Create Object

```
POST /api/objects
```

**Request Body:**

```json
{
  "schema_id": "550e8400-e29b-41d4-a716-446655440000",
  "data": "{\"name\":\"Monday Workout\",\"date\":\"2025-11-25\",\"sets\":[{\"reps\":10,\"weight\":135}]}"
}
```

**Fields:**
- `schema_id` (required): UUID of the schema this object belongs to
- `data` (required): JSON data as string, must validate against the schema

**Response:**

```json
{
  "success": true,
  "data": {
    "id": "660e8400-e29b-41d4-a716-446655440000",
    "schema_id": "550e8400-e29b-41d4-a716-446655440000",
    "data": "{...}",
    "created_at": "2025-11-25T10:00:00Z",
    "updated_at": "2025-11-25T10:00:00Z",
    "deleted_at": null,
    "version": 1
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Error Responses:**
- `400 BAD_REQUEST`: Invalid request format
- `404 SCHEMA_NOT_FOUND`: Schema does not exist
- `422 VALIDATION_FAILED`: Data does not match schema

**Example Validation Error:**

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Data does not match schema",
    "details": [
      {
        "field": "/name",
        "message": "missing property 'name'"
      }
    ]
  },
  "timestamp": "2025-11-25T10:30:00Z"
}
```

### Update Object

```
PUT /api/objects/:id
```

**Parameters:**
- `id` (path): Object UUID

**Request Body:**

```json
{
  "schema_id": "550e8400-e29b-41d4-a716-446655440000",
  "data": "{\"name\":\"Tuesday Workout\",\"date\":\"2025-11-26\",\"sets\":[{\"reps\":12,\"weight\":145}]}"
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "id": "660e8400-e29b-41d4-a716-446655440000",
    "schema_id": "550e8400-e29b-41d4-a716-446655440000",
    "data": "{...}",
    "created_at": "2025-11-25T10:00:00Z",
    "updated_at": "2025-11-25T11:00:00Z",
    "deleted_at": null,
    "version": 2
  },
  "error": null,
  "timestamp": "2025-11-25T11:00:00Z"
}
```

**Notes:**
- Version number is automatically incremented

**Error Responses:**
- `404 NOT_FOUND`: Object does not exist
- `422 VALIDATION_FAILED`: Data does not match schema

### Delete Object

```
DELETE /api/objects/:id
```

**Parameters:**
- `id` (path): Object UUID

**Description:** Soft deletes the object (sets `deleted_at` timestamp).

**Response:**

```json
{
  "success": true,
  "data": {
    "deleted": true
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Error Responses:**
- `404 NOT_FOUND`: Object does not exist
- `400 DELETE_FAILED`: Object is referenced by other objects

**Example Reference Error:**

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "DELETE_FAILED",
    "message": "cannot delete object: 3 objects reference this object",
    "details": null
  },
  "timestamp": "2025-11-25T10:30:00Z"
}
```

### Get Object References

```
GET /api/objects/:id/references
```

**Parameters:**
- `id` (path): Object UUID

**Description:** Returns all objects that reference this object.

**Response:**

```json
{
  "success": true,
  "data": {
    "object_id": "660e8400-e29b-41d4-a716-446655440000",
    "reference_count": 2,
    "references": [
      {
        "object_id": "770e8400-e29b-41d4-a716-446655440000",
        "schema": "Workout",
        "field_path": "exercises[0]",
        "display_name": "Monday Workout"
      },
      {
        "object_id": "880e8400-e29b-41d4-a716-446655440000",
        "schema": "Workout",
        "field_path": "exercises[1]",
        "display_name": "Wednesday Workout"
      }
    ]
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Error Responses:**
- `404 NOT_FOUND`: Object does not exist

---

## Validation Endpoint

### Validate Data

```
POST /api/validate
```

**Description:** Validates data against a schema without creating an object.

**Request Body:**

```json
{
  "schema_id": "550e8400-e29b-41d4-a716-446655440000",
  "data": "{\"name\":\"Test Workout\",\"date\":\"2025-11-25\"}"
}
```

**Success Response:**

```json
{
  "success": true,
  "data": {
    "valid": true
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Validation Failed Response:**

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "Data does not match schema",
    "details": [
      {
        "field": "/date",
        "message": "must be string but is number"
      }
    ]
  },
  "timestamp": "2025-11-25T10:30:00Z"
}
```

---

## Import/Export Endpoints

### Export Database as JSON

```
GET /api/export
```

**Description:** Exports all schemas and objects as JSON.

**Response:**

```json
{
  "success": true,
  "data": {
    "schemas": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "name": "Workout",
        "schema": "{...}",
        "created_at": "2025-11-25T10:00:00Z",
        "updated_at": "2025-11-25T10:00:00Z",
        "version": 1
      }
    ],
    "objects": [
      {
        "id": "660e8400-e29b-41d4-a716-446655440000",
        "schema_id": "550e8400-e29b-41d4-a716-446655440000",
        "data": "{...}",
        "created_at": "2025-11-25T10:00:00Z",
        "updated_at": "2025-11-25T10:00:00Z",
        "deleted_at": null,
        "version": 1
      }
    ],
    "exported_at": "2025-11-25T10:30:00Z"
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

### Import Database from JSON

```
POST /api/import
```

**Description:** Imports schemas and objects from JSON. Skips items that already exist (by ID).

**Request Body:**

```json
{
  "schemas": [...],
  "objects": [...]
}
```

**Response:**

```json
{
  "success": true,
  "data": {
    "imported": true
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Error Responses:**
- `400 BAD_REQUEST`: Invalid JSON format
- `500 IMPORT_ERROR`: Import failed (includes error message)

### Export Database File

```
GET /api/export/db
```

**Description:** Downloads the SQLite database file.

**Response:**
- Content-Type: `application/octet-stream`
- Content-Disposition: `attachment; filename="data-entry-app.db"`
- Body: Binary SQLite file

### Import Database File

```
POST /api/import/db
```

**Description:** Uploads a SQLite database file. Creates backup of existing database.

**Request:**
- Content-Type: `multipart/form-data`
- Form field: `file` (SQLite database file)

**Response:**

```json
{
  "success": true,
  "data": {
    "imported": true,
    "message": "Database imported successfully. Server restart required."
  },
  "error": null,
  "timestamp": "2025-11-25T10:30:00Z"
}
```

**Notes:**
- Server must be restarted for changes to take effect
- Existing database is backed up to `~/.data-entry-app/data.db.backup`

**Error Responses:**
- `400 BAD_REQUEST`: No file uploaded
- `400 INVALID_FILE`: File is not a valid SQLite database
- `500 IMPORT_ERROR`: Import failed

---

## Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request |
| 404 | Not Found |
| 422 | Unprocessable Entity (validation failed) |
| 500 | Internal Server Error |

---

## Rate Limiting

Currently not implemented. Future enhancement.

---

## Authentication

Currently not implemented. Future enhancement for multi-user support.

---

## Examples

### Complete Workflow: Create Schema and Object

**1. Create a schema:**

```bash
curl -X POST http://localhost:8080/api/schemas \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Task",
    "schema": "{\"type\":\"object\",\"properties\":{\"title\":{\"type\":\"string\"},\"completed\":{\"type\":\"boolean\"}},\"required\":[\"title\"]}"
  }'
```

**2. Create an object:**

```bash
curl -X POST http://localhost:8080/api/objects \
  -H "Content-Type: application/json" \
  -d '{
    "schema_id": "YOUR_SCHEMA_ID",
    "data": "{\"title\":\"Buy groceries\",\"completed\":false}"
  }'
```

**3. List all objects:**

```bash
curl http://localhost:8080/api/objects
```

**4. Update the object:**

```bash
curl -X PUT http://localhost:8080/api/objects/YOUR_OBJECT_ID \
  -H "Content-Type: application/json" \
  -d '{
    "schema_id": "YOUR_SCHEMA_ID",
    "data": "{\"title\":\"Buy groceries\",\"completed\":true}"
  }'
```

**5. Delete the object:**

```bash
curl -X DELETE http://localhost:8080/api/objects/YOUR_OBJECT_ID
```
