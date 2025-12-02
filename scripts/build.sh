#!/bin/bash

# Data Entry Application - Build Script

# Get the project root directory (parent of scripts directory)
PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$PROJECT_ROOT"

echo "🔨 Building Data Entry Application for Production..."
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Build frontend
echo -e "${BLUE}Building frontend...${NC}"
cd frontend
npm run build
if [ $? -ne 0 ]; then
    echo -e "${RED}✗ Frontend build failed${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Frontend built successfully${NC}"
cd ..

# Build backend
echo ""
echo -e "${BLUE}Building backend...${NC}"
cd backend
go build -o data-entry-app
if [ $? -ne 0 ]; then
    echo -e "${RED}✗ Backend build failed${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Backend built successfully${NC}"
cd ..

echo ""
echo -e "${GREEN}✓ Build complete!${NC}"
echo ""
echo "Executable created at: backend/data-entry-app"
echo ""
echo "To run the production build:"
echo "  cd backend"
echo "  ./data-entry-app"
echo ""
echo "Then access at: http://localhost:8080"
