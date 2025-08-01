# Tech Context: Message Broker Implementation

## Technology Stack

### Core Technologies
- **Language**: Go 1.21+
- **Communication**: HTTP REST API
- **Data Format**: JSON
- **Storage**: In-memory (maps/slices)

### Standard Libraries Used
- `net/http` - HTTP server and client
- `encoding/json` - JSON marshaling/unmarshaling
- `log` - Logging
- `sync` - Concurrency primitives (Mutex)
- `time` - Time operations
- `fmt` - String formatting
- `os` - Environment variables and exit codes

### Project Structure
```
broker-test/
├── broker/           # Message broker application
│   └── main.go
├── producer/         # Message producer application
│   └── main.go
├── consumer/         # Message consumer application
│   └── main.go
├── go.mod           # Go module definition
└── memory-bank/     # Project documentation
```

## Development Setup

### Prerequisites
- Go 1.21 or later
- No external dependencies (using only standard library)

### Build and Run
```bash
# Initialize Go module
go mod init broker-test

# Build all applications
go build -o bin/broker ./broker
go build -o bin/producer ./producer
go build -o bin/consumer ./consumer

# Run broker
./bin/broker

# Run producer (in another terminal)
./bin/producer

# Run consumer (in another terminal)
./bin/consumer
```

## Technical Constraints

### Simplicity First
- Use only Go standard library
- Minimal configuration
- In-memory storage only
- No persistence across restarts

### Concurrency Considerations
- Broker handles multiple concurrent connections
- Thread-safe message storage using mutexes
- Graceful handling of concurrent reads/writes

## API Design

### Broker Endpoints
- `POST /publish` - Publish message to topic
- `GET /consume/{topic}` - Get messages from topic
- `GET /topics` - List available topics
- `GET /health` - Health check

### Message Format
```json
{
  "topic": "string",
  "message": "string",
  "timestamp": "2024-01-01T00:00:00Z"
}
```