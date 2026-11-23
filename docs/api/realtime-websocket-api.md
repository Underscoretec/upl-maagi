# MAAGI Real-time WebSocket API Documentation

## Overview

The MAAGI Real-time WebSocket API provides bidirectional, low-latency communication for real-time features in the MAAGI real estate management system. Built on WebSockets with NATS as the message backbone, it supports live notifications, collaborative features, and instant updates.

## Base URLs

- **Production**: `wss://api.maagi.com/v1/ws`
- **Staging**: `wss://staging-api.maagi.com/v1/ws`
- **Development**: `ws://localhost:8080/api/v1/ws`

## Authentication

WebSocket connections require JWT authentication via query parameter:

```
wss://api.maagi.com/v1/ws?token=YOUR_JWT_TOKEN
```

The token must be a valid JWT with the following claims:
- `tenant_id`: Tenant identifier
- `user_id`: User identifier  
- `roles`: Array of user roles
- `exp`: Token expiration

## Connection Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Server
    participant N as NATS
    
    C->>S: WebSocket Upgrade (with JWT)
    S->>S: Validate JWT & Extract Claims
    S->>C: Connection Established
    S->>C: Welcome Message (type: connected)
    
    C->>S: Subscribe to Topics
    S->>C: Acknowledgments
    
    N->>S: NATS Events
    S->>C: Filtered Events
    
    C->>S: Publish Messages
    S->>N: Forward to NATS
    
    C->>S: Ping
    S->>C: Pong
```

## Message Format

All messages use JSON format:

```typescript
interface Message {
  id?: string;           // Message ID (server-generated)
  type: MessageType;     // Message type
  topic: string;         // Topic/channel
  data?: any;           // Message payload
  tenant_id?: string;   // Tenant ID (server-set)
  user_id?: string;     // User ID (server-set)
  timestamp?: number;   // Unix timestamp
  metadata?: object;    // Additional metadata
}
```

## Message Types

### Client to Server

| Type | Description | Required Fields |
|------|-------------|----------------|
| `subscribe` | Subscribe to topic | `topic` |
| `unsubscribe` | Unsubscribe from topic | `topic` |
| `publish` | Publish message | `topic`, `data` |
| `ping` | Heartbeat ping | none |

### Server to Client

| Type | Description | Fields |
|------|-------------|--------|
| `connected` | Connection established | `data: {client_id, server_time}` |
| `event` | Domain event from NATS | `topic`, `data`, `metadata` |
| `notification` | User notification | `topic`, `data` |
| `ack` | Acknowledgment | `topic`, `data: {action}` |
| `error` | Error message | `data: {error}` |
| `pong` | Heartbeat response | `data: {server_time}` |

## Topics and Events

### Property Events

| Topic | Description | Payload |
|-------|-------------|---------|
| `property.created` | New property added | Property object |
| `property.updated` | Property modified | Updated fields |
| `property.deleted` | Property removed | Property ID |
| `property.status_changed` | Status update | New status |
| `property.image_added` | New image uploaded | Image metadata |
| `property.document_added` | New document uploaded | Document metadata |

### Listing Events

| Topic | Description | Payload |
|-------|-------------|---------|
| `listing.created` | New listing created | Listing object |
| `listing.updated` | Listing modified | Updated fields |
| `listing.expired` | Listing expired | Listing ID |
| `listing.sold` | Property sold | Sale details |
| `listing.rented` | Property rented | Rental details |

### User Events

| Topic | Description | Payload |
|-------|-------------|---------|
| `user.logged_in` | User login | Login info |
| `user.profile_updated` | Profile changed | Updated fields |
| `user.role_changed` | Role modified | New roles |
| `user.preferences_updated` | Preferences changed | New preferences |

### Maintenance Events

| Topic | Description | Payload |
|-------|-------------|---------|
| `maintenance.request_created` | New request | Request object |
| `maintenance.request_updated` | Request updated | Updated fields |
| `maintenance.work_order_assigned` | Work order assigned | Assignment details |
| `maintenance.work_completed` | Work finished | Completion details |

### Financial Events

| Topic | Description | Payload |
|-------|-------------|---------|
| `financial.invoice_generated` | New invoice | Invoice object |
| `financial.payment_received` | Payment processed | Payment details |
| `financial.payment_overdue` | Overdue payment | Payment info |

### Notification Events

| Topic | Description | Payload |
|-------|-------------|---------|
| `notification.general` | General notification | Notification object |
| `notification.urgent` | Urgent notification | Priority notification |
| `notification.system` | System notification | System message |

### Chat Events

| Topic | Description | Payload |
|-------|-------------|---------|
| `chat.message` | Chat message | Message object |
| `chat.typing` | User typing indicator | Typing status |
| `chat.user_joined` | User joined chat | User info |
| `chat.user_left` | User left chat | User info |

## API Examples

### 1. Establishing Connection

```javascript
const client = new MAAGIRealtimeClient({
  url: 'wss://api.maagi.com/v1/ws',
  token: 'your-jwt-token',
  debug: true
});

