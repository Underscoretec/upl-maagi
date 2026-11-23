/**
 * MAAGI Real-time Client SDK
 * TypeScript/JavaScript client for MAAGI WebSocket API
 */

export interface MAAGIRealtimeConfig {
  url: string;
  token: string;
  autoReconnect?: boolean;
  maxReconnectAttempts?: number;
  reconnectInterval?: number;
  debug?: boolean;
}

export interface Message {
  id?: string;
  type: MessageType;
  topic: string;
  data?: any;
  tenant_id?: string;
  user_id?: string;
  timestamp?: number;
  metadata?: Record<string, any>;
}

export enum MessageType {
  // Client to Server
  SUBSCRIBE = 'subscribe',
  UNSUBSCRIBE = 'unsubscribe',
  PUBLISH = 'publish',
  PING = 'ping',
  
  // Server to Client
  EVENT = 'event',
  NOTIFICATION = 'notification',
  ACK = 'ack',
  ERROR = 'error',
  PONG = 'pong',
  CONNECTED = 'connected',
  DISCONNECTED = 'disconnected',
  RECONNECT = 'reconnect'
}

export interface Subscription {
  topic: string;
  callback: (message: Message) => void;
  id: string;
}

export interface ConnectionStats {
  connected: boolean;
  reconnectAttempts: number;
  lastConnected?: Date;
  lastDisconnected?: Date;
  messagesSent: number;
  messagesReceived: number;
}

export class MAAGIRealtimeClient {
  private ws: WebSocket | null = null;
  private config: Required<MAAGIRealtimeConfig>;
  private subscriptions = new Map<string, Subscription[]>();
  private messageQueue: Message[] = [];
  private stats: ConnectionStats = {
    connected: false,
    reconnectAttempts: 0,
    messagesSent: 0,
    messagesReceived: 0
  };
  private reconnectTimer: number | null = null;
  private pingTimer: number | null = null;
  private eventListeners = new Map<string, Function[]>();

  constructor(config: MAAGIRealtimeConfig) {
    this.config = {
      autoReconnect: true,
      maxReconnectAttempts: 10,
      reconnectInterval: 5000,
      debug: false,
      ...config
    };

    this.connect();
  }

  /**
   * Connect to WebSocket server
   */
  private connect(): void {
    if (this.ws?.readyState === WebSocket.CONNECTING || 
        this.ws?.readyState === WebSocket.OPEN) {
      return;
    }

    const wsUrl = `${this.config.url}?token=${encodeURIComponent(this.config.token)}`;
    
    if (this.config.debug) {
      console.log('[MAAGI RT] Connecting to:', wsUrl);
    }

    try {
      this.ws = new WebSocket(wsUrl);
      this.setupEventHandlers();
    } catch (error) {
      this.log('Connection failed:', error);
      this.handleDisconnection();
    }
  }

  /**
   * Setup WebSocket event handlers
   */
  private setupEventHandlers(): void {
    if (!this.ws) return;

    this.ws.onopen = () => {
      this.log('Connected to MAAGI Real-time');
      this.stats.connected = true;
      this.stats.lastConnected = new Date();
      this.stats.reconnectAttempts = 0;
      
      // Clear reconnect timer
      if (this.reconnectTimer) {
        clearTimeout(this.reconnectTimer);
        this.reconnectTimer = null;
      }

      // Start ping timer
      this.startPingTimer();

      // Process queued messages
      this.processMessageQueue();

      // Resubscribe to topics
      this.resubscribeToTopics();

      this.emit('connected');
    };

    this.ws.onmessage = (event) => {
      try {
        const message: Message = JSON.parse(event.data);
        this.handleMessage(message);
        this.stats.messagesReceived++;
      } catch (error) {
        this.log('Failed to parse message:', error);
      }
    };

    this.ws.onclose = (event) => {
      this.log('Connection closed:', event.code, event.reason);
      this.handleDisconnection();
    };

    this.ws.onerror = (error) => {
      this.log('WebSocket error:', error);
      this.emit('error', error);
    };
  }

