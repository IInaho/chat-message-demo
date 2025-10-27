# MCP Server

A Model Context Protocol (MCP) server that provides various tools for AI assistants.

## Project Structure

```
mcp_server/
├── cmd/                  # Application entry points
│   └── server/           # Server command implementation
├── internal/             # Internal packages (not importable by other projects)
│   ├── server/           # Core server implementation
│   ├── handlers/         # Request handlers organized by domain
│   │   ├── calculator/   # Calculator-specific handlers
│   │   └── interfaces.go # Handler interface definitions
│   ├── tools/            # Tool definitions organized by domain
│   │   ├── calculator/   # Calculator-specific tools
│   │   └── interfaces.go # Tool interface definitions
│   └── utils/            # Utility functions and helpers
├── pkg/                  # Public packages available for import
│   └── types/            # Common types shared across packages
├── config/               # Configuration files and loading logic
├── docs/                 # Documentation files
├── scripts/              # Utility scripts for build, run, etc.
├── go.mod                # Go module definition
├── go.sum                # Go module checksums
└── main.go              # Application entry point
```

### Directory Purpose

- **cmd/**: Contains the main application entry points. Each subdirectory represents a different command-line application. This follows the standard Go project layout.
- **internal/**: Houses internal packages that are not meant to be imported by other projects. This ensures encapsulation and prevents external dependencies on internal implementation details.
- **pkg/**: Contains public packages that are intended to be imported by other projects. These packages should be stable and well-documented.
- **config/**: Manages application configuration using YAML files and Go structs for type safety.
- **docs/**: Contains documentation for the project including API specs and contributing guidelines.
- **scripts/**: Contains utility scripts for common development tasks.

## Architecture Patterns

### Separation of Concerns
- **Tools**: Define the interface and schema for available operations
- **Handlers**: Implement the business logic for processing requests
- **Server**: Orchestrates the connection between tools and handlers
- **Config**: Manages application settings and environment variables

### Interfaces
We use interfaces to:
- Decouple components and improve testability
- Define contracts between different parts of the system
- Enable easier mocking for unit tests

## Development Guidelines

### Adding New Tools
1. Define the tool schema in `internal/tools/[domain]/tool.go`
2. Implement the handler logic in `internal/handlers/[domain]/handler.go`
3. Register the tool in `internal/server/server.go`

### Error Handling
- Use the error wrapping pattern with `%w` verb for proper error propagation
- Create custom error types when additional context is needed
- Return MCP-compatible error results when handling tool requests

### Testing
- Write unit tests for business logic in handlers
- Use interfaces to enable easy mocking of dependencies
- Test tool schemas and handler responses