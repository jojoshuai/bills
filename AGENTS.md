# AGENTS.md - Bills Project Guidelines

This file provides guidelines for agentic coding agents operating in this repository.

## Build Commands

### Backend (Go)

```bash
# Run development server
cd backend && go run main.go

# Build binary (CGO required for SQLite)
cd backend && go build -o bills main.go

# Download dependencies
cd backend && go mod tidy

# Run tests (when tests exist)
cd backend && go test -v ./internal/...
```

### Frontend (React + TypeScript)

```bash
# Install dependencies
cd frontend && npm install

# Run development server
cd frontend && npm run dev

# Build for production
cd frontend && npm run build

# Type check only
cd frontend && npx tsc --noEmit
```

### Full Project Build

```bash
# Build both frontend and backend
cd scripts && ./build.sh
```

## Code Style Guidelines

### Go (Backend)

**Imports:** stdlib → external → internal, no unused imports

```go
import (
    "fmt"
    "github.com/gin-gonic/gin"
    "bills/internal/config"
)
```

**Naming:** `PascalCase` for exported, `camelCase` for private, `Snake_case` files

**Error Handling:** Return errors as values, wrap with `fmt.Errorf("context: %w", err)`

**Types:** JSON tags `` `json:"field_name"` ``, GORM tags for DB, unique index names per table

### TypeScript/React (Frontend)

**Imports:** React → external → internal (relative paths)

```tsx
import { useState } from 'react'
import axios from 'axios'
import { fetchBills } from '../api'
```

**Naming:** `PascalCase` components/types, `camelCase` functions/variables, props: `ComponentNameProps`

**Component Style:** Functional components with hooks, `useMemo/useCallback` for expensive ops, early `null` returns

**TypeScript:** No `any`, export types from `src/types/index.ts`, add `VITE_*` to `src/vite-env.d.ts`

**CSS (Tailwind):** Order: layout → sizing → colors → typography

## Project Structure

```
bills/
├── backend/
│   ├── internal/
│   │   ├── config/         # Configuration
│   │   ├── database/       # DB connection + models
│   │   ├── handlers/       # HTTP handlers
│   │   ├── repository/     # Data access
│   │   └── seed/           # Demo data generation
│   ├── main.go
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── api/           # API calls
│   │   ├── components/    # React components
│   │   ├── hooks/         # Custom hooks
│   │   ├── types/         # TypeScript definitions
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── vite.config.ts     # Proxy: /api → http://localhost:8080
│   ├── .env              # VITE_API_URL=/api
│   └── package.json
└── scripts/build.sh
```

## Key Conventions

1. **Single Responsibility**: Each file/module has one clear purpose
2. **No Magic Strings**: Extract constants for repeated values
3. **Consistent APIs**: Follow existing patterns
4. **Type Safety**: Always define types, avoid `any`
5. **Compact Layout**: Use grid layout (`grid-cols-2`) for cards, minimal padding

## API Response Format

```json
{
  "electricity": {
    "current": { "usage_kwh": 240, "cost_yuan": 132.5, "balance_yuan": -15.2 },
    "history": [{"month": "2025-02", "usage_kwh": 230, "cost_yuan": 127}]
  },
  "water": {...},
  "gas": {...},
  "communications": {"mobile": {...}, "internet": {...}}
}
```

**Endpoint:** `GET /api/bills`

## Environment Variables

| Variable | Backend | Frontend |
|----------|---------|----------|
| `SERVER_PORT` | 8080 | - |
| `DATABASE_PATH` | bills.db | - |
| `VITE_API_URL` | - | /api |

## Development Workflow

```bash
# Terminal 1: Backend
cd backend && go run main.go

# Terminal 2: Frontend (uses Vite proxy)
cd frontend && npm run dev

# Access: http://localhost:5173
# API: http://localhost:5173/api/bills (proxies to backend)
```

## Common Issues

1. **CGO required for SQLite**: Don't use `CGO_ENABLED=0`
2. **Vite proxy**: Frontend requests `/api`, backend serves `:8080`
3. **GORM unique indexes**: Use different names per table (e.g., `idx_electricity_month`)
4. **Browser cache**: Force refresh (Cmd+Shift+R) after config changes

## Testing

- Backend: `*_test.go` files, run with `go test`
- Frontend: `*.test.tsx` or `*.spec.ts` files