  /**
   * Handle incoming messages
   */
  private handleMessage(message: Message): void {
    this.log('Received message:', message);

    switch (message.type) {
      case MessageType.CONNECTED:
        this.emit('connected', message.data);
        break;

      case MessageType.EVENT:
      case MessageType.NOTIFICATION:
        this.dispatchToSubscribers(message);
        break;

      case MessageType.ACK:
        this.emit('ack', message);
        break;

      case MessageType.ERROR:
        this.log('Server error:', message.data);
        this.emit('server_error', message.data);
        break;

      case MessageType.PONG:
        this.emit('pong', message.data);
        break;

      default:
        this.log('Unknown message type:', message.type);
    }
  }

  /**
   * Dispatch message to topic subscribers
   */
  private dispatchToSubscribers(message: Message): void {
    const subscribers = this.subscriptions.get(message.topic) || [];
    
    subscribers.forEach(sub => {
      try {
        sub.callback(message);
      } catch (error) {
        this.log('Subscriber error:', error);
      }
    });

    // Also check for wildcard subscriptions
    this.subscriptions.forEach((subs, topic) => {
      if (this.matchesTopic(topic, message.topic)) {
        subs.forEach(sub => {
          try {
            sub.callback(message);
          } catch (error) {
            this.log('Wildcard subscriber error:', error);
          }
        });
      }
    });
  }

  /**
   * Check if topic matches pattern (simple wildcard support)
   */
  private matchesTopic(pattern: string, topic: string): boolean {
    if (pattern === topic) return true;
    if (pattern === '*') return true;
    
    // Support simple wildcard matching
    if (pattern.endsWith('.*')) {
      const prefix = pattern.slice(0, -2);
      return topic.startsWith(prefix + '.');
    }
    
    return false;
  }

  /**
   * Handle disconnection
   */
  private handleDisconnection(): void {
    this.stats.connected = false;
    this.stats.lastDisconnected = new Date();

    // Clear ping timer
    if (this.pingTimer) {
      clearInterval(this.pingTimer);
      this.pingTimer = null;
    }

    this.emit('disconnected');

    // Auto-reconnect if enabled
    if (this.config.autoReconnect && 
        this.stats.reconnectAttempts < this.config.maxReconnectAttempts) {
      this.scheduleReconnect();
    }
  }

  /**
   * Schedule reconnection
   */
  private scheduleReconnect(): void {
    this.stats.reconnectAttempts++;
    
    const delay = Math.min(
      this.config.reconnectInterval * Math.pow(2, this.stats.reconnectAttempts - 1),
      30000 // Max 30 seconds
    );

    this.log(`Reconnecting in ${delay}ms (attempt ${this.stats.reconnectAttempts})`);
    
    this.reconnectTimer = window.setTimeout(() => {
      this.connect();
    }, delay);
  }

  /**
   * Start ping timer
   */
  private startPingTimer(): void {
    this.pingTimer = window.setInterval(() => {
      this.ping();
    }, 30000); // Ping every 30 seconds
  }

  /**
   * Process queued messages
   */
  private processMessageQueue(): void {
    while (this.messageQueue.length > 0) {
      const message = this.messageQueue.shift();
      if (message) {
        this.send(message);
      }
    }
  }

  /**
   * Resubscribe to all topics after reconnection
   */
  private resubscribeToTopics(): void {
    this.subscriptions.forEach((_, topic) => {
      this.send({
        type: MessageType.SUBSCRIBE,
        topic: topic
      });
    });
  }

  /**
   * Send message to server
   */
  private send(message: Message): void {
    if (!this.isConnected()) {
      this.messageQueue.push(message);
      return;
    }

    try {
      const data = JSON.stringify({
        ...message,
        timestamp: Date.now()
      });
      
      this.ws!.send(data);
      this.stats.messagesSent++;
      this.log('Sent message:', message);
    } catch (error) {
      this.log('Failed to send message:', error);
      this.messageQueue.push(message);
    }
  }

