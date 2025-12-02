# Data Entry Application - Architecture Documentation

## Overview

The Data Entry Application is a flexible, schema-driven data management system that allows users to define custom data structures and manage hierarchical data with nested relationships. Built with a Go backend and React frontend, it's designed as a single-page application that compiles to a standalone executable.

## Architecture Principles

### Core Design Decisions

1. **Generic Storage Model**: Instead of creating database tables for each user-defined schema, we use a generic storage approach with two tables: `schemas` (storing JSON Schema definitions) and `objects` (storing data as JSON).

2. **Schema-Driven**: All data validation and form generation is driven by JSON Schema specifications, providing flexibility and standards compliance.

3. **Client-Server Separation**: Clear separation between backend (Go/SQLite) and frontend (React), communicating via REST API.

4. **Future-Ready**: Architecture designed to support:
   - Multi-device sync (fields already in place)
   - GraphQL migration (business logic separated from HTTP handlers)
   - React Native mobile apps (REST API reusable)

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Frontend (React)                      │
├─────────────────────────────────────────────────────────────┤
│  Components                                                   │
│  ├── Schemas (List, Create, Edit, Delete)                   │
│  ├── Objects (List, Create, Edit, Delete)                   │
│  └── Forms (Dynamic, Nested Arrays, References)             │
│                                                               │
│  State Management                                            │
│  ├── React Query (Server state)                             │
│  └── React Context/Hooks (UI state)                         │
│                                                               │
│  Services                                                     │
│  ├── API Client (Axios)                                      │
│  └── Validation (AJV - JSON Schema)                         │
└─────────────────────────────────────────────────────────────┘
                              │
                              │ HTTP/REST
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      Backend (Go + Fiber)                     │
├─────────────────────────────────────────────────────────────┤
│  HTTP Layer                                                   │
│  ├── Routes & Middleware (CORS, Logging, Recovery)          │
│  └── Error Handler                                           │
│                                                               │
│  Handlers (REST Endpoints)                                   │
│  ├── Schema Handlers (CRUD)                                 │
│  ├── Object Handlers (CRUD + References)                    │
│  ├── Validation Handler                                      │
│  └── Import/Export Handlers                                 │
│                                                               │
│  Business Logic                                              │
│  ├── Schema Management                                       │
│  ├── Object Management                                       │
│  ├── Validation (JSON Schema)                               │
│  ├── Reference Tracking                                      │
│  └── Migration Logic (Future)                               │
│                                                               │
│  Data Layer                                                   │
│  ├── Database Connection                                     │
│  ├── Schema Repository                                       │
│  └── Object Repository                                       │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    SQLite Database                            │
├─────────────────────────────────────────────────────────────┤
│  Tables                                                       │
│  ├── schemas (id, name, schema, timestamps, version)        │
│  └── objects (id, schema_id, data, timestamps, version)     │
│                                                               │
│  Indexes                                                      │
│  ├── idx_objects_schema_id                                  │
│  ├── idx_objects_created_at                                 │
│  └── idx_objects_deleted_at                                 │
└─────────────────────────────────────────────────────────────┘
```

## Data Flow

### Creating an Object

```
User Input → DynamicForm Component → Validation (AJV)
    ↓
API Request (POST /api/objects)
    ↓
Backend Handler → Validate Against Schema → Database Insert
    ↓
Response → React Query Cache Update → UI Update
```

### Schema Evolution

```
User Modifies Schema → Schema Update Request
    ↓
Backend Analyzes Changes (Safe vs Risky)
    ↓
├─ Safe Changes → Apply Automatically → Update Version
└─ Risky Changes → Return Preview → User Approval → Migration → Update Version
    ↓
All Objects Re-validated → Database Transaction → Success/Rollback
```

### Reference Resolution

```
Object Delete Request
    ↓
Backend Scans All Objects → Search JSON for Object ID
    ↓
