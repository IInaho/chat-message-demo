# API Documentation

## Calculator Tool

The calculator tool provides basic arithmetic operations.

### Operations

- **add**: Adds two numbers
- **subtract**: Subtracts the second number from the first
- **multiply**: Multiplies two numbers
- **divide**: Divides the first number by the second

### Request Format

```json
{
  "operation": "add|subtract|multiply|divide",
  "x": 10.5,
  "y": 5.2
}
```

### Response Format

The response is a text representation of the result with 2 decimal places.

Example: `"15.70"`

### Error Handling

- Division by zero returns an error message
- Invalid operation names return an error
- Missing required parameters return an error