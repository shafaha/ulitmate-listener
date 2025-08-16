# Database Migrations

This folder contains database migrations for the user service. We use the `golang-migrate` tool for managing migrations.

## Migration Files

- `000001_create_users_table.up.sql`: Creates the users table with necessary indexes and triggers
- `000001_create_users_table.down.sql`: Drops the users table and related objects

## How to Run Migrations

1. Install golang-migrate:

```bash
# MacOS
brew install golang-migrate

# Windows (using scoop)
scoop install migrate

# Linux
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.15.2/migrate.linux-amd64.tar.gz | tar xvz
mv migrate.linux-amd64 /usr/local/bin/migrate
```

2. Run migrations:

```bash
# Apply all migrations
migrate -database "postgres://username:password@localhost:5432/dbname?sslmode=disable" -path migrations up

# Rollback all migrations
migrate -database "postgres://username:password@localhost:5432/dbname?sslmode=disable" -path migrations down

# Apply specific number of migrations
migrate -database "postgres://username:password@localhost:5432/dbname?sslmode=disable" -path migrations up N

# Rollback specific number of migrations
migrate -database "postgres://username:password@localhost:5432/dbname?sslmode=disable" -path migrations down N
```

## Creating New Migrations

To create a new migration:

```bash
migrate create -ext sql -dir migrations -seq name_of_migration
```

This will create two files:

- `NNNNNN_name_of_migration.up.sql`
- `NNNNNN_name_of_migration.down.sql`

## Migration Details

### Users Table

- `id`: Auto-incrementing primary key
- `email`: Unique email address with index for fast lookups
- `password`: Hashed password
- `name`: User's name
- `created_at`: Timestamp of creation (auto-set)
- `updated_at`: Timestamp of last update (auto-updated via trigger)

### Automatic Timestamps

- `created_at` is set automatically on insert
- `updated_at` is updated automatically on each update using a trigger

### Indexes

- `idx_users_email`: Index on email field for faster lookups and unique constraint enforcement
