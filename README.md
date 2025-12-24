# ReadyDish Backend

A Go backend application for ReadyDish with PostgreSQL database support.

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher

## Setup

### 1. Install Dependencies

```bash
go mod download
```

### 2. Database Setup

1. Create a PostgreSQL database:

```sql
CREATE DATABASE readydish;
```

2. Create a `.env` file in the root directory:

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password_here
DB_NAME=readydish
DB_SSLMODE=disable

# Server Configuration
SERVER_PORT=8080
```

3. Update the `.env` file with your PostgreSQL credentials.

### 3. Run the Application

```bash
go run cmd/main.go
```

## Project Structure

```
readydish-backend/
├── cmd/                    # Application entry point
├── initiator/              # Application initialization and dependency injection
│   ├── config.go          # Configuration management
│   ├── postgres.go        # PostgreSQL connection pool
│   └── ...
├── internal/
│   ├── storage/
│   │   └── persistance/   # Database persistence layer
│   ├── service/           # Business logic layer
│   └── handler/           # HTTP handlers
└── platform/
    └── logger/            # Logging utilities
```

## Database Connection

The application uses `pgx/v5` for PostgreSQL connectivity with connection pooling:

- **Max Connections**: 25
- **Min Connections**: 5
- **Connection Lifetime**: 5 minutes
- **Idle Timeout**: 1 minute
- **Health Check Period**: 1 minute

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | *required* |
| `DB_NAME` | Database name | `readydish` |
| `DB_SSLMODE` | SSL mode | `disable` |
| `SERVER_PORT` | Server port | `8080` |

## Development

The persistence layer is structured with separate persistence types for:
- `UserPersistence` - User data operations
- `DishPersistence` - Dish data operations
- `OrderPersistence` - Order data operations
- `CartPersistence` - Cart data operations

Each persistence type receives the database connection pool and can be extended with specific database operations.

## API Documentation

For detailed API documentation including all endpoints, request/response formats, authentication, and examples, see [API_DOCUMENTATION.md](./API_DOCUMENTATION.md).

## Database Migrations

The application automatically runs database migrations on startup. The migration system:
- Creates all necessary tables (users, dishes, orders, order_items, cart, password_resets)
- Tracks executed migrations to prevent duplicates
- Runs idempotently - safe to run multiple times

Migrations are defined in `internal/storage/migration/migration.go`.

