# Development Guide

## Getting Started

### Prerequisites

- **Go**: 1.25+ ([Download](https://go.dev/dl/))
- **Node.js**: 18+ ([Download](https://nodejs.org/))
- **npm**: 9+ (comes with Node.js)
- **Git**: For version control

### Installation

1. **Clone the repository** (if using version control):
```bash
git clone <repository-url>
cd data-entry-app
```

2. **Install backend dependencies**:
```bash
cd backend
go mod download
```

3. **Install frontend dependencies**:
```bash
cd ../frontend
npm install
```

## Project Structure

```
data-entry-app/
├── backend/                   # Go backend
│   ├── main.go               # Entry point
│   ├── db/                   # Database layer
│   ├── handlers/             # HTTP handlers
│   ├── models/               # Data models
│   ├── migration/            # Migration logic (future)
│   ├── go.mod               # Go dependencies
│   └── go.sum               # Dependency checksums
│
├── frontend/                 # React frontend
│   ├── src/
│   │   ├── components/      # React components
│   │   ├── hooks/           # Custom hooks
│   │   ├── services/        # API clients
│   │   ├── types/           # TypeScript types
│   │   ├── App.tsx          # Main component
│   │   └── main.tsx         # Entry point
│   ├── package.json         # Frontend dependencies
│   └── vite.config.ts       # Vite configuration
│
└── docs/                     # Documentation
    ├── ARCHITECTURE.md
    ├── API.md
    ├── DATABASE.md
    ├── COMPONENTS.md
    └── DEVELOPMENT.md        # This file
```

## Development Workflow

### Running in Development Mode

You'll need two terminal windows:

**Terminal 1 - Backend**:
```bash
cd backend
go run main.go
```

Output:
```
2025/11/25 13:40:14 Server starting on port :8080
 ┌───────────────────────────────────────────────────┐
 │                  Fiber v2.52.10                   │
 │               http://127.0.0.1:8080               │
 └───────────────────────────────────────────────────┘
```

**Terminal 2 - Frontend**:
```bash
cd frontend
npm run dev
```

Output:
```
  VITE v5.x.x  ready in xxx ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: use --host to expose
```

### Accessing the Application

- **Frontend**: http://localhost:5173
- **Backend API**: http://localhost:8080/api
- **Database**: `~/.data-entry-app/data.db`

### Making Changes

#### Backend Changes

1. Edit Go files in `backend/`
2. Server auto-reloads (if using `go run`)
3. Or manually restart: `Ctrl+C` and `go run main.go`

**Example: Add a new endpoint**

```go
// backend/handlers/example.go
package handlers

import (
    "github.com/gofiber/fiber/v2"
    "data-entry-app/models"
)

func GetExample(c *fiber.Ctx) error {
    return c.JSON(models.NewSuccessResponse(map[string]string{
        "message": "Hello from new endpoint",
    }))
}
```

```go
// backend/main.go
// Add route
api.Get("/example", handlers.GetExample)
```

#### Frontend Changes

1. Edit React/TypeScript files in `frontend/src/`
2. Vite automatically hot-reloads
3. See changes instantly in browser

**Example: Create a new component**

```typescript
// frontend/src/components/Example.tsx
import React from 'react';

export default function Example() {
  return (
    <div>
      <h2>Example Component</h2>
    </div>
  );
}
```

### Database Management

#### Database Location

```bash
~/.data-entry-app/data.db
```

#### Viewing Database

```bash
# Using SQLite CLI
sqlite3 ~/.data-entry-app/data.db

# Common commands
.tables          # List tables
.schema schemas  # View table schema
SELECT * FROM schemas;  # Query data
.quit            # Exit
```

#### Resetting Database

```bash
# Backup first
cp ~/.data-entry-app/data.db ~/.data-entry-app/data.db.backup

# Delete database (will be recreated on next run)
rm ~/.data-entry-app/data.db

# Restart backend to recreate
```

#### Seeding Test Data

Create a script to add test data:

```bash
# backend/scripts/seed.sh
#!/bin/bash

# Create a test schema
curl -X POST http://localhost:8080/api/schemas \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Task",
    "schema": "{\"type\":\"object\",\"properties\":{\"title\":{\"type\":\"string\"},\"completed\":{\"type\":\"boolean\"}},\"required\":[\"title\"]}"
  }'

# Create a test object
curl -X POST http://localhost:8080/api/objects \
  -H "Content-Type: application/json" \
  -d '{
    "schema_id": "SCHEMA_ID_FROM_ABOVE",
    "data": "{\"title\":\"Test Task\",\"completed\":false}"
  }'
```

## Building for Production

### Build Frontend

```bash
cd frontend
npm run build
```

Output: `frontend/dist/` directory

### Embed Frontend in Go Binary

The Go binary is configured to serve the frontend in production mode.

**Update `backend/main.go`** (future enhancement):

```go
import "embed"

//go:embed frontend/dist/*
var frontendFS embed.FS

// Serve frontend
app.Use("/", filesystem.New(filesystem.Config{
    Root: http.FS(frontendFS),
}))
```

### Build Backend

```bash
cd backend
go build -o data-entry-app
```

Output: `backend/data-entry-app` executable

### Cross-Platform Builds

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

### Running Production Build

```bash
./data-entry-app
```

Access at: http://localhost:8080

## Testing

### Backend Tests

```bash
cd backend
go test ./...
```

**Example Test**:

```go
// backend/db/schemas_test.go
package db_test

import (
    "testing"
    "data-entry-app/db"
    "data-entry-app/models"
)

func TestCreateSchema(t *testing.T) {
    // Setup test database
    // ...

    input := models.SchemaInput{
        Name: "Test",
        Schema: `{"type":"object"}`,
    }

    schema, err := db.CreateSchema(input)

    if err != nil {
        t.Fatalf("Expected no error, got %v", err)
    }

    if schema.Name != "Test" {
        t.Errorf("Expected name 'Test', got '%s'", schema.Name)
    }
}
```

### Frontend Tests

```bash
cd frontend
npm test
```

**Setup** (add to package.json):

```json
{
  "scripts": {
    "test": "vitest"
  },
  "devDependencies": {
    "vitest": "^1.0.0",
    "@testing-library/react": "^14.0.0",
    "@testing-library/jest-dom": "^6.0.0"
  }
}
```

**Example Test**:

```typescript
// frontend/src/components/SchemaList.test.tsx
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import SchemaList from './SchemaList';

test('renders schema list', () => {
  const queryClient = new QueryClient();

  render(
    <QueryClientProvider client={queryClient}>
      <SchemaList />
    </QueryClientProvider>
  );

  expect(screen.getByText(/schemas/i)).toBeInTheDocument();
});
```

## Debugging

### Backend Debugging

**Print Debugging**:
```go
log.Printf("Debug: schema = %+v\n", schema)
```

**Delve Debugger**:
```bash
# Install
go install github.com/go-delve/delve/cmd/dlv@latest

# Debug
dlv debug ./main.go
```

### Frontend Debugging

**Browser DevTools**:
- `console.log()` for quick debugging
- React DevTools extension
- Network tab for API calls

**VS Code Debugging**:

Create `.vscode/launch.json`:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "type": "chrome",
      "request": "launch",
      "name": "Launch Chrome",
      "url": "http://localhost:5173",
      "webRoot": "${workspaceFolder}/frontend/src"
    }
  ]
}
```

### API Debugging

**curl Examples**:

```bash
# List schemas
curl http://localhost:8080/api/schemas

# Create schema
curl -X POST http://localhost:8080/api/schemas \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","schema":"{}"}'

# With pretty printing
curl -s http://localhost:8080/api/schemas | python3 -m json.tool
```

**Postman/Insomnia**: Import API collection (future: create collection file)

## Code Style

### Backend (Go)

**Format code**:
```bash
go fmt ./...
```

**Linting**:
```bash
# Install golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run
golangci-lint run
```

**Style Guide**:
- Follow [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` for formatting
- Descriptive variable names
- Comment exported functions

### Frontend (TypeScript/React)

**Format code**:
```bash
npm run format
```

Add to `package.json`:
```json
{
  "scripts": {
    "format": "prettier --write \"src/**/*.{ts,tsx}\""
  },
  "devDependencies": {
    "prettier": "^3.0.0"
  }
}
```

**Linting**:
```bash
npm run lint
```

**Style Guide**:
- Use TypeScript strict mode
- Functional components with hooks
- Descriptive component and variable names
- Extract reusable logic into custom hooks

## Common Tasks

### Adding a New API Endpoint

1. **Define model** (`backend/models/`):
```go
type NewFeature struct {
    ID string `json:"id"`
    Name string `json:"name"`
}
```

2. **Add database functions** (`backend/db/`):
```go
func GetNewFeature(id string) (*models.NewFeature, error) {
    // Implementation
}
```

3. **Create handler** (`backend/handlers/`):
```go
func GetNewFeatureHandler(c *fiber.Ctx) error {
    id := c.Params("id")
    feature, err := db.GetNewFeature(id)
    // Handle error, return response
}
```

4. **Add route** (`backend/main.go`):
```go
api.Get("/new-feature/:id", handlers.GetNewFeatureHandler)
```

5. **Update API client** (`frontend/src/services/api.ts`):
```typescript
export const newFeatureAPI = {
  get: async (id: string) => {
    const response = await api.get(`/new-feature/${id}`);
    return response.data.data;
  },
};
```

6. **Create hook** (`frontend/src/hooks/useNewFeature.ts`):
```typescript
export const useNewFeature = (id: string) => {
  return useQuery({
    queryKey: ['new-feature', id],
    queryFn: () => newFeatureAPI.get(id),
  });
};
```

### Adding a New React Component

1. **Create component file** (`frontend/src/components/`):
```typescript
// NewComponent.tsx
import React from 'react';

interface NewComponentProps {
  title: string;
}

export default function NewComponent({ title }: NewComponentProps) {
  return <div>{title}</div>;
}
```

2. **Add styles** (`frontend/src/App.css`):
```css
.new-component {
  /* styles */
}
```

3. **Use in parent component**:
```typescript
import NewComponent from './components/NewComponent';

function App() {
  return <NewComponent title="Hello" />;
}
```

### Modifying JSON Schema

Schemas support custom extensions:

```json
{
  "type": "object",
  "properties": {
    "exercises": {
      "type": "array",
      "items": {
        "type": "string",
        "x-ref": "Exercise",
        "x-display-field": "name"
      },
      "x-ordered": false,
      "x-inline-form": true
    }
  }
}
```

**Custom Properties**:
- `x-ref`: Reference to another schema
- `x-display-field`: Field to show in dropdowns
- `x-ordered`: Whether array order matters
- `x-inline-form`: Show inline add/edit forms

## Troubleshooting

### Backend Won't Start

**Error**: `bind: address already in use`

**Solution**:
```bash
# Find process on port 8080
lsof -i :8080

# Kill it
kill -9 <PID>
```

**Error**: `cannot open database`

**Solution**:
```bash
# Check permissions
ls -la ~/.data-entry-app/

# Fix permissions
chmod 755 ~/.data-entry-app
chmod 644 ~/.data-entry-app/data.db
```

### Frontend Won't Start

**Error**: `Cannot find module`

**Solution**:
```bash
# Delete node_modules and reinstall
rm -rf node_modules
npm install
```

**Error**: `Port 5173 is already in use`

**Solution**:
```bash
# Use different port
npm run dev -- --port 5174
```

### CORS Errors

**Symptom**: API requests fail with CORS error

**Solution**: Ensure backend CORS is configured for frontend origin:

```go
// backend/main.go
app.Use(cors.New(cors.Config{
    AllowOrigins: "http://localhost:5173",
    AllowHeaders: "Origin, Content-Type, Accept",
}))
```

### Database Locked

**Symptom**: "database is locked" error

**Solution**:
```bash
# Close all connections
# Restart backend

# Or enable WAL mode
sqlite3 ~/.data-entry-app/data.db "PRAGMA journal_mode=WAL;"
```

## Performance Optimization

### Backend

1. **Add indexes** for frequently-queried fields:
```sql
CREATE INDEX idx_custom ON objects(json_extract(data, '$.field'));
```

2. **Enable connection pooling** (already enabled by default)

3. **Use prepared statements** (already implemented)

### Frontend

1. **Code splitting**:
```typescript
const SchemaList = React.lazy(() => import('./components/schemas/SchemaList'));
```

2. **Memoization**:
```typescript
const MemoizedComponent = React.memo(ExpensiveComponent);
```

3. **Virtualized lists** for large datasets:
```bash
npm install react-window
```

## Deployment

### Single Server Deployment

1. Build production binary (see above)
2. Copy to server
3. Run as systemd service (Linux):

```ini
# /etc/systemd/system/data-entry-app.service
[Unit]
Description=Data Entry Application
After=network.target

[Service]
Type=simple
User=appuser
WorkingDirectory=/opt/data-entry-app
ExecStart=/opt/data-entry-app/data-entry-app
Restart=always

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl enable data-entry-app
sudo systemctl start data-entry-app
```

### Docker Deployment (Future)

Create `Dockerfile`:

```dockerfile
# Multi-stage build
FROM golang:1.25 AS backend-builder
WORKDIR /app
COPY backend/ .
RUN go build -o data-entry-app

FROM node:18 AS frontend-builder
WORKDIR /app
COPY frontend/ .
RUN npm install && npm run build

FROM debian:bookworm-slim
COPY --from=backend-builder /app/data-entry-app /app/
COPY --from=frontend-builder /app/dist /app/frontend/dist
EXPOSE 8080
CMD ["/app/data-entry-app"]
```

## Contributing

### Pull Request Process

1. Create feature branch: `git checkout -b feature/my-feature`
2. Make changes
3. Write tests
4. Format code: `go fmt ./...` and `npm run format`
5. Commit: `git commit -m "Add my feature"`
6. Push: `git push origin feature/my-feature`
7. Create pull request

### Commit Message Guidelines

```
<type>: <subject>

<body>

<footer>
```

**Types**:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting
- `refactor`: Code restructuring
- `test`: Add tests
- `chore`: Maintenance

**Example**:
```
feat: add schema validation preview

- Show validation errors before saving
- Highlight invalid fields
- Add error summary

Closes #123
```

## Resources

### Documentation
- [Go Documentation](https://go.dev/doc/)
- [Fiber Documentation](https://docs.gofiber.io/)
- [React Documentation](https://react.dev/)
- [TypeScript Documentation](https://www.typescriptlang.org/docs/)
- [JSON Schema](https://json-schema.org/)

### Tools
- [SQLite Browser](https://sqlitebrowser.org/)
- [Postman](https://www.postman.com/)
- [VS Code](https://code.visualstudio.com/)
- [React DevTools](https://react.dev/learn/react-developer-tools)

## Getting Help

- Check documentation in `docs/` directory
- Review code examples in existing components
- Search GitHub issues (if using GitHub)
- Ask in team chat (if applicable)

## Next Steps

Now that you're set up:

1. Run the application in development mode
2. Explore the codebase
3. Read the architecture documentation
4. Try creating a schema and object via the API
5. Start implementing frontend components

Happy coding! 🚀
