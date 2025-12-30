# TaskBoard — Real-time Kanban Board Engine (Go)

![Go](https://img.shields.io/badge/go-%3E%3D1.21-blue)
![SSE](https://img.shields.io/badge/realtime-SSE-green)
![Tailwind](https://img.shields.io/badge/ui-tailwind--css-06B6D4)
![Single File](https://img.shields.io/badge/architecture-single--file-purple)
![HTTP API](https://img.shields.io/badge/api-net%2Fhttp-lightgrey)
![Concurrency](https://img.shields.io/badge/sync-mutex--safe-orange)
![Render](https://img.shields.io/badge/render-deployed-red)

**Go · SSE · Tailwind · Single File · HTTP API · Concurrency**

TaskBoard is a real-time Kanban board written in Go, demonstrating modern backend patterns:
Server-Sent Events (SSE), thread-safe state management, RESTful API design, and embedded HTML templates with Tailwind CSS.

This project is designed as:

- a hands-on reference for building real-time Go applications
- a single-file portfolio project for technical interviews
- a foundation for collaborative task management systems

---

## ⚠️ Disclaimer

TaskBoard is a single-node, in-memory application contained in a single Go file.

It is not production-ready out of the box and intentionally avoids external dependencies  
(databases, Redis, WebSocket libraries) to keep the core concepts explicit and readable.

---

## Features

### Real-time Synchronization

#### Server-Sent Events (SSE)

- Native HTTP-based push notifications
- Automatic reconnection handling on client side
- Broadcast pattern for multi-client updates
- Zero external dependencies (no WebSocket libraries)

#### Client Management

- Thread-safe client subscription registry
- Buffered channels to prevent blocking
- Automatic cleanup on disconnect
- Connection status indicator in UI

---

## Task Management

### Kanban Workflow

Tasks follow a three-column workflow:

```
┌─────────────┐   ┌─────────────┐   ┌─────────────┐
│   To Do     │──▶│ In Progress │──▶│ Completed   │
│   (todo)    │◀──│ (progress)  │◀──│   (done)    │
└─────────────┘   └─────────────┘   └─────────────┘
```

### Task Properties

| Property    | Type      | Description |
|------------|-----------|-------------|
| id | string | Unique identifier (nanosecond timestamp) |
| title | string | Task description |
| status | string | Current column (todo, progress, done) |
| priority | string | Priority level (low, medium, high) |
| color | string | Visual color theme |
| created_at | time.Time | Creation timestamp |

### Priority System

- Visual indicators (🔴 High, 🟡 Medium, 🟢 Low)
- Left border color coding
- Priority badge on each card
- Selectable on task creation

---

## Thread-Safe Storage

### In-Memory Store

- sync.RWMutex for concurrent access
- Read locks for queries
- Write locks for mutations
- Map-based O(1) task lookup

```go
type Store struct {
    sync.RWMutex
    tasks   map[string]*Task
    clients map[chan string]bool
}
```

### Concurrency Patterns

- Reader-writer locks for optimal throughput
- Deferred unlocks for panic safety
- Non-blocking channel sends with select
- Context-aware SSE handlers

---

## HTTP API

- Built using Go standard library (net/http)
- RESTful design principles
- JSON request/response handling
- Server-side input validation

### Endpoints

| Method | Path | Description |
|------|------|-------------|
| GET | / | Web UI (embedded HTML template) |
| GET | /api/tasks | List all tasks |
| POST | /api/tasks | Create a new task |
| POST | /api/tasks/move | Change task status |
| POST | /api/tasks/update | Update task title/priority |
| POST | /api/tasks/delete | Delete a task |
| GET | /events | SSE event stream |

---

## User Interface

### Tailwind CSS Integration

- CDN-based Tailwind CSS (no build step)
- Glassmorphism design with backdrop blur
- Gradient backgrounds and borders
- Smooth hover and drag animations

### Interactive Features

- Drag & Drop: Move tasks between columns
- Double Click: Delete task with confirmation
- Click Title: Open edit modal
- Keyboard Shortcuts: Escape to close, Ctrl+Enter to save

### Responsive Design

- Mobile-first grid layout
- Adaptive column stacking
- Touch-friendly drag targets
- Scrollable task lists

---

## Architecture

### Single-File Structure

```
main.go
├── Models
│   ├── Task struct
│   └── Store struct
├── SSE Layer
│   ├── broadcast()
│   ├── subscribe()
│   └── unsubscribe()
├── HTTP Handlers
│   ├── handleIndex()
│   ├── handleTasks()
│   ├── handleMove()
│   ├── handleUpdate()
│   ├── handleDelete()
│   └── handleSSE()
├── Helpers
│   ├── getRandomColor()
│   └── generateID()
└── Template
    └── Embedded HTML/CSS/JS
```

---

## Data Flow

```
┌────────────┐   HTTP POST   ┌────────────┐
│   Client   │ ───────────▶ │   Server   │
│ (Browser)  │               │    (Go)    │
└────────────┘               └────────────┘
        ▲                          │
        │        SSE Push          │
        └──────────────────────────┘
            "data: update\n\n"
```

---

## Installation & Running

### 1. Clone or create the file

```bash
git clone https://github.com/smart-developer1791/go-task-sync-engine
cd go-task-sync-engine
```

### 2. Run the server

```bash
go run .
```

### 3. Open in browser

```
http://localhost:8080
```

### 4. Test real-time sync

Open multiple browser tabs to observe synchronized updates.

---

## API Usage Examples

### Create a task

```bash
curl -X POST http://localhost:8080/api/tasks   -H "Content-Type: application/json"   -d '{ "title": "Implement user authentication", "priority": "high" }'
```

Example response:

```json
{
  "id": "1735123456789012345",
  "title": "Implement user authentication",
  "status": "todo",
  "priority": "high",
  "color": "violet",
  "created_at": "2025-01-15T10:30:00Z"
}
```

### List all tasks

```bash
curl http://localhost:8080/api/tasks
```

Example response:

```json
[
  {
    "id": "1",
    "title": "Learn Go fundamentals",
    "status": "done",
    "priority": "high",
    "color": "emerald",
    "created_at": "2025-01-13T10:00:00Z"
  },
  {
    "id": "2",
    "title": "Build REST API",
    "status": "progress",
    "priority": "high",
    "color": "blue",
    "created_at": "2025-01-14T10:00:00Z"
  }
]
```

### Move task to different column

```bash
curl -X POST http://localhost:8080/api/tasks/move   -H "Content-Type: application/json"   -d '{ "id": "1735123456789012345", "status": "progress" }'
```

### Update task details

```bash
curl -X POST http://localhost:8080/api/tasks/update   -H "Content-Type: application/json"   -d '{ "id": "1735123456789012345", "title": "Implement OAuth2 authentication", "priority": "medium" }'
```

### Delete a task

```bash
curl -X POST http://localhost:8080/api/tasks/delete   -H "Content-Type: application/json"   -d '{ "id": "1735123456789012345" }'
```

---

## SSE Event Stream

### Connect to event stream

```bash
curl -N http://localhost:8080/events
```

Example output:

```
data: connected

data: update

data: update
```

---

## JavaScript Client Example

```javascript
const eventSource = new EventSource('/events');

eventSource.onmessage = (event) => {
  if (event.data === 'update') {
    fetchAndRenderTasks();
  }
};

eventSource.onerror = () => {
  // Automatic reconnection after 3 seconds
  setTimeout(connectSSE, 3000);
};
```

---

## Design Principles

- Single-file simplicity over multi-package complexity
- Standard library only for core functionality
- Embedded UI for zero-configuration deployment
- Real-time by default using native SSE
- Thread-safe state with explicit locking
- Graceful degradation on connection loss

The code prioritizes readability and self-containment over enterprise patterns.

---

## Production Considerations

To adapt TaskBoard for production use:

- Replace in-memory store with PostgreSQL / MongoDB
- Add persistent SSE with Redis Pub/Sub
- Implement user authentication (JWT / OAuth2)
- Add task ownership and permissions
- Enable HTTPS with TLS certificates
- Add request rate limiting
- Implement task due dates and notifications
- Add file attachments support
- Deploy behind reverse proxy (nginx / Caddy)
- Add structured logging (Zap / Zerolog)
- Implement health check endpoint
- Add OpenTelemetry tracing

---

## Technology Stack

| Layer | Technology |
|-----|-----------|
| Backend | Go 1.21+ (standard library) |
| Real-time | Server-Sent Events (SSE) |
| Frontend | HTML5 + Tailwind CSS (CDN) |
| State | In-memory with sync.RWMutex |
| Templating | html/template (embedded) |
| API Format | JSON (encoding/json) |

---

## Purpose

TaskBoard exists as:

- a real-time Go application reference
- a single-file deployment example
- a SSE implementation blueprint
- a portfolio-grade full-stack project
- an interview discussion artifact

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