client.on('connected', (data) => {
  console.log('Connected:', data);
});

client.on('error', (error) => {
  console.error('Connection error:', error);
});
```

### 2. Subscribing to Property Updates

```javascript
// Subscribe to all property events
client.subscribe('property.*', (message) => {
  console.log('Property event:', message);
  
  switch (message.topic) {
    case 'property.created':
      handleNewProperty(message.data);
      break;
    case 'property.updated':
      handlePropertyUpdate(message.data);
      break;
    case 'property.deleted':
      handlePropertyDeleted(message.data);
      break;
  }
});

// Subscribe to specific property
const propertyId = '123e4567-e89b-12d3-a456-426614174000';
client.subscribe(`property.${propertyId}`, (message) => {
  console.log('Specific property update:', message);
});
```

### 3. Publishing Messages

```javascript
// Publish chat message
client.publish('chat.room123', {
  message: 'Hello everyone!',
  user_name: 'John Doe',
  timestamp: Date.now()
});

// Request property update
client.publish('property.request_update', {
  property_id: '123e4567-e89b-12d3-a456-426614174000',
  fields: ['status', 'price']
});
```

### 4. Real-time Notifications

```javascript
// Subscribe to user notifications
client.subscribe('notification.*', (message) => {
  if (message.type === 'notification') {
    showNotification({
      title: message.data.title,
      body: message.data.message,
      type: message.data.priority || 'info'
    });
  }
});

// Subscribe to urgent notifications only
client.subscribe('notification.urgent', (message) => {
  showUrgentAlert(message.data);
});
```

### 5. Maintenance Updates

```javascript
// For maintenance staff - subscribe to all requests
client.subscribe('maintenance.*', (message) => {
  switch (message.topic) {
    case 'maintenance.request_created':
      addToWorkQueue(message.data);
      break;
    case 'maintenance.work_order_assigned':
      if (message.data.assigned_to === currentUserId) {
        showAssignmentNotification(message.data);
      }
      break;
    case 'maintenance.work_completed':
      updateWorkOrderStatus(message.data);
      break;
  }
});
```

### 6. Live Dashboard Updates

```javascript
// Subscribe to all relevant events for dashboard
const dashboardTopics = [
  'property.*',
  'listing.*',
  'maintenance.*',
  'financial.*'
];

dashboardTopics.forEach(topic => {
  client.subscribe(topic, (message) => {
    updateDashboardMetrics(message);
  });
});

// Real-time metrics updates
client.subscribe('metrics.update', (message) => {
  updateChartsAndGraphs(message.data);
});
```

## Authentication & Authorization

### Topic-based Access Control

Users can only subscribe to topics they have permission for:

| Role | Allowed Topics |
|------|----------------|
| `admin` | All topics (`*`) |
| `agent` | Tenant-specific topics |
| `owner` | Own properties only |
| `tenant` | Own rental/maintenance only |
| `user` | General notifications only |

### Security Features

- **JWT Validation**: All connections require valid JWT
- **Tenant Isolation**: Messages filtered by tenant ID
- **Rate Limiting**: 100 messages/minute per client
- **Input Validation**: All messages validated
- **CORS Protection**: Origin validation

## Rate Limiting

| Operation | Limit | Window |
|-----------|-------|--------|
| Connection Attempts | 10 | 1 minute |
| Messages | 100 | 1 minute |
| Subscriptions | 50 | 1 minute |
| Publish | 20 | 1 minute |

Rate limit exceeded responses:
```json
{
  "type": "error",
  "data": {
    "error": "Rate limit exceeded",
    "retry_after": 60
  }
}
```

## Error Handling

### Error Response Format

```json
{
  "type": "error",
  "topic": "original_topic",
  "data": {
    "error": "Error description",
    "code": "ERROR_CODE",
    "details": {}
  },
  "timestamp": 1640995200
}
```

### Common Error Codes

| Code | Description | Action |
|------|-------------|--------|
| `AUTH_REQUIRED` | No authentication | Provide JWT token |
| `AUTH_INVALID` | Invalid JWT | Refresh token |
| `AUTH_EXPIRED` | Expired JWT | Get new token |
| `TOPIC_UNAUTHORIZED` | No topic access | Check permissions |
| `RATE_LIMITED` | Too many requests | Wait and retry |
| `INVALID_MESSAGE` | Malformed message | Fix message format |
| `TOPIC_NOT_FOUND` | Invalid topic | Check topic name |

## Connection Management

### Heartbeat

Clients should send ping messages every 30 seconds:

```json
{
  "type": "ping"
}
```

Server responds with pong:

```json
{
  "type": "pong",
  "data": {
    "server_time": "2024-01-01T12:00:00Z"
  }
}
```

### Reconnection

Recommended reconnection strategy:
1. Exponential backoff starting at 1 second
2. Maximum delay of 30 seconds
3. Maximum 10 attempts
4. Resubscribe to all topics after reconnection

### Connection Lifecycle

```javascript
client.on('connected', () => {
  console.log('WebSocket connected');
});

