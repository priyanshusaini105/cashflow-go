# CashFlow Go

A professional REST API for expense tracking and financial management, built with Go and designed for simplicity and performance.

## Features

- **Expense Management**: Create, read, update, and delete expense records
- **User Tracking**: Track expenses by user with authentication support
- **Database Persistence**: SQLite database for local storage (easily extensible to PostgreSQL)
- **RESTful API**: Clean and intuitive REST endpoints
- **Middleware Support**: Logging and request handling middleware
- **Error Handling**: Comprehensive error management and validation
- **Testing**: Unit tests included for reliability

## Getting Started

### Prerequisites

Before you begin, make sure you have the following installed:
- [Go](https://golang.org/dl/) (version 1.21 or higher)
- [SQLite](https://www.sqlite.org/download.html) or PostgreSQL (optional)
- Git

### Installation

1. **Clone the repository**:

```bash
git clone https://github.com/priyanshusaini105/cashflow-go.git
cd cashflow-go
```

2. **Download dependencies**:

```bash
go get ./...
```

3. **Seed the database** (optional):

```bash
./run-seed.sh
```

### Running the Application

Start the development server:

```bash
./run-start.sh
```

Or run directly:

```bash
go run cmd/server/main.go
```

You should see:

```
Listening on port: 5000 (http://localhost:5000)
```

You can configure the port using the `PORT` environment variable:

```bash
PORT=8080 go run cmd/server/main.go
```

## Project Structure

```
cashflow-go/
├── cmd/
│   └── server/           # Application entry point
├── internal/
│   └── app/
│       ├── handlers/     # HTTP request handlers
│       ├── middleware/   # HTTP middleware (logging, etc.)
│       ├── models/       # Data models
│       ├── errors/       # Error definitions
│       └── store/        # Database operations
├── db/                   # Database files and migrations
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
└── README.md            # This file
```

## API Endpoints

### Base URL
```
http://localhost:5000/api/v1
```

### Expenses

- `GET /expenses` - Get all expenses
- `POST /expenses` - Create a new expense
- `GET /expenses/:id` - Get expense by ID
- `PUT /expenses/:id` - Update an expense
- `DELETE /expenses/:id` - Delete an expense

### Users

- `GET /users` - Get all users
- `POST /users` - Create a new user
- `GET /users/:id` - Get user by ID

## Testing

Run the test suite:

```bash
go test ./...
```

Run tests with coverage:

```bash
go test -cover ./...
```

## Development

### Project Layout

- **`cmd/server/`**: Contains the main application entry point
- **`internal/app/`**: Internal application logic (handlers, models, store operations)
- **`db/`**: Database schema and seed data
- **`internal/app/middleware/`**: Request/response middleware

### Key Files

- **`go.mod`**: Dependency management
- **`.gitignore`**: Git exclusions
- **`run-start.sh`**: Startup script for development
- **`run-seed.sh`**: Database seeding script

## Technologies

- **Language**: Go 1.21+
- **Database**: SQLite (default)
- **Framework**: Gorilla Mux for routing
- **Architecture**: Clean architecture with separation of concerns

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
// Documentation updates
// Final release prep
// Documentation updates
// Final release prep
// API docs
// API docs
