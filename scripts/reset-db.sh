#!/bin/bash

# Data Entry Application - Reset Database Script

# Get the project root directory (parent of scripts directory)
PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$PROJECT_ROOT"

echo "🗑️  Reset Database"
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

DB_PATH="$HOME/.data-entry-app/data.db"
BACKUP_PATH="$HOME/.data-entry-app/data.db.backup"

if [ ! -f "$DB_PATH" ]; then
    echo -e "${YELLOW}Database doesn't exist yet${NC}"
    exit 0
fi

echo -e "${RED}WARNING: This will delete all data!${NC}"
echo ""
echo "Database: $DB_PATH"
echo ""
read -p "Are you sure? (yes/no): " confirm

if [ "$confirm" != "yes" ]; then
    echo "Cancelled"
    exit 0
fi

# Create backup
echo ""
echo -e "${YELLOW}Creating backup...${NC}"
cp "$DB_PATH" "$BACKUP_PATH"
echo "Backup created at: $BACKUP_PATH"

# Delete database
echo ""
echo -e "${RED}Deleting database...${NC}"
rm "$DB_PATH"

echo ""
echo -e "${GREEN}✓ Database reset complete${NC}"
echo ""
echo "The database will be recreated when you next start the application."
echo ""
echo "To restore from backup:"
echo "  cp $BACKUP_PATH $DB_PATH"