client.on('disconnected', () => {
  console.log('WebSocket disconnected');
});

client.on('reconnecting', (attempt) => {
  console.log(`Reconnecting attempt ${attempt}`);
});

client.on('reconnected', () => {
  console.log('WebSocket reconnected');
  // Client automatically resubscribes
});
```

## Performance Considerations

### Message Size Limits

- Maximum message size: 512KB
- Recommended payload size: <10KB
- Large data should be sent via REST API

### Connection Limits

- Maximum concurrent connections: 10,000 per server
- Idle connection timeout: 5 minutes
- Ping timeout: 60 seconds

### Optimization Tips

1. **Batch Subscriptions**: Subscribe to wildcard topics instead of individual resources
2. **Filter Client-Side**: Reduce server processing by filtering locally
3. **Debounce Updates**: Avoid UI thrashing with rapid updates
4. **Lazy Loading**: Only subscribe when needed
5. **Connection Pooling**: Reuse connections for multiple components

## Monitoring and Metrics

### Client-Side Metrics

```javascript
const stats = client.getStats();
console.log('Connection stats:', {
  connected: stats.connected,
  reconnectAttempts: stats.reconnectAttempts,
  messagesSent: stats.messagesSent,
  messagesReceived: stats.messagesReceived,
  lastConnected: stats.lastConnected
});
```

### Server Metrics Endpoint

```http
GET /api/v1/ws/info
Authorization: Bearer <jwt-token>
```

Response:
```json
{
  "status": "healthy",
  "metrics": {
    "active_connections": 1250,
    "total_connections": 15420,
    "messages_sent": 1240000,
    "messages_received": 856000,
    "errors": 12
  },
  "websocket_url": "/ws",
  "supported_protocols": ["wss", "ws"],
  "message_types": ["subscribe", "unsubscribe", "publish", "ping"],
  "event_topics": ["property.*", "listing.*", "user.*"]
}
```

## Testing

### Testing with curl/wscat

```bash
# Install wscat
npm install -g wscat

# Connect to WebSocket
wscat -c "ws://localhost:8080/api/v1/ws?token=YOUR_JWT_TOKEN"

# Send messages
> {"type":"subscribe","topic":"property.*"}
< {"type":"ack","topic":"property.*","data":{"action":"subscribed"}}

> {"type":"ping"}
< {"type":"pong","data":{"server_time":"2024-01-01T12:00:00Z"}}
```

### Integration Testing

```javascript
// Jest test example
test('WebSocket connection and messaging', async () => {
  const client = new MAAGIRealtimeClient({
    url: 'ws://localhost:8080/api/v1/ws',
    token: testToken
  });

  await new Promise(resolve => {
    client.on('connected', resolve);
  });

  const messagePromise = new Promise(resolve => {
    client.subscribe('test.topic', resolve);
  });

  client.publish('test.topic', { test: 'data' });
  
  const message = await messagePromise;
  expect(message.data.test).toBe('data');
  
  client.close();
});
```

## SDK Installation and Usage

### NPM Installation

```bash
npm install @maagi/realtime-client
```

### Basic Usage

```typescript
import { createMAAGIClient, subscribeToPropertyUpdates } from '@maagi/realtime-client';

const client = createMAAGIClient({
  url: 'wss://api.maagi.com/v1/ws',
  token: 'your-jwt-token',
  debug: process.env.NODE_ENV === 'development'
});

// Simple property updates
subscribeToPropertyUpdates(client, (property) => {
  console.log('Property updated:', property);
});

// Manual subscription
const subscriptionId = client.subscribe('maintenance.*', (message) => {
  handleMaintenanceUpdate(message.data);
});

// Cleanup
client.unsubscribe('maintenance.*', subscriptionId);
client.close();
```

## Support and Troubleshooting

### Common Issues

1. **Connection Refused**: Check server URL and network connectivity
2. **Authentication Failed**: Verify JWT token is valid and not expired
3. **Messages Not Received**: Check topic subscription and permissions
4. **Frequent Disconnections**: Implement proper reconnection logic

### Debug Mode

Enable debug logging:

```javascript
const client = new MAAGIRealtimeClient({
  url: 'wss://api.maagi.com/v1/ws',
  token: token,
  debug: true  // Enables console logging
});
```

### Support Channels

- **GitHub Issues**: https://github.com/maagi/maagi/issues
- **Documentation**: https://docs.maagi.com/realtime
- **API Status**: https://status.maagi.com

---

*This documentation covers WebSocket API v1.0.0. For the latest updates, visit our [GitHub repository](https://github.com/maagi/maagi).*