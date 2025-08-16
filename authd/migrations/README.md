# Database Migrations

This directory contains database migrations for the authentication service. We use [golang-migrate](https://github.com/golang-migrate/migrate) for managing migrations.

## Migration Files

- `000001_create_clients_table.up.sql`: Creates the `clients` table for storing OAuth client credentials
- `000001_create_clients_table.down.sql`: Drops the `clients` table
- `000002_create_refresh_tokens_table.up.sql`: Creates the `refresh_tokens` table for storing refresh tokens
- `000002_create_refresh_tokens_table.down.sql`: Drops the `refresh_tokens` table

## Running Migrations

1. Install golang-migrate:

   ```bash
   # Windows
   scoop install migrate
   # or
   choco install migrate

   # MacOS
   brew install golang-migrate

   # Linux
   curl -L https://github.com/golang-migrate/migrate/releases/download/v4.16.2/migrate.linux-amd64.tar.gz | tar xvz
   mv migrate.linux-amd64 /usr/local/bin/migrate
   ```

2. Run migrations:

   ```bash
   # Apply all migrations
   migrate -database "${DATABASE_URL}" -path migrations up

   # Revert last migration
   migrate -database "${DATABASE_URL}" -path migrations down 1

   # Revert all migrations
   migrate -database "${DATABASE_URL}" -path migrations down
   ```

## Database Schema

### clients

- `id` (UUID, PK): Unique identifier for the client
- `client_id` (VARCHAR): OAuth client ID used for authentication
- `client_secret` (VARCHAR): OAuth client secret used for authentication
- `name` (VARCHAR): Human-readable name for the client
- `created_at` (TIMESTAMP): When the client was created

### refresh_tokens

- `id` (UUID, PK): Unique identifier for the refresh token
- `user_id` (UUID): ID of the user this refresh token belongs to
- `token` (VARCHAR): The actual refresh token string
- `expires_at` (TIMESTAMP): When this refresh token expires
- `created_at` (TIMESTAMP): When this refresh token was created
- `revoked_at` (TIMESTAMP, nullable): When this refresh token was revoked (if it was)
