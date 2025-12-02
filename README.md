# Data Entry Application

A flexible, schema-driven data management system that allows you to define custom data structures and manage hierarchical data with nested relationships. Built with Go and React, designed to compile to a single standalone executable.

## Features

- **Dynamic Schema Definition**: Define data structures using JSON Schema
- **Nested Data Support**: Unlimited depth for nested objects and arrays
- **Flexible Relationships**: One-to-many, many-to-many, and one-to-one relationships
- **Inline Data Entry**: Add nested items inline (e.g., add workout sets within a workout)
- **Schema Evolution**: Modify schemas after data exists with automatic migration support
- **Referential Integrity**: Prevent deletion of referenced objects with lookup capabilities
- **Import/Export**: Easy backup and sharing via JSON or SQLite file export
- **Local Storage**: All data stored locally in SQLite - no cloud dependency
- **Standalone Executable**: Single binary with no runtime dependencies

## Use Cases

- **Workout Tracking**: Define workouts with sets, exercises, and measurements
- **Recipe Management**: Recipes with ingredients, steps, and nutritional info
- **Project Management**: Projects with tasks, subtasks, and dependencies
- **Research Data Collection**: Custom forms for collecting structured research data
- **Inventory Management**: Products with variants, locations, and quantities
- **Any Hierarchical Data**: Design your own schema for your specific needs

## Quick Start

### Prerequisites

