# Authentication Service (authd)

A Go-based authentication service that handles user and service-to-service authentication using JWT tokens.

## Features

- User authentication with username/password
- Service-to-service authentication using client credentials
- JWT-based access tokens (RS256)
- Refresh token support
- Token revocation
- JWKS endpoint for public key distribution

## API Endpoints

- `POST /login` - User login
- `POST /refresh` - Refresh token
- `POST /token/client` - Service-to-service token
- `POST /logout` - Revoke token
- `GET /.well-known/jwks.json` - Public keys for JWT verification

## Setup

1. Clone the repository:

```bash
git clone https://github.com/ultimate-listener/authd.git
cd authd
```

2. Create a `.env` file (optional):

```bash
PORT=8080
```

3. Install dependencies:

```bash
go mod download
```

4. Run the service:

```bash
go run main.go
```

## API Usage

### User Login

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username": "user", "password": "pass"}'
```

### Refresh Token

```bash
curl -X POST http://localhost:8080/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "your-refresh-token"}'
```

### Client Credentials

```bash
curl -X POST http://localhost:8080/token/client \
  -H "Content-Type: application/json" \
  -d '{"client_id": "client", "client_secret": "secret"}'
```

### Logout

```bash
curl -X POST http://localhost:8080/logout \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "your-refresh-token"}'
```

### Get JWKS

```bash
curl http://localhost:8080/.well-known/jwks.json
```

## Architecture

The service follows a 3-layer architecture:

1. **Handler Layer** (API/Presentation)

   - Handles HTTP requests/responses
   - Input validation
   - Error handling

2. **Service Layer** (Business Logic)

   - Authentication logic
   - Token generation and validation
   - Business rules

3. **Repository Layer** (Data Access)
   - User management
   - Client management
   - Refresh token management

## Security Features

- Stateless access tokens using JWT
- RSA 2048-bit keys for token signing
- Password hashing using bcrypt
- Token revocation support
- Refresh token rotation
- JWKS endpoint for public key distribution

## Development

The service uses in-memory storage by default. For production use, implement the repository interfaces with a persistent storage solution (e.g., PostgreSQL, Redis).
