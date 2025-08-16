import React, { useState, useEffect, useRef } from "react";
import { Card, Form, Button, Alert } from "react-bootstrap";
import { useAuth } from "../context/AuthContext";
import { chatService } from "../services/chatService";

const ChatHistory = ({ selectedConversation }) => {
  const { user } = useAuth();
  const [messages, setMessages] = useState([]);
  const [newMessage, setNewMessage] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const messagesEndRef = useRef(null);
  const [hasMore, setHasMore] = useState(true);
  const [isFetchingMore, setIsFetchingMore] = useState(false);
  const messagesContainerRef = useRef(null);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  useEffect(() => {
    if (selectedConversation && user?.data?.id) {
      loadChatHistory();
    } else {
      setMessages([]);
    }
  }, [selectedConversation, user.data]);

  const loadChatHistory = () => {
    if (!selectedConversation?.recipientId || !user?.data?.id) return;

    setLoading(true);
    setError("");

    try {
      // Request chat history from WebSocket
      chatService.requestHistory(
        user.data.id,
        selectedConversation.recipientId
      );
    } catch (error) {
      console.error("Error loading chat history:", error);
      setError("Failed to load chat history");
    } finally {
      setLoading(false);
    }
  };

  // Infinite scroll: fetch more messages when scrolled to top
  useEffect(() => {
    const container = messagesContainerRef.current;
    if (!container) return;
    const handleScroll = () => {
      if (
        container.scrollTop === 0 &&
        hasMore &&
        !isFetchingMore &&
        messages.length > 0
      ) {
        fetchMoreMessages();
      }
    };
    container.addEventListener("scroll", handleScroll);
    return () => container.removeEventListener("scroll", handleScroll);
  }, [messages, hasMore, isFetchingMore]);

  // Fetch more messages (pagination)
  const fetchMoreMessages = async () => {
    if (!selectedConversation?.recipientId || !user?.data?.id) return;
    setIsFetchingMore(true);
    try {
      const oldest = messages[0];
      // Assume backend supports 'before' param for pagination
      chatService.requestHistory(
        user.data.id,
        selectedConversation.recipientId,
        oldest?.id // or oldest?.created_at if backend expects timestamp
      );
    } catch (error) {
      setHasMore(false);
    } finally {
      setIsFetchingMore(false);
    }
  };

  // Handle incoming WebSocket messages
  useEffect(() => {
    const handleMessage = (message) => {
      if (message.type === "history") {
        if (message.messages && Array.isArray(message.messages)) {
          // If paginating, prepend older messages
          if (message.before) {
            setMessages((prev) => [...message.messages, ...prev]);
            if (message.messages.length === 0) setHasMore(false);
          } else {
            setMessages(message.messages);
            setHasMore(true);
          }
        }
      } else if (message.type === "chat") {
        // Only add message if it belongs to the current conversation
        if (
          selectedConversation &&
          ((message.sender_id === user?.data?.id &&
            message.recipient_id === selectedConversation.recipientId) ||
            (message.recipient_id === user?.data?.id &&
              message.sender_id === selectedConversation.recipientId))
        ) {
          setMessages((prev) => [...prev, message]);
        }
      }
    };

    chatService.addMessageHandler(handleMessage);
    return () => chatService.removeMessageHandler(handleMessage);
  }, [user?.data?.id, selectedConversation?.recipientId]);

  const handleSendMessage = (e) => {
    e.preventDefault();

    if (!newMessage.trim() || !selectedConversation || !user?.data?.id) return;

    try {
      chatService.sendChatMessage(
        newMessage.trim(),
        selectedConversation.recipientId,
        user?.data?.id
      );
      setNewMessage("");
    } catch (error) {
      console.error("Error sending message:", error);
      setError("Failed to send message");
    }
  };

  const formatMessageTime = (timestamp) => {
    if (!timestamp) return "";
    const date = new Date(timestamp);
    return date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  };

  if (!selectedConversation) {
    return (
      <Card className="h-100">
        <Card.Header>Chat</Card.Header>
        <Card.Body className="chat-empty">
          <div className="text-center">
            <p>Select a conversation to start chatting</p>
          </div>
        </Card.Body>
      </Card>
    );
  }

  return (
    <Card className="h-100 chat-history">
      <Card.Header>
        Chat with User {selectedConversation.recipientId.slice(0, 8)}...
      </Card.Header>
      <Card.Body className="d-flex flex-column p-0">
        {error && (
          <Alert variant="danger" className="m-3">
            {error}
          </Alert>
        )}

        <div className="messages-container" ref={messagesContainerRef}>
          {loading ? (
            <div className="chat-loading">Loading messages...</div>
          ) : messages.length === 0 ? (
            <div className="chat-empty">
              <div className="text-center">
                <p>No messages yet. Start the conversation!</p>
              </div>
            </div>
          ) : (
            <div className="d-flex flex-column">
              {messages.map((message, index) => {
                const isOwnMessage = message.sender_id === user?.data?.id;
                return (
                  <div
                    key={message.id || index}
                    className={`d-flex ${
                      isOwnMessage
                        ? "justify-content-end"
                        : "justify-content-start"
                    } mb-2`}
                  >
                    <div
                      className={`message-bubble ${
                        isOwnMessage ? "own" : "other"
                      } p-2`}
                    >
                      <div className="message-content">{message.content}</div>
                      <div className="message-time">
                        {formatMessageTime(message.created_at)}
                      </div>
                    </div>
                  </div>
                );
              })}
              <div ref={messagesEndRef} />
            </div>
          )}
        </div>

        <div className="chat-input-area">
          <Form onSubmit={handleSendMessage} className="chat-input-form">
            <Form.Control
              type="text"
              value={newMessage}
              onChange={(e) => setNewMessage(e.target.value)}
              placeholder="Type your message..."
              disabled={!selectedConversation}
              className="chat-input"
              required
            />
            <Button
              type="submit"
              variant="primary"
              className="send-button"
              disabled={!selectedConversation || !newMessage.trim()}
            >
              Send
            </Button>
          </Form>
        </div>
      </Card.Body>
    </Card>
  );
};

export default ChatHistory;
