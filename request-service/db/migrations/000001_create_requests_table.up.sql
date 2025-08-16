CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    topic VARCHAR(255) NOT NULL,
    credit_rate INTEGER NOT NULL,
    problem TEXT NOT NULL,
    status VARCHAR(50) NOT NULL,
    requester_id UUID NOT NULL,
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    claimed_by UUID,
    type VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT requests_type_check CHECK (type IN ('general', 'medical'))
);

CREATE TABLE medical_requests (
    request_id UUID PRIMARY KEY REFERENCES requests(id) ON DELETE CASCADE,
    disease VARCHAR(255) NOT NULL,
    symptoms TEXT NOT NULL
);

CREATE INDEX idx_requests_type ON requests(type);
CREATE INDEX idx_requests_requester_id ON requests(requester_id);
CREATE INDEX idx_requests_claimed_by ON requests(claimed_by);
CREATE INDEX idx_requests_created_at ON requests(created_at);
CREATE INDEX idx_requests_updated_at ON requests(updated_at); 