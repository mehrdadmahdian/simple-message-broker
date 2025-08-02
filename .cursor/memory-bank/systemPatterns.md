# System Patterns: Message Broker Architecture

## Overall Architecture

```
┌─────────────┐    HTTP/TCP    ┌─────────────┐    HTTP/TCP    ┌─────────────┐
│   Producer  │ ──────────────▶│   Broker    │ ──────────────▶│  Consumer   │
│             │                │             │                │             │
│ - Publish   │                │ - Routes    │                │ - Subscribe │
│ - Messages  │                │ - Stores    │                │ - Process   │
└─────────────┘                │ - Delivers  │                └─────────────┘
                               └─────────────┘
```

## Key Design Patterns

### 1. Publisher-Subscriber Pattern
- **Broker** acts as the central hub
- **Producers** publish messages without knowing consumers
- **Consumers** subscribe to topics of interest
- Loose coupling between producers and consumers

### 2. Message Storage Pattern
- In-memory topic storage for simplicity
- Message queue per topic
- FIFO (First In, First Out) delivery

### 3. Connection Management
- HTTP REST API for simplicity
- JSON message format
- Stateless communication

## Component Relationships

### Broker (Central Hub)
- **Responsibilities**:
  - Accept messages from producers
  - Store messages by topic
  - Deliver messages to consumers
  - Manage topic subscriptions

### Producer (Message Publisher)
- **Responsibilities**:
  - Create messages
  - Send to broker via HTTP
  - Handle response codes

### Consumer (Message Subscriber)
- **Responsibilities**:
  - Subscribe to topics
  - Poll broker for messages
  - Process received messages

## Data Flow

1. **Message Creation**: Producer creates message with topic
2. **Message Publishing**: Producer sends message to broker
3. **Message Storage**: Broker stores message in topic queue
4. **Message Polling**: Consumer polls broker for messages
5. **Message Delivery**: Broker returns available messages
6. **Message Processing**: Consumer processes received messages

## Error Handling Patterns

- HTTP status codes for communication errors
- Graceful degradation when broker is unavailable
- Retry mechanisms for failed operations
- Logging for debugging and monitoring