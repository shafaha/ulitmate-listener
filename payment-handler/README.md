# Payment Handler System

A modular payment processing system built with Go, following a 3-layered architecture.

## Services

1. **Payment Service (Core Logic + Orchestration)**

   - Single entrypoint for payment processing
   - Handles multiple payment modes (Card, UPI, Wallet)
   - Manages transaction states
   - Implements idempotency
   - Direct gateway communication

2. **Gateway Adapter Layer**

   - Abstracts payment gateway implementations
   - Unified interface for multiple payment gateways
   - Supports easy addition of new payment gateways

3. **Transaction Store Service**

   - Manages payment records
   - Transaction CRUD operations
   - Event emission capabilities

4. **Notification Service**

   - Handles SMS/email notifications
   - OTP delivery
   - Payment confirmations

5. **Webhook Handler**
   - Processes gateway callbacks
   - Updates transaction states
   - Implements webhook security

## Project Structure

```
.
├── handler/
│   ├── payment/
│   ├── transaction/
│   ├── notification/
│   └── webhook/
├── service/
│   ├── payment/
│   ├── transaction/
│   ├── notification/
│   └── webhook/
├── store/
│   ├── payment/
│   ├── transaction/
│   └── notification/
├── db/
│   └── migration/
├── main.go
├── .env (not in repo)
└── .local.env (not in repo)
```

## Environment Setup

Copy `.env.example` to `.env` or `.local.env` and configure:

```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_NAME=payment_handler
DB_USER=postgres
DB_PASSWORD=postgres

# Payment Gateway Configurations
STRIPE_API_KEY=
RAZORPAY_KEY_ID=
RAZORPAY_KEY_SECRET=

# Notification Service
SMS_PROVIDER_API_KEY=
EMAIL_PROVIDER_API_KEY=
```

## Getting Started

1. Install dependencies:

   ```bash
   go mod download
   ```

2. Set up environment variables:

   ```bash
   cp .env.example .env
   # Edit .env with your configurations
   ```

3. Run database migrations:

   ```bash
   # TODO: Add migration commands
   ```

4. Start the server:
   ```bash
   go run main.go
   ```

## Development

- Each service follows a 3-layer architecture:

  - Handler Layer (API endpoints)
  - Service Layer (Business Logic)
  - Store Layer (Data Access)

- Use interfaces for loose coupling between layers
- Implement proper error handling and logging
- Follow idempotency patterns for payment operations
- Implement proper validation at API boundaries

## Testing

```bash
go test ./...
```

## Contributing

1. Create a feature branch
2. Make your changes
3. Run tests
4. Submit a pull request

## License

MIT
