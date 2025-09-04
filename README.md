# tcon - Timestamp Conversion Utility

A fast and flexible command-line utility for converting between timestamps, epoch times, and natural language dates.

## Features

- **Multiple Input Formats**: Timestamps, epoch seconds/nanoseconds, natural language
- **Flexible Output**: Convert to epoch seconds or nanoseconds
- **Natural Language Support**: Parse expressions like "7 days ago", "tomorrow at 3pm"
- **Current Time**: Get current time with no arguments
- **Timezone Aware**: Consistent local timezone handling
- **Fast & Lightweight**: Single binary with no dependencies

## Installation

```bash
git clone https://github.com/gotascii/tcon.git
cd tcon
go build
```

Or install directly:

```bash
go install github.com/gotascii/tcon@latest
```

## Usage

### Current Time

```bash
tcon                # Current time in epoch seconds
tcon ns             # Current time in epoch nanoseconds
```

### Timestamp to Epoch

```bash
tcon "2025-08-31 12:34:56"      # → 1756668896
tcon "2025-08-31 12:34:56" ns   # → 1756668896000000000
```

### Epoch to Timestamp

```bash
tcon 1756668896                 # → 2025-08-31 12:34:56
tcon 1756668896000000000 ns     # → 2025-08-31 12:34:56
```

### Natural Language

```bash
tcon "7 days ago"               # → 1756405948
tcon "tomorrow at 3pm"          # → 1757109600
tcon "next Friday"              # → 1757185200
tcon "in 2 hours" ns            # → 1757017957000000000
```

## Natural Language Support

tcon supports a wide variety of natural language expressions:

### Relative Times

- `"7 days ago"`, `"2 weeks ago"`, `"3 months ago"`
- `"in 2 hours"`, `"in 5 minutes"`, `"next week"`

### Day References

- `"today"`, `"tomorrow"`, `"yesterday"`
- `"next Friday"`, `"last Monday"`

### Time Specifications

- `"at 3pm"`, `"at noon"`, `"at midnight"`
- `"tonight at 11:30"`, `"this morning at 9am"`

### Combined Expressions

- `"tomorrow at 3pm"`
- `"next Friday at 5:30pm"`
- `"last Monday at noon"`

## Examples

```bash
# Get current timestamp
$ tcon
1757009820

# Convert natural language to epoch
$ tcon "7 days ago"
1756405820

# Convert timestamp to epoch nanoseconds
$ tcon "2025-08-31 12:34:56" ns
1756668896000000000

# Convert epoch back to timestamp
$ tcon 1756668896
2025-08-31 12:34:56

# Complex natural language
$ tcon "tomorrow at 3pm"
1757109600
```

## Timezone Handling

tcon uses your system's local timezone for all conversions:

- Input timestamps are interpreted as local time
- Output timestamps are formatted in local time
- Epoch values are always UTC (as expected)

## Input Format Detection

tcon automatically detects input format:

1. **Timestamp format**: Contains `-` and `:` (e.g., "2025-08-31 12:34:56")
2. **Epoch numbers**: Pure numbers (e.g., "1756668896")
3. **Natural language**: Everything else (e.g., "7 days ago")

## Output Formats

- **Default**: Epoch seconds
- **With `ns` flag**: Epoch nanoseconds
- **Epoch to timestamp**: Human-readable format "YYYY-MM-DD HH:MM:SS"

## Error Handling

```bash
$ tcon "invalid input"
Error: could not parse input: invalid input

$ tcon 1234invalid
Error: could not parse input: 1234invalid
```

## Development

### Running Tests

```bash
go test -v
```

### Building

```bash
go build
```

## Dependencies

- [olebedev/when](https://github.com/olebedev/when) - Natural language date parsing

## License

MIT License
