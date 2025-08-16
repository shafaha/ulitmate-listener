CREATE TABLE IF NOT EXISTS clients (
    id UUID PRIMARY KEY,
    client_id VARCHAR(255) NOT NULL UNIQUE,
    client_secret VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_clients_client_id ON clients(client_id);

-- Add comments
COMMENT ON TABLE clients IS 'OAuth clients for authentication';
COMMENT ON COLUMN clients.id IS 'Unique identifier for the client';
COMMENT ON COLUMN clients.client_id IS 'OAuth client ID used for authentication';
COMMENT ON COLUMN clients.client_secret IS 'OAuth client secret used for authentication';
COMMENT ON COLUMN clients.name IS 'Human-readable name for the client';
COMMENT ON COLUMN clients.created_at IS 'Timestamp when the client was created'; 