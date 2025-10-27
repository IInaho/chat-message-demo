# Contributing Guidelines

Thank you for your interest in contributing to the MCP Server!

## Project Structure

The project follows a standard Go project layout:

```
mcp_server/
├── cmd/              # Application entry points
├── internal/         # Internal packages (not importable by other projects)
│   ├── server/       # Server implementation
│   ├── handlers/     # Request handlers
│   ├── tools/        # Tool definitions
│   └── utils/        # Utility functions
├── pkg/              # Public packages
├── config/           # Configuration files
├── docs/             # Documentation
└── scripts/          # Utility scripts
```

## Code Standards

- All code must pass `gofmt` formatting
- Use Go naming conventions
- Write comprehensive comments for exported functions/types
- Add error handling where appropriate
- Follow SOLID principles where possible

## Pull Request Process

1. Create a feature branch from the main branch
2. Make your changes
3. Add tests if applicable
4. Submit a pull request with a clear description