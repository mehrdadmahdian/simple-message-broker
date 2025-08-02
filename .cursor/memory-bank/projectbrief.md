# Project Brief: Message Broker System

## Overview
A simple message broker system implemented in Go consisting of three applications:
1. **Broker** - Central message broker with minimal functionality
2. **Producer** - Application for publishing messages to topics
3. **Consumer** - Application for consuming messages from topics

## Core Requirements
- Lightweight message broker implementation
- Topic-based messaging
- Producer-consumer pattern
- Simple HTTP/TCP-based communication
- Minimal dependencies

## Architecture
```
Producer → Broker → Consumer
```

## Goals
- Create a working message broker system
- Demonstrate basic pub/sub messaging patterns
- Keep implementation simple and educational
- Use standard Go libraries where possible

## Success Criteria
- Producer can send messages to topics
- Broker can route messages to appropriate consumers
- Consumer can receive and process messages
- System handles basic error scenarios