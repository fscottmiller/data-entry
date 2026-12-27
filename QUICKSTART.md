# Quick Start Guide

## Get started

### 1. Start the Application

Install Go and Node.js as described in the [development guide](docs/DEVELOPMENT.md). From the repository root:

```bash
(cd frontend && npm ci)
scripts/start-dev.sh
```

### 2. Open Your Browser

Go to: **http://localhost:5173**

### 3. Create Your First Schema

Click **"+ New Schema"** and paste this example:

```json
{
  "type": "object",
  "properties": {
    "name": {
      "type": "string"
    },
    "completed": {
      "type": "boolean"
    }
  },
  "required": ["name"]
}
```

Name it: **Task**

### 4. Create Your First Object

1. Click **"Objects"** in the navigation
2. Click **"+ New Object"**
3. Select **"Task"** schema
4. Fill in the form
5. Click **"Save"**

Done! You've just created a custom data entry system! 🎉

---

## Common Commands

```bash
# Check status
scripts/status.sh

# Start servers
scripts/start-dev.sh

# Stop servers
scripts/stop-dev.sh

# Build for production
scripts/build.sh

# Reset database (stop the backend first)
scripts/reset-db.sh
```

---

## URLs

- **Application**: http://localhost:5173
- **API**: http://localhost:8080/api
- **Database**: `~/.data-entry-app/data.db`

---

## Example: Workout Tracker

### Schema

```json
{
  "type": "object",
  "properties": {
    "name": {
      "type": "string"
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
            "type": "string"
          },
          "reps": {
            "type": "integer",
            "minimum": 1
          },
          "weight": {
            "type": "number",
            "minimum": 0
          }
        }
      }
    }
  },
  "required": ["name", "date"]
}
```

### Result

You get a form that lets you:
- Enter workout name and date
- Add multiple sets inline
- Each set has exercise, reps, and weight
- Reorder sets with up/down buttons
- Save everything in one click

---

## Troubleshooting

### Port Already in Use

```bash
scripts/stop-dev.sh
scripts/start-dev.sh
```

### Database Issues

To reset the database, stop the backend first. The script prompts before making a backup and deleting the database.

```bash
scripts/stop-dev.sh
scripts/reset-db.sh
```

### Can't See Changes

Refresh your browser (Cmd/Ctrl + R)

---

## Next Steps

1. **Read the docs**: See [README.md](README.md)
2. **Explore the API**: See [docs/API.md](docs/API.md)
3. **Learn the architecture**: See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
4. **Create custom schemas**: Experiment with different data structures
5. **Build for production**: Run `scripts/build.sh`

---

## Tips

- Use `scripts/status.sh` to check if everything is running
- Database is stored in `~/.data-entry-app/data.db`
- Frontend hot-reloads automatically
- Backend requires restart after code changes
- JSON Schema validation happens automatically

---

## Getting Help

- Check [DEVELOPMENT.md](docs/DEVELOPMENT.md) for detailed docs
- Look at existing components for examples
- Search the codebase for patterns
- Read inline comments in the code

Happy building! 🛠️
