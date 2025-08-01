# Docker Setup for Message Broker System

This document explains how to run the message broker system using Docker Compose with terminal applications.

## Prerequisites

- Docker and Docker Compose installed
- At least 512MB RAM available for containers

## Quick Start

### 1. Build and Start the Broker

```bash
# Start only the broker service
docker-compose up broker
```

The broker will be available at `http://localhost:8081`

### 2. Use Terminal Applications

The system provides several ways to interact with the broker through terminal applications:

#### Option A: Run Producer and Consumer in Demo Mode

```bash
# Terminal 1: Start broker
docker-compose up broker

# Terminal 2: Run producer (publishes example messages)
docker-compose --profile producer up producer

# Terminal 3: Run consumer (consumes from all topics)
docker-compose --profile consumer up consumer
```

#### Option B: Interactive Shell Mode

```bash
# Terminal 1: Start broker
docker-compose up broker

# Terminal 2: Interactive producer shell
docker-compose --profile shell run producer-shell
# Inside container:
./producer news "Hello from Docker!"

# Terminal 3: Interactive consumer shell
docker-compose --profile shell run consumer-shell
# Inside container:
./consumer news
```

## Available Services

### Core Services

- **broker**: Message broker HTTP server (port 8081)

### Terminal Applications (Profiles)

- **producer**: Runs producer in demo mode
- **consumer**: Runs consumer monitoring all topics
- **producer-shell**: Interactive shell with producer binary
- **consumer-shell**: Interactive shell with consumer binary

## Docker Compose Commands

### Start Everything
```bash
# Start broker + both terminal apps
docker-compose --profile producer --profile consumer up
```

### Start Specific Services
```bash
# Only broker
docker-compose up broker

# Broker + producer
docker-compose --profile producer up

# Broker + consumer  
docker-compose --profile consumer up

# Interactive shells
docker-compose --profile shell run producer-shell
docker-compose --profile shell run consumer-shell
```

### Background Mode
```bash
# Run broker in background
docker-compose up -d broker

# Run terminal apps in foreground
docker-compose --profile producer up producer
```

## Usage Examples

### Example 1: Demo Mode (WORKING)
```bash
# Terminal 1: Start broker
docker-compose up broker -d

# Terminal 2: Run producer demo (publishes 4 example messages)
docker-compose --profile demo up producer-demo

# Terminal 3: Run consumer demo (receives all messages with formatted output)
docker-compose --profile demo up consumer-demo
```

Expected output from consumer:
```
📦 Received 2 message(s) from topic 'news':
📨 [news] Breaking: Go 1.22 released!
   ⏰ Received at: 09:32:44

📨 [news] New features in latest update
   ⏰ Received at: 09:32:46

📦 Received 1 message(s) from topic 'alerts':
📨 [alerts] System maintenance scheduled
   ⏰ Received at: 09:32:45

📦 Received 1 message(s) from topic 'logs':
📨 [logs] Application started successfully
   ⏰ Received at: 09:32:47

⏳ No new messages. Monitoring 3 topic(s)...
```

### Example 2: Interactive Mode
```bash
# Terminal 1
docker-compose up broker

# Terminal 2
docker-compose --profile shell run producer-shell
# In container: ./producer alerts "System maintenance starting"

# Terminal 3  
docker-compose --profile shell run consumer-shell
# In container: ./consumer alerts
```

### Example 3: Custom Commands
```bash
# Start broker
docker-compose up -d broker

# Send specific message
docker-compose --profile shell run producer-shell ./producer urgent "Server restart required"

# One-time consume
docker-compose --profile shell run consumer-shell ./consumer urgent
```

## Network Configuration

All services communicate over the `broker-network` Docker network:
- **broker**: Accessible as `broker:8081` from other containers
- **producer/consumer**: Connect to broker via `BROKER_URL=http://broker:8081`

## Environment Variables

- `BROKER_URL`: Broker endpoint (default: `http://broker:8081`)

## Health Checks

The broker includes health checks:
- **Endpoint**: `http://localhost:8081/health`
- **Interval**: 10 seconds
- **Timeout**: 5 seconds

Producer and consumer services wait for broker to be healthy before starting.

## Troubleshooting

### Check Broker Status
```bash
# View broker logs
docker-compose logs broker

# Test health endpoint
curl http://localhost:8081/health
```

### Debug Applications
```bash
# Access shell in running container
docker-compose --profile shell run producer-shell sh

# View all container logs
docker-compose logs
```

### Cleanup
```bash
# Stop all services
docker-compose down

# Remove images
docker-compose down --rmi all

# Clean up everything
docker-compose down --rmi all --volumes --remove-orphans
```

## Port Mapping

- **8081**: Broker HTTP API (mapped to host)
- Internal container communication via Docker network

## Container Details

All containers are built from Alpine Linux with:
- Go binaries built from source
- CA certificates for HTTPS
- Minimal footprint (~10-15MB per container)