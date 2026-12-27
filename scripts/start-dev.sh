#!/bin/bash

# Data Entry Application - Development Start Script

# Get the project root directory (parent of scripts directory)
PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$PROJECT_ROOT"

echo "🚀 Starting Data Entry Application (Development Mode)"
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Check if backend is already running
if lsof -i tcp:8080 -sTCP:LISTEN > /dev/null 2>&1; then
    echo "⚠️  Backend already running on port 8080"
else
    echo -e "${BLUE}Starting backend...${NC}"
    cd backend
    go run main.go &
    BACKEND_PID=$!
    echo "Backend PID: $BACKEND_PID"
    cd "$PROJECT_ROOT"
fi

# Wait a moment for backend to start
sleep 2

# Check if frontend is already running
if lsof -i tcp:5173 -sTCP:LISTEN > /dev/null 2>&1; then
    echo "⚠️  Frontend already running on port 5173"
else
    echo -e "${BLUE}Starting frontend...${NC}"
    cd frontend
    npm run dev &
    FRONTEND_PID=$!
    echo "Frontend PID: $FRONTEND_PID"
    cd "$PROJECT_ROOT"
fi

echo ""
echo -e "${GREEN}✓ Application started!${NC}"
echo ""
echo "Access the application at:"
echo "  Frontend: http://localhost:5173"
echo "  Backend API: http://localhost:8080/api"
echo ""
echo "To stop the servers, run: scripts/stop-dev.sh"
echo "Or press Ctrl+C and then run: scripts/stop-dev.sh"
