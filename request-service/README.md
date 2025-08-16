# Request Service

A Go-based microservice for handling CRUD operations on requests with Kafka integration and JWT authentication.

## Features

- CRUD operations for general requests
- CRUD operations for medical requests (extends base request)
- Kafka integration for event publishing
- JWT-based authentication
- PostgreSQL database with GORM
- RESTful API endpoints
- Configurable CORS support

## Prerequisites

- Go 1.21 or later
- PostgreSQL
- Apache Kafka
- Docker (optional)

## Configuration

Copy `.local.env.example` to `.local.env` and update the values according to your environment:

```env
# Database configuration
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=request_service
DB_PORT=5432

# Kafka configuration
KAFKA_BROKERS=localhost:9092

# JWT configuration
JWT_SECRET=your-secret-key-here

# Server configuration
PORT=8080

# CORS configuration
ALLOWED_ORIGINS=http://localhost:5173,https://your-production-domain.com
```

## Installation

1. Clone the repository:

   ```bash
   git clone https://github.com/ultimate-listener/request-service.git
   cd request-service
   ```

2. Install dependencies:

   ```bash
   go mod download
   ```

3. Run the migrations:

   ```bash
   # Using golang-migrate
   migrate -path db/migrations -database "postgresql://user:password@localhost:5432/request_service?sslmode=disable" up
   ```

4. Start the server:
   ```bash
   go run main.go
   ```

## API Endpoints

### Requests

- `POST /api/requests` - Create a new request
- `GET /api/requests` - List all requests
- `GET /api/requests/{id}` - Get a specific request
- `PUT /api/requests/{id}` - Update a request
- `DELETE /api/requests/{id}` - Delete a request

### Medical Requests

- `POST /api/medical-requests` - Create a new medical request
- `GET /api/medical-requests` - List all medical requests
- `GET /api/medical-requests/{id}` - Get a specific medical request
- `PUT /api/medical-requests/{id}` - Update a medical request

## Authentication

The service uses JWT (JSON Web Tokens) for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## CORS Configuration

The service supports configurable CORS (Cross-Origin Resource Sharing) through the `ALLOWED_ORIGINS` environment variable. Set it to a comma-separated list of allowed origins:

```env
ALLOWED_ORIGINS=http://localhost:5173,https://your-production-domain.com
```

If not specified, it defaults to `http://localhost:5173` for development purposes.

The CORS middleware allows the following:

- Methods: GET, POST, PUT, DELETE, OPTIONS, PATCH
- Headers: Content-Type, Authorization, X-Requested-With, Accept
- Credentials: true
- Max Age: 3600 seconds (1 hour)

## Request Examples

### Create a Request

```bash
curl -X POST http://localhost:8080/api/requests \
  -H "Authorization: Bearer <your-jwt-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "topic": "General Inquiry",
    "creditRate": 100,
    "problem": "Need assistance with...",
    "requesterId": "user-uuid",
    "additionalInfo": "Additional details..."
  }'
```

### Create a Medical Request

```bash
curl -X POST http://localhost:8080/api/medical-requests \
  -H "Authorization: Bearer <your-jwt-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "request": {
      "topic": "Medical Consultation",
      "creditRate": 150,
      "problem": "Medical issue description...",
      "requesterId": "user-uuid",
      "additionalInfo": "Additional medical details..."
    },
    "disease": "Example condition",
    "symptoms": "List of symptoms..."
  }'
```

## License

MIT
