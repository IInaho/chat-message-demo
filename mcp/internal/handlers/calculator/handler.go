package calculator

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/your-org/mcp_server/internal/handlers"
)

// calculatorHandler implements the CalculatorHandler interface
type calculatorHandler struct{}

// NewCalculatorHandler creates a new calculator handler
func NewCalculatorHandler() handlers.Handler {
	return &calculatorHandler{}
}

// Handle processes the calculator tool request
func (h *calculatorHandler) Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	op, err := request.RequireString("operation")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	x, err := request.RequireFloat("x")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	y, err := request.RequireFloat("y")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var result float64
	switch op {
	case "add":
		result = h.Add(x, y)
	case "subtract":
		result = h.Subtract(x, y)
	case "multiply":
		result = h.Multiply(x, y)
	case "divide":
		resultVal, err := h.Divide(x, y)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		result = resultVal
	default:
		return mcp.NewToolResultError(fmt.Sprintf("unsupported operation: %s", op)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("%.2f", result)), nil
}

// Add performs addition
func (h *calculatorHandler) Add(x, y float64) float64 {
	return x + y
}

// Subtract performs subtraction
func (h *calculatorHandler) Subtract(x, y float64) float64 {
	return x - y
}

// Multiply performs multiplication
func (h *calculatorHandler) Multiply(x, y float64) float64 {
	return x * y
}

// Divide performs division
func (h *calculatorHandler) Divide(x, y float64) (float64, error) {
	if y == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return x / y, nil
}

// Name returns the handler name
func (h *calculatorHandler) Name() string {
	return "calculator"
}
