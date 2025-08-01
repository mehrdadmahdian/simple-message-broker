# Product Context: Message Broker System

## Why This Project Exists
This project demonstrates a simple message broker implementation in Go, showcasing:
- Basic pub/sub messaging patterns
- Microservice communication patterns
- Event-driven architecture fundamentals
- Go concurrency patterns

## Problems It Solves
- **Decoupling**: Separates producers from consumers
- **Scalability**: Allows multiple producers and consumers
- **Reliability**: Central point for message handling
- **Learning**: Educational implementation of messaging systems

## How It Should Work

### Message Flow
1. **Producer** creates messages and sends them to specific topics
2. **Broker** receives messages and routes them to subscribed consumers
3. **Consumer** receives messages from subscribed topics and processes them

### Key Features
- Topic-based routing
- Multiple consumers per topic
- Message persistence (in-memory for simplicity)
- Basic error handling and logging

### User Experience Goals
- Simple command-line interfaces
- Clear logging and status messages
- Easy setup and testing
- Minimal configuration required

## Expected Behavior
- **Broker**: Starts on a port, accepts connections, routes messages
- **Producer**: Connects to broker, sends messages to topics
- **Consumer**: Connects to broker, subscribes to topics, receives messages