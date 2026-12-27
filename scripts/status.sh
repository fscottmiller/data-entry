#!/bin/bash

# Data Entry Application - Status Check Script

# Get the project root directory (parent of scripts directory)
PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$PROJECT_ROOT"

echo "📊 Data Entry Application Status"
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check backend
echo "Backend (port 8080):"
if lsof -i tcp:8080 -sTCP:LISTEN > /dev/null 2>&1; then
    BACKEND_PID=$(lsof -ti tcp:8080 -sTCP:LISTEN)
    echo -e "  ${GREEN}● Running${NC} (PID: $BACKEND_PID)"
    echo "  URL: http://localhost:8080"
else
    echo -e "  ${RED}● Stopped${NC}"
fi

echo ""

# Check frontend
echo "Frontend (port 5173):"
if lsof -i tcp:5173 -sTCP:LISTEN > /dev/null 2>&1; then
    FRONTEND_PID=$(lsof -ti tcp:5173 -sTCP:LISTEN)
    echo -e "  ${GREEN}● Running${NC} (PID: $FRONTEND_PID)"
    echo "  URL: http://localhost:5173"
else
    echo -e "  ${RED}● Stopped${NC}"
fi

echo ""

# Check database
DB_PATH="$HOME/.data-entry-app/data.db"
echo "Database:"
if [ -f "$DB_PATH" ]; then
    DB_SIZE=$(du -h "$DB_PATH" | cut -f1)
    echo -e "  ${GREEN}● Found${NC}"
    echo "  Path: $DB_PATH"
    echo "  Size: $DB_SIZE"

    # Count schemas and objects
    if command -v sqlite3 &> /dev/null; then
        SCHEMA_COUNT=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM schemas;" 2>/dev/null)
        OBJECT_COUNT=$(sqlite3 "$DB_PATH" "SELECT COUNT(*) FROM objects WHERE deleted_at IS NULL;" 2>/dev/null)
        echo "  Schemas: $SCHEMA_COUNT"
        echo "  Objects: $OBJECT_COUNT"
    fi
else
    echo -e "  ${YELLOW}● Not created yet${NC}"
    echo "  Will be created on first run"
fi

echo ""

# Show quick commands
echo "Quick Commands:"
echo "  Start:  scripts/start-dev.sh"
echo "  Stop:   scripts/stop-dev.sh"
echo "  Build:  scripts/build.sh"
echo "  Status: scripts/status.sh"