├─ No References → Soft Delete (set deleted_at)
└─ Has References → Return Error + Reference List → User Updates First
```

## Technology Stack

### Backend

| Technology | Purpose | Why Chosen |
|------------|---------|------------|
| **Go 1.25+** | Backend language | Performance, single binary compilation, excellent concurrency |
| **Fiber v2** | Web framework | Express-like API, fast, easy to learn |
| **modernc.org/sqlite** | Database driver | Pure Go (no CGo), easier cross-compilation |
| **santhosh-tekuri/jsonschema** | JSON Schema validation | Comprehensive JSON Schema v7 support |
| **google/uuid** | UUID generation | Standard UUID generation for IDs |

### Frontend

| Technology | Purpose | Why Chosen |
|------------|---------|------------|
| **React 18** | UI library | Component-based, large ecosystem, React Native compatible |
| **TypeScript** | Type safety | Catch errors early, better developer experience |
| **Vite** | Build tool | Fast HMR, modern, simple configuration |
| **React Router** | Routing | Standard React routing solution |
| **TanStack Query** | Server state | Caching, background updates, optimistic updates |
| **Axios** | HTTP client | Promise-based, interceptors, better error handling |
| **AJV** | JSON Schema validation | Fast, standard-compliant, same validation as backend |
| **React Hook Form** | Form management | Performance, minimal re-renders, validation integration |
| **dnd-kit** | Drag and drop | Modern, accessible, TypeScript support |

## Directory Structure

```
data-entry-app/
├── backend/
│   ├── main.go                    # Entry point, server setup
│   ├── db/
│   │   ├── database.go            # Database initialization
│   │   ├── schemas.go             # Schema repository
│   │   └── objects.go             # Object repository
│   ├── handlers/
│   │   ├── errors.go              # Error handler
│   │   ├── schemas.go             # Schema HTTP handlers
│   │   ├── objects.go             # Object HTTP handlers
│   │   └── validation.go          # Validation handlers
│   ├── models/
│   │   ├── schema.go              # Schema data models
│   │   ├── object.go              # Object data models
│   │   └── response.go            # API response models
│   ├── migration/
│   │   └── migration.go           # Schema migration logic (future)
│   └── go.mod                     # Go dependencies
│
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   │   ├── schemas/           # Schema-related components
│   │   │   ├── objects/           # Object-related components
│   │   │   └── forms/             # Dynamic form components
│   │   ├── hooks/
│   │   │   ├── useSchemas.ts      # Schema React Query hooks
│   │   │   └── useObjects.ts      # Object React Query hooks
│   │   ├── services/
│   │   │   ├── api.ts             # API client
│   │   │   └── validation.ts      # Client-side validation
│   │   ├── types/
│   │   │   ├── schema.ts          # Schema TypeScript types
│   │   │   ├── object.ts          # Object TypeScript types
│   │   │   └── api.ts             # API TypeScript types
│   │   ├── App.tsx                # Main app component
│   │   └── main.tsx               # Entry point
│   └── package.json               # Frontend dependencies
│
├── docs/
│   ├── ARCHITECTURE.md            # This file
│   ├── API.md                     # API documentation
│   ├── DATABASE.md                # Database schema
│   ├── COMPONENTS.md              # Frontend components
│   └── DEVELOPMENT.md             # Development guide
│
└── README.md                       # Project overview
```

## Key Architectural Patterns

### Generic Storage Pattern

**Problem**: Users can define arbitrary schemas. Creating database tables dynamically is complex and risky.

**Solution**: Store schemas as JSON Schema definitions and all data as JSON documents in generic tables.

**Trade-offs**:
- ✅ Schema evolution is simple (just update JSON)
- ✅ No dynamic SQL generation security risks
- ✅ Import/export is straightforward
- ❌ Slightly slower queries (but mitigated with JSON indexes)
- ❌ No native foreign key enforcement (handled in application layer)

### Repository Pattern

**Implementation**: Each data entity (Schema, Object) has a repository file in the `db/` directory that handles all database operations.

**Benefits**:
- Clear separation of concerns
- Easy to test (can mock repositories)
- Business logic stays in handlers
- Database implementation details hidden

### React Query for Server State

**Why**: Separates server state (data from API) from UI state (form inputs, modals).

**Benefits**:
- Automatic caching
- Background refetching
- Optimistic updates
- Reduced boilerplate

### JSON Schema as Contract

**Role**: JSON Schema serves as the contract between:
1. User (defines data structure)
2. Backend (validates data)
3. Frontend (generates forms and validates)

**Benefits**:
- Single source of truth
- Industry standard
- Extensible with custom properties (`x-*`)

## Scalability Considerations

### Current Limitations (Single-User, Local)

- Single SQLite file
- No authentication/authorization
- No concurrent user support
- Local file system storage

### Future Scalability Path

1. **Multi-User**:
   - Add authentication (JWT)
   - Add user table
   - Add user_id to objects and schemas
   - Row-level security

2. **Multi-Device Sync**:
   - Already have sync fields (created_at, updated_at, deleted_at, version)
   - Implement conflict resolution
   - Add sync API endpoints
   - Consider CRDTs for concurrent edits

3. **Performance Optimization**:
   - Add JSON indexes for frequently queried fields
   - Implement pagination
   - Add caching layer (Redis)
   - Consider read replicas

4. **GraphQL Migration**:
   - Business logic already separated from HTTP handlers
   - Add GraphQL layer on top
   - Reuse validation and repository code
   - Better for complex nested queries

## Security Considerations

### Current Implementation

1. **SQL Injection Protection**: Using parameterized queries throughout
2. **JSON Validation**: All user input validated against JSON Schema
3. **CORS**: Configured for localhost development (needs production config)
4. **Error Handling**: Sensitive error details not exposed to client

### Production Hardening (Future)

1. Add rate limiting
2. Add input sanitization beyond JSON validation
3. Add HTTPS/TLS
4. Add authentication and authorization
5. Add audit logging
6. Implement CSRF protection
7. Content Security Policy headers

## Error Handling Strategy

### Backend

- **Panic Recovery**: Fiber middleware catches panics
- **Structured Errors**: Consistent APIResponse format
- **Error Codes**: Machine-readable error codes
- **Validation Errors**: Detailed field-level errors

### Frontend

- **React Query**: Built-in error handling and retry logic
- **Error Boundaries**: Catch React component errors (future)
- **User-Friendly Messages**: Technical errors translated to user language
- **Toast Notifications**: Non-blocking error display (future)

## Performance Characteristics

### Database

- **Read Performance**: Fast for small to medium datasets (<100K objects)
- **Write Performance**: Single-threaded SQLite limits concurrent writes
- **JSON Queries**: Slower than relational queries but acceptable for use case
- **Indexing**: Can index JSON fields if needed

### Frontend

- **Initial Load**: Fast (lazy loading, code splitting)
- **Form Rendering**: Dynamic forms may be slower for deeply nested schemas
- **Optimistic Updates**: UI feels instant with React Query
- **Bundle Size**: ~500KB gzipped with all dependencies

## Testing Strategy (Future)

### Backend

1. **Unit Tests**: Test repository functions, validation logic
2. **Integration Tests**: Test API endpoints with test database
3. **Validation Tests**: Test JSON Schema validation edge cases

### Frontend

1. **Unit Tests**: Test components, hooks, utilities
2. **Integration Tests**: Test component interactions with mocked API
3. **E2E Tests**: Test full user workflows with Playwright/Cypress

## Deployment

### Development

```bash
# Backend
cd backend
go run main.go

