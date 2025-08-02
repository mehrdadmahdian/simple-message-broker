# Message Broker System

A simple message broker implementation in Go consisting of three applications:

## Applications

### 1. Broker (`broker/main.go`)
The central message broker that handles routing messages between producers and consumers.

**Features:**
- HTTP REST API
- In-memory message storage
- Topic-based routing
- Thread-safe operations

**Endpoints:**
- `POST /publish` - Publish a message to a topic
- `GET /consume?topic=<name>` - Consume messages from a topic
- `GET /topics` - List all available topics
- `GET /health` - Health check

### 2. Producer (`producer/main.go`)
Application for publishing messages to topics.

**Usage:**
```bash
# Publish a specific message
go run producer/main.go <topic> <message>

# Example
go run producer/main.go news "Breaking news update"

# Run in demo mode (publishes example messages)
go run producer/main.go
```

### 3. Consumer (`consumer/main.go`)
Application for consuming messages from topics.

**Usage:**
```bash
# Consume from a specific topic
go run consumer/main.go <topic>

# Example
go run consumer/main.go news

# Consume from all topics
go run consumer/main.go
```

## Quick Start

### Native Go (Local Development)

With the new **multi-module structure**, each app has its own `go.mod`:

```
broker-test/
├── broker/
│   ├── go.mod ← Independent module
│   └── main.go
├── producer/
│   ├── go.mod ← Independent module  
│   └── main.go
└── consumer/
    ├── go.mod ← Independent module
    └── main.go
```

1. **Start the broker:**
   ```bash
   cd broker && go run main.go
   ```
   The broker will start on port 8081.

2. **Publish messages (in another terminal):**
   ```bash
   # Single message
   cd producer && go run main.go news "Hello World"
   
   # Or run demo mode
   cd producer && go run main.go
   ```

3. **Consume messages (in another terminal):**
   ```bash
   # Consume from specific topic
   cd consumer && go run main.go news
   
   # Or consume from all topics
   cd consumer && go run main.go
   ```

### Docker (Production/Demo)

1. **Start the broker:**
   ```bash
   docker-compose up broker -d
   ```

2. **Run producer demo (publishes example messages):**
   ```bash
   docker-compose --profile demo up producer-demo
   ```

3. **Run consumer demo (consumes all messages):**
   ```bash
   docker-compose --profile demo up consumer-demo
   ```

4. **Complete demo (run both):**
   ```bash
   # Terminal 1: Start broker
   docker-compose up broker -d
   
   # Terminal 2: Run producer
   docker-compose --profile demo up producer-demo
   
   # Terminal 3: Run consumer  
   docker-compose --profile demo up consumer-demo
   ```

## Configuration

Set the `BROKER_URL` environment variable to change the broker address (default: `http://localhost:8081`):

```bash
export BROKER_URL=http://localhost:9000
```

## Testing with curl

You can also test the broker directly with curl:

```bash
# Health check
curl http://localhost:8081/health

# Publish a message
curl -X POST http://localhost:8081/publish \
  -H "Content-Type: application/json" \
  -d '{"topic":"test","message":"Hello from curl"}'

# Consume messages
curl "http://localhost:8081/consume?topic=test"

# List topics
curl http://localhost:8081/topics
```

## Message Format

```json
{
  "topic": "string",
  "message": "string",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

## Architecture

```
Producer → HTTP → Broker → HTTP → Consumer
```

- **Producer**: Sends messages via HTTP POST to `/publish`
- **Broker**: Stores messages in memory by topic, serves via HTTP API
- **Consumer**: Polls broker via HTTP GET from `/consume`

## Features

- ✅ **Multi-module architecture** - Each app is an independent Go module
- ✅ Topic-based messaging
- ✅ Multiple producers and consumers
- ✅ Thread-safe operations
- ✅ JSON message format
- ✅ REST API interface
- ✅ Health monitoring
- ✅ Configurable broker address
- ✅ **Docker Compose** setup with terminal applications
- ✅ Beautiful formatted output with emojis and timestamps

## Architecture Benefits

### Multi-Module Structure
- **Independent deployment**: Each service can be built/deployed separately
- **Isolated dependencies**: Each app manages its own dependencies
- **Better separation of concerns**: Clear module boundaries
- **Microservice-ready**: Each module can become a separate microservice

## Limitations

- In-memory storage only (messages lost on restart)
- No message persistence
- No authentication/authorization
- Basic error handling
- Polling-based consumption (no push notifications)