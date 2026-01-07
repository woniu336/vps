# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

VPS管理系统 (VPS Management System) - A Go-based web application for managing VPS instances with expiration tracking and Telegram notifications. This is a **Chinese-language project** where all user-facing text, documentation, and UI are in Chinese.

## Development Commands

### Build and Run
```bash
# Build the executable
go build -o vps-manager.exe

# Run the application
./vps-manager.exe

# Or build and run in one step
go run main.go
```

The server starts at `http://localhost:8080` and stores data in `~/.vps-manager/`.

### Testing
There are currently **no test files** in the project. If you add tests, use standard Go testing:
```bash
go test ./...
```

## Architecture Overview

This is a **layered monolithic architecture** with embedded frontend. All layers are in a single binary with no external dependencies beyond the Go standard library.

### Layer Structure

```
┌─────────────────────────────────────────┐
│  main.go (Entry Point + Embedded UI)   │
│  - HTTP server setup (net/http)        │
│  - Route registration                  │
│  - Embedded HTML/CSS/JS (600+ lines)   │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         handler/ (HTTP Layer)           │
│  - API request/response handling       │
│  - JSON serialization                  │
│  - Standard response format            │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│       service/ (Business Logic)         │
│  - vps_service.go: CRUD + reminders    │
│  - notification_service.go: Telegram   │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│        storage/ (Data Layer)            │
│  - JSON file storage with RWMutex      │
│  - Thread-safe CRUD operations         │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│          models/ (Data)                 │
│  - VPS, NotificationConfig structs     │
└─────────────────────────────────────────┘
```

### Key Architectural Patterns

**1. Embedded Frontend**
- The entire web UI (HTML/CSS/JS) is embedded as a string constant in `main.go`
- Changes to frontend require editing the large string literal in `main.go:serveIndex()`
- Frontend is vanilla JavaScript with no build process

**2. JSON File Storage**
- No database - all data stored in JSON files at `~/.vps-manager/`
- `vps.json` - VPS list
- `config.json` - Telegram notification settings
- Thread-safe with `sync.RWMutex` in `storage/storage.go`

**3. Two Expiration Models**
- **Fixed Date Mode**: `expireDate` field (e.g., "2025-12-31")
- **Monthly Recurring Mode**: `monthlyExpireDay` field (e.g., 15 for the 15th of each month)
- Logic in `service/vps_service.go:calculateExpireDate()` determines next expiration

**4. Reminder System**
- Color-coded UI: Red (≤3 days), Yellow (≤7 days), Gray (>7 days)
- Reminder check logic in `service/vps_service.go:CheckReminders()`
- Telegram notifications via `service/notification_service.go`

### Data Flow Example: Creating a VPS

1. User submits form → Frontend sends `POST /api/vps/create`
2. `handler.CreateVPS()` validates JSON and calls `vpsService.CreateVPS()`
3. `vpsService.CreateVPS()` generates ID (`vps_<timestamp>`) and validates business rules
4. `storage.CreateVPS()` acquires lock, loads JSON, appends VPS, saves JSON
5. Response bubbles back up with standard format: `{"code": 200, "message": "success", "data": {...}}`

## Important Implementation Details

### When Modifying Expiration Logic
The expiration date calculation in `service/vps_service.go:calculateExpireDate()` handles edge cases:
- Monthly mode: If current date > monthly day, returns next month's date
- Must handle months with different day counts (Feb, 30/31-day months)

### When Adding New API Endpoints
Follow the existing pattern:
1. Add route in `main.go:main()`
2. Create handler method in `handler/handler.go`
3. Add service method in `service/vps_service.go` or `notification_service.go`
4. Update storage if needed in `storage/storage.go`
5. Use standard response format via `handler.sendJSON()`

### When Modifying the Frontend
The entire frontend lives in `main.go:serveIndex()` as a raw string literal. To modify:
1. Locate the `const htmlContent = ` block (starts around line 60)
2. Edit HTML/CSS/JavaScript directly in the string
3. Rebuild: `go build -o vps-manager.exe`
4. **Note**: No hot-reload - must restart server to see changes

### Thread Safety
All storage operations use `sync.RWMutex`:
- Read operations: `s.mu.RLock()` / `s.mu.RUnlock()`
- Write operations: `s.mu.Lock()` / `s.mu.Unlock()`
- This pattern must be maintained when adding new storage methods

## Module and Package Structure

Module name: `vps-manager` (defined in `go.mod`)

Import paths when adding new files:
```go
import (
    "vps-manager/handler"
    "vps-manager/models"
    "vps-manager/service"
    "vps-manager/storage"
)
```

## API Response Format

All API responses use this standard structure (defined in `handler/handler.go`):
```go
type Response struct {
    Code    int         `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}
```

Use `handler.sendJSON()` and `handler.sendError()` helpers to maintain consistency.

## Telegram Integration

Telegram notifications use the Bot API via standard HTTP requests:
- Configuration stored in `~/.vps-manager/config.json`
- Send logic in `service/notification_service.go:SendTelegramMessage()`
- Message format includes VPS name, days left, cost, and URL
- Test endpoint: `POST /api/config/test-telegram`

## Language and Localization

**All user-facing content is in Chinese.** When adding features:
- Use Chinese for log messages, error messages, and API responses
- Variable/function names are in English (Go convention)
- Comments can be in Chinese or English
- Follow existing language patterns in the codebase
