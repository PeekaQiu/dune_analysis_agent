# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

AIWorkHelper is a Go-based AI-powered work assistant application that integrates LangChain for intelligent chat routing and multi-functional business logic handling. The application provides both HTTP REST APIs and WebSocket real-time communication for managing todos, approvals, departments, and AI-powered conversations.

### Key Technologies
- **Language**: Go 1.24.6
- **Web Framework**: Gin (HTTP) + Gorilla WebSocket
- **Database**: MongoDB (primary data store), Redis (caching)
- **AI/LLM**: LangChain Go (`github.com/tmc/langchaingo`) with Aliyun DashScope
- **Authentication**: JWT tokens
- **Logging**: Distributed trace logging (tlog)

## Build and Run Commands

### Development
```bash
# Run the application (defaults to HTTP API + WebSocket server)
go run main.go

# Specify config file and mode
go run main.go -f ./etc/api.yaml -m api

# Run tests
go test ./... -v

# Run specific package tests
go test ./internal/logic/chatinternal -v
go test ./pkg/langchain/router -v
```

### Build for Production
```bash
# Linux build
make build-test          # Build for test environment
make build-prod          # Build for production environment

# Windows environment
make build-test-win
make build-prod-win
```

### Deployment
```bash
# Full release pipeline (build + tag + publish + redeploy)
make release-test        # Test environment
make release-prod        # Production environment
```

## Architecture Overview

### Application Structure
The codebase follows a clean architecture pattern with clear separation of concerns:

```
AIWorkHelper/
├── internal/           # Private application code
│   ├── config/        # Configuration structures
│   ├── handler/       # HTTP handlers (api/) and WebSocket handlers (ws/)
│   ├── logic/         # Business logic layer
│   │   └── chatinternal/  # Chat-specific internal logic
│   │       └── toolx/     # AI tools (approval, todo, knowledge base)
│   ├── model/         # MongoDB models and data access layer
│   ├── domain/        # Domain objects and DTOs
│   ├── svc/           # Service context (dependency injection container)
│   └── middleware/    # HTTP middleware (JWT, logging)
├── pkg/               # Public/reusable packages
│   ├── langchain/     # LangChain extensions
│   │   ├── router/    # Smart routing system for AI handlers
│   │   └── memoryx/   # Multi-session memory management
│   ├── token/         # JWT token utilities
│   └── [other utils]  # Various utility packages
├── etc/               # Configuration files (api.yaml)
└── main.go           # Application entry point
```

### Core Application Flow

1. **Main Entry** (`main.go`): Starts two goroutines:
   - HTTP API server (Gin) on port 8888
   - WebSocket server on port 9000

2. **Service Context** (`internal/svc`): Centralized dependency injection container that initializes:
   - MongoDB connections
   - LLM client (Aliyun DashScope)
   - Model instances (User, Todo, Approval, etc.)
   - Callback handlers for LangChain

3. **Handler Layer** (`internal/handler`):
   - **API handlers**: REST endpoints for CRUD operations
   - **WebSocket handler**: Real-time chat communication with connection management

4. **Logic Layer** (`internal/logic`):
   - Contains business logic for each domain (User, Todo, Approval, Chat, Department)
   - Chat logic uses intelligent routing to dispatch requests to specialized handlers

### AI Chat System Architecture

The AI chat system is the most complex part of the application:

**Smart Router Pattern** (`pkg/langchain/router`):
- Uses LLM to analyze user input and select the appropriate handler
- Handlers are registered with names and descriptions
- Router maintains conversation memory across sessions
- Falls back to default handler when no specific handler matches

**Handler System** (`internal/logic/chatinternal`):
- **TodoHandle**: Manages todo items (add, find, update)
- **ApprovalHandle**: Handles approval workflows
- **Knowledge**: Knowledge base retrieval and updates (PDF processing)
- **DefaultHandler**: Fallback for general conversations

**Memory Management** (`pkg/langchain/memoryx`):
- Multi-session memory support (Memoryx wrapper)
- Summary buffer for context window management
- Session-isolated conversation history (keyed by user ID)

**Tools System** (`internal/logic/chatinternal/toolx`):
- Each handler exposes tools as LangChain agents
- Tools interact with MongoDB models for data persistence
- Examples: `todoadd.go`, `todofind.go`, `approvaladd.go`, `approvalfind.go`

### WebSocket Communication Flow

1. Client connects to `/ws` with JWT token in header
2. Server validates token and upgrades HTTP connection to WebSocket
3. Connection mapped bidirectionally: `uidToConn` and `ConnToUid`
4. Messages routed based on `ChatType`:
   - `ChatType=1`: Group chat (broadcast to all users)
   - `ChatType=2`: Private chat (direct to specific user)
5. Connection managed with mutex for concurrent safety

### Data Models

All models in `internal/model/` follow MongoDB conventions:
- Collection name constants (e.g., `CollectionUser`, `CollectionTodo`)
- CRUD methods (Insert, Find, Update, Delete)
- Type definitions with BSON tags
- Soft delete pattern (`DelState` field)

## Configuration

Configuration is loaded from `etc/api.yaml` using Viper. Key sections:
- `Mongo`: Database connection settings
- `Jwt`: Token secret and expiration
- `Langchain`: LLM API URL and key
- `Upload`: File upload paths
- `Ws`: WebSocket server address
- `Tlog`: Distributed tracing log configuration

## Testing Approach

Tests are located alongside implementation files with `_test.go` suffix:
- Unit tests for individual packages (e.g., `router_test.go`)
- Integration tests in logic layer (e.g., `approvalhandle_test.go`)
- Test utilities in `chatinternal/cahtinternal_test.go`

When writing tests:
- Use standard `testing` package
- Mock external dependencies (MongoDB, LLM)
- Test both success and error paths
- Verify concurrent behavior for WebSocket handlers

## LangChain Integration Details

The application extensively uses LangChain for AI capabilities:

1. **Chain Execution**: All AI handlers implement `chains.Chain` interface
2. **Callbacks**: Custom callbacks in service context for monitoring LLM calls
3. **Prompt Templates**: Handler-specific prompts define tool selection criteria
4. **Output Parsing**: Structured output parser for JSON responses
5. **Memory Context**: Conversation history injected into LLM prompts

Common LangChain context keys (defined in `pkg/langchain`):
- `Input`: User input message
- `OutPut`: LLM response
- `ChatId`: Session identifier (user ID)

## Common Development Workflows

### Adding a New AI Handler

1. Create handler struct in `internal/logic/chatinternal/` implementing `router.Handler`
2. Define tools in `internal/logic/chatinternal/toolx/`
3. Register handler in `NewChat()` function in `internal/logic/chat.go`
4. Handler must implement: `Name()`, `Description()`, `Chains()`

### Adding a New API Endpoint

1. Define domain types in `internal/domain/`
2. Create model in `internal/model/` with MongoDB collection methods
3. Implement business logic in `internal/logic/`
4. Create handler in `internal/handler/api/`
5. Register handler in `initHandler()` in `internal/handler/api/router.go`

### File Upload Handling

Files are uploaded via `/upload` endpoint and:
1. Saved to `upload/` directory
2. File metadata written to chat memory (see `chat.File()` method)
3. AI can reference uploaded files in subsequent conversations
4. PDF files processed via `toolx/pdfprocessor.go` for knowledge base

## Important Context Values

When working with the codebase, note these context key patterns:
- `token.Identify`: User ID extracted from JWT
- `token.Authorization`: JWT token string
- `langchain.ChatId`: Session ID for memory isolation
- Distributed trace ID managed by tlog automatically@