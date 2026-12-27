#!/bin/bash

# Data Entry Application - Development Stop Script

# Get the project root directory (parent of scripts directory)
PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$PROJECT_ROOT"

echo "🛑 Stopping Data Entry Application..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m' # No Color

# Stop backend (port 8080)
BACKEND_PIDS=$(lsof -ti tcp:8080 -sTCP:LISTEN)
if [ -n "$BACKEND_PIDS" ]; then
    echo -e "${RED}Stopping backend...${NC}"
    kill $BACKEND_PIDS 2>/dev/null
    echo "Backend stopped (PIDs: $BACKEND_PIDS)"
else
    echo "Backend not running"
fi

# Stop frontend (port 5173)
FRONTEND_PIDS=$(lsof -ti tcp:5173 -sTCP:LISTEN)
if [ -n "$FRONTEND_PIDS" ]; then
    echo -e "${RED}Stopping frontend...${NC}"
    kill $FRONTEND_PIDS 2>/dev/null
    echo "Frontend stopped (PIDs: $FRONTEND_PIDS)"
else
    echo "Frontend not running"
fi

echo ""
echo -e "${GREEN}✓ All servers stopped${NC}"
