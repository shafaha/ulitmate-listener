# Chat Functionality Implementation

This document describes the chat functionality implemented in the Listener App.

## Overview

The chat system consists of three main components:

1. **ConversationList** - Displays all conversations for the current user
2. **ChatHistory** - Shows the chat history for a selected conversation with message input
3. **ChatContainer** - Combines both components in a side-by-side layout

## Features

### Authentication

- WebSocket connections include authorization tokens sent as the first message
- Automatic token management and connection handling
- Connection status monitoring with reconnection attempts
- Authentication status tracking and user feedback

### Conversation Management

- View all conversations with other users
- See last message and message count for each conversation
- Click to select and view chat history
- Real-time conversation updates

### Messaging

- Send and receive messages in real-time
- View message history for selected conversations
- Message timestamps and sender identification
- Auto-scroll to latest messages

### UI/UX

- Modern chat interface with message bubbles
- Responsive design for mobile and desktop
- Loading states and error handling
- Connection and authentication status indicators

## Components

### ChatService (`src/services/chatService.js`)

- Manages WebSocket connections
- Handles message sending and receiving
- Implements reconnection logic
- Provides connection and authentication status monitoring
- Queues messages until authentication is complete

### ConversationList (`src/components/ConversationList.jsx`)

- Displays list of user conversations
- Groups messages by recipient
- Shows last message and timestamp
- Handles conversation selection

### ChatHistory (`src/components/ChatHistory.jsx`)

- Displays chat messages for selected conversation
- Handles message sending
- Auto-scrolls to new messages
- Shows loading and empty states

### ChatContainer (`src/components/ChatContainer.jsx`)

- Main container component
- Manages WebSocket connection
- Combines conversation list and chat history
- Shows connection and authentication status

## WebSocket Authentication Flow

### 1. Connection Establishment

```javascript
// Client connects to WebSocket
ws://localhost:8004/ws
```

### 2. Authentication Message

```javascript
// Client sends authentication token
{
  "type": "auth",
  "token": "user-access-token"
}
```

### 3. Authentication Response

```javascript
// Server responds with authentication status
{
  "type": "auth",
  "status": "success" // or "error"
}
```

### 4. Message Queueing

- All messages are queued until authentication is successful
- Once authenticated, queued messages are sent automatically

## WebSocket Message Types

### Authentication

```javascript
// Client sends auth token
{
  "type": "auth",
  "token": "user-access-token"
}

// Server responds
{
  "type": "auth",
  "status": "success" // or "error"
}
```

### Sending Messages

```javascript
// Send chat message
{
  "type": "chat",
  "content": "Hello there!",
  "recipient_id": "user-uuid",
  "sender_id": "current-user-uuid"
}

// Request conversations
{
  "type": "conversations",
  "sender_id": "current-user-uuid"
}

// Request chat history
{
  "type": "history",
  "sender_id": "current-user-uuid",
  "recipient_id": "other-user-uuid"
}
```

### Receiving Messages

```javascript
// Conversations response
{
  "type": "conversations",
  "messages": [
    {
      "type": "chat",
      "id": "message-uuid",
      "sender_id": "sender-uuid",
      "recipient_id": "recipient-uuid",
      "content": "Message content",
      "created_at": "2025-01-21T12:00:00.000Z"
    }
  ]
}

// Chat history response
{
  "type": "history",
  "messages": [...],
  "sender_id": "sender-uuid",
  "recipient_id": "recipient-uuid"
}

// New chat message
{
  "type": "chat",
  "id": "message-uuid",
  "sender_id": "sender-uuid",
  "recipient_id": "recipient-uuid",
  "content": "Message content",
  "created_at": "2025-01-21T12:00:00.000Z"
}
```

## Usage

### Accessing Chat

1. Log in to the application
2. Navigate to `/chat` for standalone chat or `/dashboard` for integrated chat
3. Wait for connection and authentication to complete
4. Select a conversation from the left panel
5. Start chatting in the right panel

### Integration

The chat functionality is integrated into the UserLanding page and also available as a standalone page at `/chat`.

## Styling

Custom CSS is provided in `src/components/Chat.css` with:

- Message bubble styling
- Responsive design
- Custom scrollbars
- Loading and empty states
- Hover effects and transitions

## Error Handling

- WebSocket connection failures with automatic reconnection
- Authentication failures with proper error handling
- Message sending failures with user feedback
- Loading states for better UX
- Connection and authentication status indicators

## Security

- Access tokens sent as first message after WebSocket connection
- User authentication required for chat access
- Message validation and sanitization
- Secure WebSocket connections
- Token-based authentication flow

## Backend Requirements

The backend WebSocket server should:

- Accept WebSocket connections at `ws://localhost:8004/ws`
- Handle authentication messages with token validation
- Respond with authentication status
- Handle the message types specified above
- Return appropriate responses for each message type
- Implement proper error handling
- Support CORS for WebSocket connections

### Backend Authentication Flow

1. Accept WebSocket connection
2. Wait for authentication message with token
3. Validate token and respond with success/error
4. Only process other messages after successful authentication
