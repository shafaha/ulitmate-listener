import React, { useState, useEffect } from "react";
import { Row, Col, Alert } from "react-bootstrap";
import { useAuth } from "../context/AuthContext";
import { chatService } from "../services/chatService";
import ConversationList from "./ConversationList";
import ChatHistory from "./ChatHistory";
import "./Chat.css";

const ChatContainer = () => {
  const { user } = useAuth();
  const [selectedConversation, setSelectedConversation] = useState(null);
  const [isConnected, setIsConnected] = useState(false);
  const [isAuthenticated, setIsAuthenticated] = useState(false);

  useEffect(() => {
    let connectTimeout = 3600;
    if (user?.data) {
      const token = localStorage.getItem("accessToken");
      if (token) {
        chatService.setAccessToken(token);
        chatService.connect();
      }
    }
    return () => {
      clearTimeout(connectTimeout);
      chatService.disconnect();
    };
  }, [user.data]);

  // Handle connection status changes
  useEffect(() => {
    const handleConnectionStatus = (status) => {
      setIsConnected(status);
      if (!status) {
        setIsAuthenticated(false);
      }
    };

    chatService.addConnectionHandler(handleConnectionStatus);
    return () => chatService.removeConnectionHandler(handleConnectionStatus);
  }, []);

  // Check authentication status periodically
  useEffect(() => {
    const checkAuthStatus = () => {
      setIsAuthenticated(true);
    };

    const interval = setInterval(checkAuthStatus, 1000);
    return () => clearInterval(interval);
  }, []);

  const handleConversationSelect = (conversation) => {
    setSelectedConversation(conversation);
  };

  if (!user || !user.data) {
    return (
      <div className="text-center p-4">
        <p>Please log in to access chat functionality.</p>
      </div>
    );
  }

  return (
    <div
      className="chat-container"
      style={{
        position: "relative",
        maxHeight: "80vh",
        display: "flex",
        flexDirection: "column",
      }}
    >
      <div>
        {!isConnected && (
          <Alert variant="warning">
            <strong>Connection Status:</strong> Disconnected from chat server.
            Attempting to reconnect...
          </Alert>
        )}
        {isConnected && !isAuthenticated && (
          <Alert variant="info">
            <strong>Authentication Status:</strong> Authenticating with chat
            server...
          </Alert>
        )}
        {isConnected && isAuthenticated && (
          <Alert variant="success">
            <strong>Status:</strong> Connected and authenticated with chat
            server.
          </Alert>
        )}
      </div>

      <div style={{ flex: 1, display: "flex", minHeight: 0 }}>
        <Row className="h-100 w-100" style={{ flex: 1, minHeight: 0 }}>
          <Col
            md={4}
            className="h-100 d-flex flex-column"
            style={{ minHeight: 0 }}
          >
            <ConversationList
              onConversationSelect={handleConversationSelect}
              selectedConversationId={selectedConversation?.recipientId}
              isAuthenticated={isAuthenticated}
            />
          </Col>
          <Col
            md={8}
            className="h-100 d-flex flex-column"
            style={{ minHeight: 0 }}
          >
            <ChatHistory selectedConversation={selectedConversation} />
          </Col>
        </Row>
      </div>
    </div>
  );
};

export default ChatContainer;
