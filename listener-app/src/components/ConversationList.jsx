import React, { useState, useEffect } from "react";
import { ListGroup, Card, Badge } from "react-bootstrap";
import { useAuth } from "../context/AuthContext";
import { chatService } from "../services/chatService";

const ConversationList = ({
  onConversationSelect,
  selectedConversationId,
  isAuthenticated,
}) => {
  const { user } = useAuth();
  const [conversations, setConversations] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (isAuthenticated && user && user.data && user.data.id) {
      loadConversations();
    }
  }, [isAuthenticated, user.data]);

  const loadConversations = () => {
    if (!user?.data?.id) {
      console.log("No user ID found");
      return;
    }

    setLoading(true);
    setError("");

    try {
      // Request conversations from WebSocket
      chatService.requestConversations(user.data.id);
    } catch (error) {
      console.error("Error loading conversations:", error);
      setError("Failed to load conversations");
    } finally {
      setLoading(false);
    }
  };

  // Handle incoming WebSocket messages
  useEffect(() => {
    const handleMessage = (message) => {
      if (message.type === "conversations") {
        console.log("Received conversations:", message);
        if (message.messages && Array.isArray(message.messages)) {
          // Group messages by conversation (recipient_id)
          const conversationMap = new Map();

          message.messages.forEach((msg) => {
            const recipientId = msg.recipient_id;
            if (!conversationMap.has(recipientId)) {
              conversationMap.set(recipientId, {
                recipientId,
                lastMessage: msg,
                messageCount: 0,
              });
            }
            conversationMap.get(recipientId).messageCount++;
          });

          const conversationList = Array.from(conversationMap.values());
          setConversations(conversationList);
        }
      }
    };

    chatService.addMessageHandler(handleMessage);
    return () => chatService.removeMessageHandler(handleMessage);
  }, []);

  const handleConversationClick = (conversation) => {
    onConversationSelect(conversation);
  };

  const formatLastMessageTime = (timestamp) => {
    if (!timestamp) return "";
    const date = new Date(timestamp);
    const now = new Date();
    const diffInHours = (now - date) / (1000 * 60 * 60);

    if (diffInHours < 24) {
      return date.toLocaleTimeString([], {
        hour: "2-digit",
        minute: "2-digit",
      });
    } else if (diffInHours < 48) {
      return "Yesterday";
    } else {
      return date.toLocaleDateString();
    }
  };

  if (loading) {
    return (
      <Card className="h-100 conversation-list">
        <Card.Header>Conversations</Card.Header>
        <Card.Body>
          <div className="chat-loading">Loading conversations...</div>
        </Card.Body>
      </Card>
    );
  }

  return (
    <Card className="h-100 conversation-list">
      <Card.Header className="d-flex justify-content-between align-items-center">
        <span>Conversations</span>
        <button
          className="btn btn-sm btn-outline-primary"
          onClick={loadConversations}
        >
          Refresh
        </button>
      </Card.Header>
      <Card.Body className="p-0">
        {error && (
          <div className="alert alert-danger m-3" role="alert">
            {error}
          </div>
        )}

        {conversations.length === 0 ? (
          <div className="chat-empty">
            <div className="text-center">
              <p>No conversations yet</p>
            </div>
          </div>
        ) : (
          <ListGroup variant="flush">
            {conversations.map((conversation) => (
              <ListGroup.Item
                key={conversation.recipientId}
                action
                active={selectedConversationId === conversation.recipientId}
                onClick={() => handleConversationClick(conversation)}
                className={`conversation-item d-flex justify-content-between align-items-start ${
                  selectedConversationId === conversation.recipientId
                    ? "active"
                    : ""
                }`}
              >
                <div className="flex-grow-1">
                  <div className="d-flex justify-content-between align-items-center">
                    <strong>
                      User {conversation.recipientId.slice(0, 8)}...
                    </strong>
                    <small className="text-muted">
                      {formatLastMessageTime(
                        conversation.lastMessage?.created_at
                      )}
                    </small>
                  </div>
                  <div className="text-truncate text-muted">
                    {conversation.lastMessage?.content || "No messages"}
                  </div>
                </div>
                <Badge bg="primary" className="ms-2">
                  {conversation.messageCount}
                </Badge>
              </ListGroup.Item>
            ))}
          </ListGroup>
        )}
      </Card.Body>
    </Card>
  );
};

export default ConversationList;