  /**
   * Subscribe to topic
   */
  public subscribe(topic: string, callback: (message: Message) => void): string {
    const subscription: Subscription = {
      topic,
      callback,
      id: `sub_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
    };

    if (!this.subscriptions.has(topic)) {
      this.subscriptions.set(topic, []);
      
      // Send subscription request to server
      this.send({
        type: MessageType.SUBSCRIBE,
        topic: topic
      });
    }

    this.subscriptions.get(topic)!.push(subscription);
    this.log(`Subscribed to topic: ${topic}`);
    
    return subscription.id;
  }

  /**
   * Unsubscribe from topic
   */
  public unsubscribe(topic: string, subscriptionId?: string): void {
    const subscribers = this.subscriptions.get(topic);
    if (!subscribers) return;

    if (subscriptionId) {
      // Remove specific subscription
      const index = subscribers.findIndex(sub => sub.id === subscriptionId);
      if (index >= 0) {
        subscribers.splice(index, 1);
      }
    } else {
      // Remove all subscriptions for topic
      subscribers.length = 0;
    }

    // If no more subscribers, send unsubscribe to server
    if (subscribers.length === 0) {
      this.subscriptions.delete(topic);
      this.send({
        type: MessageType.UNSUBSCRIBE,
        topic: topic
      });
    }

    this.log(`Unsubscribed from topic: ${topic}`);
  }

  /**
   * Publish message to topic
   */
  public publish(topic: string, data: any): void {
    this.send({
      type: MessageType.PUBLISH,
      topic: topic,
      data: data
    });
  }

  /**
   * Send ping to server
   */
  public ping(): void {
    this.send({
      type: MessageType.PING,
      topic: ''
    });
  }

  /**
   * Check if connected
   */
  public isConnected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  /**
   * Get connection statistics
   */
  public getStats(): ConnectionStats {
    return { ...this.stats };
  }

  /**
   * Add event listener
   */
  public on(event: string, callback: Function): void {
    if (!this.eventListeners.has(event)) {
      this.eventListeners.set(event, []);
    }
    this.eventListeners.get(event)!.push(callback);
  }

  /**
   * Remove event listener
   */
  public off(event: string, callback?: Function): void {
    if (!callback) {
      this.eventListeners.delete(event);
      return;
    }

    const listeners = this.eventListeners.get(event);
    if (listeners) {
      const index = listeners.indexOf(callback);
      if (index >= 0) {
        listeners.splice(index, 1);
      }
    }
  }

  /**
   * Emit event
   */
  private emit(event: string, data?: any): void {
    const listeners = this.eventListeners.get(event) || [];
    listeners.forEach(callback => {
      try {
        callback(data);
      } catch (error) {
        this.log('Event listener error:', error);
      }
    });
  }

  /**
   * Log message (if debug enabled)
   */
  private log(...args: any[]): void {
    if (this.config.debug) {
      console.log('[MAAGI RT]', ...args);
    }
  }

  /**
   * Close connection
   */
  public close(): void {
    this.config.autoReconnect = false;
    
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }

    if (this.pingTimer) {
      clearInterval(this.pingTimer);
      this.pingTimer = null;
    }

    if (this.ws) {
      this.ws.close();
      this.ws = null;
    }

    this.subscriptions.clear();
    this.messageQueue.length = 0;
    this.eventListeners.clear();
    
    this.log('Client closed');
  }
}

// Export convenience functions for common use cases

/**
 * Create MAAGI real-time client
 */
export function createMAAGIClient(config: MAAGIRealtimeConfig): MAAGIRealtimeClient {
  return new MAAGIRealtimeClient(config);
}

/**
 * Property update subscription helper
 */
export function subscribeToPropertyUpdates(
  client: MAAGIRealtimeClient, 
  callback: (property: any) => void
): string {
  return client.subscribe('property.*', (message) => {
    if (message.type === MessageType.EVENT) {
      callback(message.data);
    }
  });
}

/**
 * Maintenance update subscription helper
 */
export function subscribeToMaintenanceUpdates(
  client: MAAGIRealtimeClient,
  callback: (maintenance: any) => void
): string {
  return client.subscribe('maintenance.*', (message) => {
    if (message.type === MessageType.EVENT) {
      callback(message.data);
    }
  });
}

/**
 * Notification subscription helper
 */
export function subscribeToNotifications(
  client: MAAGIRealtimeClient,
  callback: (notification: any) => void
): string {
  return client.subscribe('notification.*', (message) => {
    if (message.type === MessageType.NOTIFICATION) {
      callback(message.data);
    }
  });
}

/**
 * Chat message subscription helper
 */
export function subscribeToChatMessages(
  client: MAAGIRealtimeClient,
  roomId: string,
  callback: (message: any) => void
): string {
  return client.subscribe(`chat.${roomId}`, (message) => {
    if (message.type === MessageType.EVENT) {
      callback(message.data);
    }
  });
}

// Export types
export type { MAAGIRealtimeConfig, Message, Subscription, ConnectionStats };