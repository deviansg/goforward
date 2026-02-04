# GoForward - Go REPL Desktop Application

**IMPORTANT**: This is a Vibe-Coded effort to see what Claude is capable of as well as a general learning exercise for me.

This is very much a work in progress and not production ready. Use at your own risk.

A REPL desktop application for Go, providing an interactive REPL environment with database queries, SSH remote execution, and framework integration.

## Features

### Core Functionality
- **Hybrid Execution Engine**: Attempts Yaegi interpreter first for fast execution, falls back to `go run` for full Go support
- **Context Persistence**: Maintains variables, imports, and connections between executions
- **Smart Output Display**: Automatically formats output with proper error handling and execution metrics

### Database Integration
- **Multiple Database Support**: PostgreSQL, MySQL, and SQLite
- **GORM Integration**: Use GORM models and queries directly
- **Connection Management**: Save and manage multiple database connections
- **Connection Status Monitoring**: Real-time connection health checks

### SSH Remote Execution
- **Remote Code Execution**: Execute Go code on remote servers via SSH
- **Password & Key Authentication**: Supports both password and private key authentication
- **Automatic Dependency Management**: Handles `go mod` operations on remote hosts

### Developer Experience
- **Monaco Editor**: VSCode-like editing experience with Go syntax highlighting
- **Keyboard Shortcuts**: Cmd+Enter (or Ctrl+Enter) to execute code
- **Execution History**: Track and review previous executions
- **Code Snippets**: Save and organize frequently used code snippets
- **Dark Theme**: Professional dark theme for comfortable coding

## Architecture

### Backend (Go)
- **Wails v2**: Desktop app framework providing native UI integration
- **Yaegi**: Go interpreter for fast REPL-like execution
- **GORM**: Database ORM supporting multiple drivers
- **golang.org/x/crypto/ssh**: SSH client for remote execution

### Frontend (Vue 3)
- **Monaco Editor**: VSCode's editor component
- **Pinia**: State management with persistence
- **Vite**: Fast build tooling
- **Splitpanes**: Resizable panel layout

## Project Structure

```
goforward/
├── internal/
│   ├── executor/          # Hybrid execution engine (Yaegi + go run)
│   │   ├── hybrid.go      # Main orchestrator
│   │   ├── yaegi.go       # Yaegi interpreter wrapper
│   │   ├── gorun.go       # go run fallback
│   │   ├── context.go     # Context persistence
│   │   └── types.go       # Shared types
│   ├── database/          # GORM database connections
│   │   ├── manager.go     # Connection pool manager
│   │   └── types.go       # Database types
│   ├── ssh/               # SSH remote execution
│   │   ├── client.go      # SSH client wrapper
│   │   └── executor.go    # Remote code executor
│   ├── storage/           # SQLite local storage
│   │   ├── storage.go     # Storage operations
│   │   └── models.go      # Data models
│   └── parser/            # Code analysis utilities
├── frontend/
│   └── src/
│       ├── components/
│       │   ├── editor/    # Monaco editor wrapper
│       │   ├── output/    # Result display components
│       │   └── connections/ # DB/SSH connection forms
│       ├── stores/        # Pinia state stores
│       │   ├── execution.js
│       │   └── connections.js
│       ├── App.vue        # Main application component
│       └── main.js        # Application entry point
├── app.go                 # Wails backend bindings
└── main.go                # Application entry point
```

## Getting Started

### Prerequisites
- Go 1.24 or higher
- Node.js 16 or higher
- Wails CLI v2

### Installation

1. Install Wails CLI:
```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

2. Clone and setup:
```bash
cd goforward
go mod download
cd frontend
npm install
cd ..
```

### Development

Start the development server:
```bash
wails dev
```

This will:
- Start the Vite development server on http://localhost:5173
- Start the Wails dev server
- Launch the desktop application
- Enable hot-reload for frontend changes

### Building

Build for production:
```bash
wails build
```

Output locations:
- **macOS**: `build/bin/goforward.app`
- **Windows**: `build/bin/goforward.exe`
- **Linux**: `build/bin/goforward`

## Usage

### Basic Code Execution

```go
fmt.Println("Hello, GoForward!")
```

Press `Cmd+Enter` (or `Ctrl+Enter`) to execute.

### Database Queries

1. Create a database connection in the Connections panel
2. Execute queries using the connected database:

```go
type User struct {
    ID   uint
    Name string
}

var users []User
db.Find(&users)
fmt.Printf("Found %d users\n", len(users))
```

### SSH Remote Execution

1. Create an SSH connection in the Connections panel
2. Your code will be uploaded and executed on the remote host
3. Output is streamed back to the Output panel

### Saving Snippets

- Write your code in the editor
- Click "Save Snippet" in the toolbar
- Add a name and tags for easy retrieval
- Access saved snippets from the Snippets panel

## Execution Strategy

GoForward uses a hybrid execution strategy for optimal performance:

1. **Yaegi Attempt**: First tries to execute using the Yaegi interpreter
   - Advantages: Fast, instant execution (no compilation)
   - Limitations: Some packages with CGO or complex reflection not supported

2. **go run Fallback**: If Yaegi fails, automatically falls back to `go run`
   - Advantages: Full Go language support
   - Limitations: Slower due to compilation step

The executor automatically detects which method to use based on:
- Import statements (e.g., CGO packages trigger go run)
- Previous execution failures
- User preferences

## Data Storage

Application data is stored in `~/.goforward/`:
- `goforward.db`: SQLite database containing snippets, history, and saved connections
- Execution context persists across sessions

## Configuration

Settings are persisted in browser localStorage:
- **Timeout**: Execution timeout (default: 30 seconds)
- **Theme**: Editor theme (default: vs-dark)
- **Auto-save**: Automatically save code on execution

## Known Limitations

1. **Yaegi Limitations**: Some Go features are not supported by Yaegi:
   - CGO dependencies
   - Complex reflection operations
   - Certain stdlib packages
   - Automatic fallback to `go run` handles these cases

2. **Context Persistence**: Variables and state persist within a session but may not serialize complex types between go run executions

3. **Remote Execution**: Requires Go toolchain installed on remote SSH host

## Security Considerations

- Database passwords stored locally (consider encryption for production use)
- SSH connections use standard authentication methods
- Code execution runs with user permissions
- Resource limits enforced (timeout, memory via OS)

## Contributing

This is a demonstration project implementing the plan from the design document.

## License

MIT License

## Acknowledgments

- Built with [Wails](https://wails.io/) - Go + Web desktop framework
- Code execution via [Yaegi](https://github.com/traefik/yaegi) - Go interpreter
- Editor powered by [Monaco](https://microsoft.github.io/monaco-editor/) - VSCode's editor
- UI components from [Vue 3](https://vuejs.org/)
