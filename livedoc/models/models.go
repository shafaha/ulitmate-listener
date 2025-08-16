package models

import (
	"bytes"
	"encoding/binary"
	"time"
)

type UserConnection struct {
	ServerID string `json:"server_id"`
	ConnID   string `json:"conn_id"`
}

type Message struct {
	Type        string    `json:"type"`
	ID          string    `json:"id"`
	SenderID    string    `json:"sender_id"`
	RecipientID string    `json:"recipient_id"`
	Content     string    `json:"content"`
	CreatedAt   time.Time `json:"created_at"`
	Direction   string    `json:"-"`
}

type MessageResponse struct {
	Type        string     `json:"type"`
	Messages    []*Message `json:"messages,omitempty"`
	Error       string     `json:"error,omitempty"`
	SenderID    string     `json:"sender_id,omitempty"`
	RecipientID string     `json:"recipient_id,omitempty"`
}

type Conversation struct {
	UserID      string   `json:"user_id"`
	LastMessage *Message `json:"last_message"`
}

// MarshalBinary implements the encoding.BinaryMarshaler interface
func (uc UserConnection) MarshalBinary() ([]byte, error) {
	// Prepare buffer for binary data
	buf := new(bytes.Buffer)

	// Write ServerID length and ServerID
	if err := binary.Write(buf, binary.LittleEndian, uint32(len(uc.ServerID))); err != nil {
		return nil, err
	}
	buf.WriteString(uc.ServerID)

	// Write ConnID length and ConnID
	if err := binary.Write(buf, binary.LittleEndian, uint32(len(uc.ConnID))); err != nil {
		return nil, err
	}
	buf.WriteString(uc.ConnID)

	return buf.Bytes(), nil
}

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface
func (uc *UserConnection) UnmarshalBinary(data []byte) error {
	buf := bytes.NewReader(data)

	// Read ServerID length and ServerID
	var serverIDLen uint32
	if err := binary.Read(buf, binary.LittleEndian, &serverIDLen); err != nil {
		return err
	}
	serverIDBytes := make([]byte, serverIDLen)
	if _, err := buf.Read(serverIDBytes); err != nil {
		return err
	}
	uc.ServerID = string(serverIDBytes)

	// Read ConnID length and ConnID
	var connIDLen uint32
	if err := binary.Read(buf, binary.LittleEndian, &connIDLen); err != nil {
		return err
	}
	connIDBytes := make([]byte, connIDLen)
	if _, err := buf.Read(connIDBytes); err != nil {
		return err
	}
	uc.ConnID = string(connIDBytes)

	return nil
}

func (uc *UserConnection) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"server_id": uc.ServerID,
		"conn_id":   uc.ConnID,
	}
}