# Frontend (separate terminal)
cd frontend
npm run dev
```

### Production Build

```bash
# Build frontend
cd frontend
npm run build

# Embed frontend in Go binary
cd ../backend
go build -o data-entry-app

# Run single executable
./data-entry-app
```

### Distribution

- Single executable for each platform (Windows, macOS, Linux)
- Cross-compilation: `GOOS=windows GOARCH=amd64 go build`
- Database stored in user home directory: `~/.data-entry-app/data.db`

## Configuration

### Environment Variables (Future)

- `PORT`: Server port (default: 8080)
- `DB_PATH`: Database file path (default: ~/.data-entry-app/data.db)
- `CORS_ORIGINS`: Allowed CORS origins
- `LOG_LEVEL`: Logging verbosity

### Build-Time Configuration

- Embedded frontend assets
- API base URL (compile-time constant for production)

## Monitoring and Observability (Future)

1. **Logging**: Structured logging with log levels
2. **Metrics**: Request counts, response times, error rates
3. **Health Checks**: `/health` endpoint
4. **Database Metrics**: Connection pool stats, query times

## Migration Path to GraphQL

When ready to migrate:

1. Keep REST API for backwards compatibility
2. Add GraphQL layer using gqlgen
3. Reuse existing repository and validation code
4. Frontend gradually migrates to GraphQL queries
5. Deprecate REST API endpoints once migration complete

## Conclusion

This architecture balances:
- **Simplicity**: Easy to understand and modify
- **Flexibility**: User-defined schemas, extensible design
- **Performance**: Good enough for target use case
- **Future-Proofing**: Clear migration paths for scaling

The generic storage model is the key architectural decision that enables schema flexibility while maintaining simplicity. The separation of concerns (handlers → repositories → database) and the use of industry standards (JSON Schema, REST API) make the codebase maintainable and extensible.