- **Go**: 1.25+ ([Download](https://go.dev/dl/))
- **Node.js**: 18+ ([Download](https://nodejs.org/))

### Running in Development Mode

#### Easy Way (Using Scripts)

```bash
# Check status
scripts/status.sh

# Start both servers
scripts/start-dev.sh

# Stop both servers
scripts/stop-dev.sh
```

Then open your browser to: **http://localhost:5173**

#### Manual Way

**Terminal 1 - Backend**:
```bash
cd backend
go run main.go
```

**Terminal 2 - Frontend**:
```bash
cd frontend
npm install  # Only needed first time
npm run dev
```

**Access**:
- Frontend: http://localhost:5173
- Backend API: http://localhost:8080/api

### Building for Production

#### Easy Way (Using Script)

```bash
scripts/build.sh
```

Then run:
```bash
cd backend
./data-entry-app
```

#### Manual Way

```bash
# Build frontend
cd frontend
npm run build

# Build backend (includes embedded frontend)
cd ../backend
go build -o data-entry-app

# Run
./data-entry-app
```

Access at: http://localhost:8080

## Utility Scripts

The following scripts are provided for convenience:

| Script | Description |
|--------|-------------|
| `scripts/status.sh` | Check if servers are running and view database stats |
| `scripts/start-dev.sh` | Start both backend and frontend servers |
| `scripts/stop-dev.sh` | Stop both servers |
| `scripts/build.sh` | Build production executable |
| `scripts/reset-db.sh` | Reset database (creates backup first) |

**Examples**:

```bash
# Check what's running
scripts/status.sh

# Start everything
scripts/start-dev.sh

# Stop everything
scripts/stop-dev.sh

# Build for production
scripts/build.sh
```

## Example: Workout Tracking

### 1. Define a Schema

```json
{
  "type": "object",
  "title": "Workout",
  "properties": {
    "name": {
      "type": "string",
      "minLength": 1
    },
    "date": {
      "type": "string",
      "format": "date"
    },
    "sets": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "exercise": {
            "type": "string",
            "x-ref": "Exercise",
            "x-display-field": "name"
          },
          "reps": {
            "type": "integer",
            "minimum": 1
          },
          "weight": {
            "type": "number",
            "minimum": 0
          }
        },
        "required": ["exercise", "reps"]
      }
    }
  },
  "required": ["name", "date"]
}
```

### 2. Enter Data

The application generates a form automatically:

```
Name: [Monday Upper Body________________]
Date: [2025-11-25_____]

Sets:
┌────────────────────────────────────┐
│ Exercise: [Bench Press ▼]          │
│ Reps: [10]  Weight: [135]     [✕]  │
└────────────────────────────────────┘
┌────────────────────────────────────┐
│ Exercise: [Overhead Press ▼]       │
│ Reps: [8]   Weight: [95]      [✕]  │
└────────────────────────────────────┘
[+ Add Set]

[Cancel]                       [Save]
```

### 3. Data Stored as JSON

```json
{
  "name": "Monday Upper Body",
  "date": "2025-11-25",
  "sets": [
    {
      "exercise": "uuid-bench-press",
      "reps": 10,
      "weight": 135
    },
    {
      "exercise": "uuid-overhead-press",
      "reps": 8,
      "weight": 95
    }
  ]
}
```

## Architecture

### Tech Stack

**Backend:**
- Go 1.25+
- Fiber (web framework)
- SQLite (database)
- JSON Schema validation

**Frontend:**
- React 18
- TypeScript
- Vite (build tool)
- TanStack Query (data fetching)
- React Hook Form (forms)
- dnd-kit (drag and drop)

### Database Design

Uses a **generic storage model**:

| Table | Purpose |
|-------|---------|
| `schemas` | Stores JSON Schema definitions |
| `objects` | Stores data as JSON documents |

Benefits:
- Schema changes don't require database migrations
- Perfect for hierarchical/nested data
- Simple import/export
- No dynamic SQL generation

## Documentation

Comprehensive documentation is available in the `docs/` directory:

- **[ARCHITECTURE.md](docs/ARCHITECTURE.md)**: System architecture and design decisions
- **[API.md](docs/API.md)**: Complete REST API documentation
- **[DATABASE.md](docs/DATABASE.md)**: Database schema and query examples
- **[COMPONENTS.md](docs/COMPONENTS.md)**: Frontend component specifications
- **[DEVELOPMENT.md](docs/DEVELOPMENT.md)**: Developer guide and common tasks

## Current Status

### ✅ Completed (Phase 1 - Backend)

- [x] Go project structure with Fiber
- [x] SQLite database with generic storage model
- [x] Complete CRUD operations for schemas
- [x] Complete CRUD operations for objects
- [x] JSON Schema validation (backend)
- [x] REST API endpoints
- [x] Import/Export functionality
- [x] Referential integrity checks
- [x] Server running and tested

### ✅ Completed (Phase 2 - Frontend Foundation)

- [x] React + TypeScript + Vite setup
- [x] TypeScript types for all models
- [x] API client with axios
- [x] React Query hooks for data fetching
- [x] Basic routing structure
- [x] CSS styling framework

### 🚧 In Progress (Phase 3 - Dynamic Forms)

- [ ] Schema List component
- [ ] Schema Editor component
- [ ] Object List component
- [ ] Object Editor component
- [ ] Dynamic form generation from JSON Schema
- [ ] Field renderers (string, number, date, etc.)
- [ ] Nested array fields with add/delete/reorder
- [ ] Reference field dropdowns

### 📋 Planned (Phase 4+)

- [ ] Schema migration UI
- [ ] Validation error display
- [ ] Search and filtering
- [ ] Bulk operations
- [ ] Import/Export UI
- [ ] Multi-device sync
- [ ] React Native mobile app
- [ ] GraphQL API option

## API Examples

### Create a Schema

```bash
curl -X POST http://localhost:8080/api/schemas \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Task",
    "schema": "{\"type\":\"object\",\"properties\":{\"title\":{\"type\":\"string\"},\"completed\":{\"type\":\"boolean\"}},\"required\":[\"title\"]}"
  }'
```

### Create an Object

```bash
curl -X POST http://localhost:8080/api/objects \
  -H "Content-Type: application/json" \
  -d '{
    "schema_id": "YOUR_SCHEMA_ID",
    "data": "{\"title\":\"Buy groceries\",\"completed\":false}"
  }'
```

### List All Objects

```bash
curl http://localhost:8080/api/objects
```

## Custom JSON Schema Extensions

The application supports custom `x-` properties for enhanced functionality:

```json
{
  "exercises": {
    "type": "array",
    "items": {
      "type": "string",
      "x-ref": "Exercise",           // Reference to Exercise schema
      "x-display-field": "name"       // Show 'name' field in dropdown
    },
    "x-ordered": false,               // Unordered set (no drag handles)
    "x-inline-form": true             // Show inline add forms
  }
}
```

## Database Location

```
~/.data-entry-app/data.db
```

### Backup

```bash
# File backup
cp ~/.data-entry-app/data.db ~/backup.db

# JSON export via API
curl http://localhost:8080/api/export > backup.json

# SQLite file download
curl http://localhost:8080/api/export/db -o backup.db
```

## Development

See [DEVELOPMENT.md](docs/DEVELOPMENT.md) for detailed development instructions.

### Quick Development Setup

```bash
# Backend
cd backend
go run main.go

# Frontend (new terminal)
cd frontend
npm install
npm run dev
```

### Running Tests

```bash
# Backend
cd backend
go test ./...

# Frontend
cd frontend
npm test
```

## Building

### Single Platform

```bash
cd backend
go build -o data-entry-app
```

### Cross-Platform

```bash
# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o data-entry-app-mac-intel

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o data-entry-app-mac-arm

# Windows
GOOS=windows GOARCH=amd64 go build -o data-entry-app.exe

# Linux
GOOS=linux GOARCH=amd64 go build -o data-entry-app-linux
```

## Project Structure

```
data-entry-app/
├── backend/              # Go backend
│   ├── main.go
│   ├── db/              # Database layer
│   ├── handlers/        # HTTP handlers
│   └── models/          # Data models
├── frontend/            # React frontend
│   └── src/
│       ├── components/  # React components
│       ├── hooks/       # Custom hooks
│       └── services/    # API clients
└── docs/                # Documentation
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

See [DEVELOPMENT.md](docs/DEVELOPMENT.md) for detailed guidelines.

## Troubleshooting

### Backend Won't Start

**Error**: `bind: address already in use`

```bash
lsof -i :8080
kill -9 <PID>
```

### Database Issues

**Reset database**:

```bash
rm ~/.data-entry-app/data.db
# Restart backend
```

**View database**:

```bash
sqlite3 ~/.data-entry-app/data.db
.tables
SELECT * FROM schemas;
```

### CORS Errors

Make sure backend CORS allows frontend origin:

```go
// backend/main.go - already configured
AllowOrigins: "http://localhost:5173"
```

## Future Enhancements

### Near Term
- Complete frontend component implementation
- Schema migration UI with preview
- Full-text search
- Pagination for large datasets

### Medium Term
- Multi-device sync with conflict resolution
- Offline support (PWA)
- Batch operations
- Advanced filtering and search

### Long Term
- React Native mobile app
- GraphQL API option
- Multi-user support with authentication
- Real-time collaboration

## Design Philosophy

1. **User Freedom**: Users define their own schemas without constraints
2. **Simplicity**: Single binary, local storage, no cloud dependencies
3. **Flexibility**: Support any hierarchical data structure
4. **Standards**: Use JSON Schema for validation
5. **Future-Ready**: Architecture supports sync, mobile, and scaling

## Learning Resources

This project demonstrates:
- Go backend with Fiber
- React + TypeScript frontend
- SQLite with JSON storage
- JSON Schema validation
- REST API design
- React Query state management
- Dynamic form generation
- Nested data structures

Perfect for learning modern full-stack development!

## License

[Your chosen license]

## Acknowledgments

- [Fiber](https://gofiber.io/) - Express-inspired web framework
- [React](https://react.dev/) - UI library
- [Vite](https://vitejs.dev/) - Build tool
- [TanStack Query](https://tanstack.com/query) - Data fetching
- [AJV](https://ajv.js.org/) - JSON Schema validator
- [dnd-kit](https://dndkit.com/) - Drag and drop

## Contact

[Your contact information]

---

**Status**: Active Development

**Current Version**: 0.1.0 (Alpha)

Built with ❤️ as a learning project
