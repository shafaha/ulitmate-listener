# Credit Service

A microservice for managing user credit accounts and scores.

## Features

- Create credit accounts for users
- Update credit scores (add/subtract points)
- Integration with User Service for user validation
- Integration with Auth Service for authentication
- PostgreSQL database for persistent storage

## Prerequisites

- Go 1.21 or later
- PostgreSQL database
- Access to User Service and Auth Service

## Environment Variables

- `DATABASE_URL`: PostgreSQL connection string (required)
- `USER_SERVICE_URL`: URL of the User Service (default: http://user-service:8080)
- `AUTH_SERVICE_URL`: URL of the Auth Service (default: http://auth-service:8080)
- `PORT`: Server port (default: 8080)

## Setup

1. Clone the repository:

   ```bash
   git clone https://github.com/ultimate-listener/credit-service.git
   cd credit-service
   ```

2. Install dependencies:

   ```bash
   go mod download
   ```

3. Run database migrations:

   ```bash
   # Use your preferred migration tool to run migrations in db/migrations
   ```

4. Run the service:
   ```bash
   go run main.go
   ```

## API Endpoints

### Create Credit Account

```
POST /api/credit-accounts
Authorization: Bearer <token>

Request:
{
    "user_id": "string"
}

Response:
{
    "id": number,
    "user_id": "string",
    "credit_score": number,
    "created_at": "datetime",
    "updated_at": "datetime"
}
```

### Update Credit Score

```
PUT /api/credit-accounts/score
Authorization: Bearer <token>

Request:
{
    "user_id": "string",
    "points": number  // Positive for addition, negative for subtraction
}

Response:
200 OK
```

## Error Responses

- 400 Bad Request: Invalid request body or invalid operation
- 401 Unauthorized: Missing or invalid token
- 404 Not Found: User not found
- 500 Internal Server Error: Server-side error

## Architecture

The service follows a 3-layer architecture:

1. Handler Layer (API endpoints)
2. Service Layer (Business logic)
3. Repository Layer (Data access)

External service integrations:

- User Service: For user validation
- Auth Service: For token validation
