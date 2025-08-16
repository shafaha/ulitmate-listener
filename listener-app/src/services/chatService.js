const WS_BASE_URL = "ws://localhost:8004";

class ChatService {
  constructor() {
    this.ws = null;
    this.messageHandlers = new Set();
    this.reconnectAttempts = 0;
    this.maxReconnectAttempts = 5;
    this.accessToken = null;
    this.isConnected = false;
    this.isAuthenticated = false;
    this.connectionHandlers = new Set();
    this.pendingMessages = [];
  }

  setAccessToken(token) {
    this.accessToken = token;
  }

  addConnectionHandler(handler) {
    this.connectionHandlers.add(handler);
  }

  removeConnectionHandler(handler) {
    this.connectionHandlers.delete(handler);
  }

  notifyConnectionStatus(status) {
    this.connectionHandlers.forEach((handler) => handler(status));
  }

  connect() {
    // Prevent multiple connections
    if (
      this.ws &&
      (this.ws.readyState === WebSocket.OPEN ||
        this.ws.readyState === WebSocket.CONNECTING)
    ) {
      console.log("WebSocket is already connected or connecting.");
      return;
    }

    try {
      const wsUrl = `${WS_BASE_URL}/ws?token=${this.accessToken}`;
      console.log("Connecting to WebSocket:", wsUrl);

      this.ws = new WebSocket(wsUrl);

      this.ws.onopen = () => {
        console.log("WebSocket connection established");
        this.reconnectAttempts = 0;
        this.isConnected = true;
        this.notifyConnectionStatus(true);
        // Optionally send auth message if your backend expects it
      };

      this.ws.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data);
          console.log("Received WebSocket message:", message);

          // Handle authentication response
          if (message.type === "auth" && message.status === "success") {
            console.log("Authentication successful");
            this.isAuthenticated = true;
            // Send any pending messages
            this.sendPendingMessages();
          } else if (message.type === "auth" && message.status === "error") {
            console.error("Authentication failed:", message.error);
            this.isAuthenticated = false;
            this.disconnect();
          } else {
            // Handle other messages
            this.messageHandlers.forEach((handler) => handler(message));
          }
        } catch (error) {
          console.error("Error parsing WebSocket message:", error);
        }
      };

      this.ws.onclose = (event) => {
        console.log("WebSocket connection closed:", event.code, event.reason);
        this.isConnected = false;
        this.isAuthenticated = false;
        this.notifyConnectionStatus(false);
        this.ws = null;
        this.attemptReconnect();
      };

      this.ws.onerror = (error) => {
        console.error("WebSocket error:", error);
        this.isConnected = false;
        this.isAuthenticated = false;
        this.notifyConnectionStatus(false);
        this.ws = null;
      };
    } catch (error) {
      console.error("Error connecting to WebSocket:", error);
      this.isConnected = false;
      // this.isAuthenticated = false;
      this.notifyConnectionStatus(false);
      this.ws = null;
    }
  }

  sendPendingMessages() {
    while (this.pendingMessages.length > 0) {
      const message = this.pendingMessages.shift();
      this.sendMessage(message);
    }
  }

  attemptReconnect() {
    if (this.reconnectAttempts < this.maxReconnectAttempts) {
      this.reconnectAttempts++;
      console.log(
        `Attempting to reconnect (${this.reconnectAttempts}/${this.maxReconnectAttempts})...`
      );
      setTimeout(() => this.connect(), 3000);
    } else {
      console.error("Max reconnection attempts reached");
      this.notifyConnectionStatus(false);
    }
  }

  sendMessage(message) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      // If not authenticated and message is not auth, queue it
      if (!this.getIsConnected() && message.type !== "auth") {
        console.log("Queueing message until authenticated:", message);
        this.pendingMessages.push(message);
        return;
      }

      console.log("Sending WebSocket message:", message);
      this.ws.send(JSON.stringify(message));
    } else {
      console.error("WebSocket is not connected");
      throw new Error("WebSocket is not connected");
    }
  }

  // Send chat message
  sendChatMessage(content, recipientId, senderId) {
    const message = {
      type: "chat",
      content,
      recipient_id: recipientId,
      sender_id: senderId,
    };
    this.sendMessage(message);
  }

  // Request conversations list
  requestConversations(senderId) {
    const message = {
      type: "conversations",
      sender_id: senderId,
    };
    this.sendMessage(message);
  }

  // Request chat history
  requestHistory(senderId, recipientId) {
    const message = {
      type: "history",
      sender_id: senderId,
      recipient_id: recipientId,
    };
    this.sendMessage(message);
  }

  addMessageHandler(handler) {
    this.messageHandlers.add(handler);
  }

  removeMessageHandler(handler) {
    this.messageHandlers.delete(handler);
  }

  disconnect() {
    if (this.ws) {
      this.ws.onopen = null;
      this.ws.onmessage = null;
      this.ws.onclose = null;
      this.ws.onerror = null;
      this.ws.close();
      this.ws = null;
    }
    this.isConnected = false;
    this.isAuthenticated = false;
    this.pendingMessages = [];
    this.notifyConnectionStatus(false);
  }

  getConnectionStatus() {
    return this.isConnected;
  }

  getAuthenticationStatus() {
    return this.isAuthenticated;
  }

  getIsConnected() {
    return this.ws != null;
  }
}

export const chatService = new ChatService();
