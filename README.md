# User Age API

A RESTful API built with Go that manages user data and provides dynamic age calculation.

## Project Structure

```
├── cmd/
│   └── api/           # Application entrypoints
├── internal/          # Private application code
├── config/            # Configuration management
├── db/
│   ├── migrations/    # Database migration files
│   ├── queries/       # SQLC query files
│   └── sqlc.yaml      # SQLC configuration
├── go.mod             # Go module definition
├── .env.example       # Environment variables template
└── README.md          # Project documentation
```

## Dependencies

- **Fiber v2**: Web framework for HTTP server
- **SQLC**: Type-safe SQL code generation
- **Zap**: Structured logging
- **Validator**: Input validation
- **lib/pq**: PostgreSQL driver

## Configuration

Copy `.env.example` to `.env` and configure your environment variables:

```bash
cp .env.example .env
```

## How to Run the User Age API Locally

### Prerequisites

- **Go 1.21+** installed
- **Docker** installed and running
- **PostgreSQL** (via Docker)

### Step-by-Step Instructions

#### 1. Clone and Setup Project

```bash
# Clone the repository (if not already done)
git clone <repository-url>
cd user-age-api

# Install dependencies
go mod tidy
```

#### 2. Start PostgreSQL Database

```bash
# Start PostgreSQL container
docker run --name user-age-postgres \
  -e POSTGRES_PASSWORD=yourpassword \
  -e POSTGRES_DB=user_age_api \
  -p 5432:5432 \
  -d postgres:15
```

**For Windows PowerShell:**
```powershell
docker run --name user-age-postgres -e POSTGRES_PASSWORD=yourpassword -e POSTGRES_DB=user_age_api -p 5432:5432 -d postgres:15
```

#### 3. Configure Environment Variables

Create a `.env` file or set environment variables:

```bash
# Copy the example environment file
cp .env.example .env
```

Update the `.env` file with your configuration:
```env
# Server Configuration
SERVER_HOST=localhost
SERVER_PORT=8080

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=user_age_api
DB_SSL_MODE=disable

# Logging Configuration
LOG_LEVEL=info
LOG_MODE=development
```

#### 4. Build and Run the API

**Option A: Using go run**
```bash
go run ./cmd/api
```

**Option B: Build and run executable**
```bash
# Build the application
go build -o api ./cmd/api

# Run the executable
./api
```

**For Windows PowerShell:**
```powershell
# Build
go build -o api.exe ./cmd/api

# Set environment variables and run
$env:DB_PASSWORD="yourpassword"
$env:DB_NAME="user_age_api"
$env:DB_USER="postgres"
$env:DB_HOST="localhost"
$env:DB_PORT="5432"
$env:SERVER_HOST="localhost"
$env:SERVER_PORT="8080"
$env:LOG_LEVEL="info"
$env:LOG_MODE="development"
.\api.exe
```

#### 5. Verify the API is Running

The API will start on `http://localhost:8080`. You should see logs indicating:
- Database connection established
- Server starting on localhost:8080

Test the health endpoint:
```bash
curl http://localhost:8080/api/v1/health
```

**Expected response:**
```json
{
  "status": "ok",
  "message": "User Age API is running"
}
```

### API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/health` | Health check |
| POST | `/api/v1/users` | Create a new user |
| GET | `/api/v1/users` | Get all users |
| GET | `/api/v1/users/:id` | Get user by ID |
| PUT | `/api/v1/users/:id` | Update user |
| DELETE | `/api/v1/users/:id` | Delete user |

### API Usage Examples

#### Create User
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "dob": "1990-05-15"}'
```

**PowerShell:**
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users" -Method POST -ContentType "application/json" -Body '{"name": "John Doe", "dob": "1990-05-15"}'
```

**Response:**
```json
{
  "id": 1,
  "name": "John Doe",
  "dob": "1990-05-15T00:00:00Z",
  "age": 34
}
```

#### Get All Users
```bash
curl http://localhost:8080/api/v1/users
```

**PowerShell:**
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/users" -Method GET
```

#### Get User by ID
```bash
curl http://localhost:8080/api/v1/users/1
```

#### Update User
```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "John Updated", "dob": "1990-05-15"}'
```

#### Delete User
```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

### Features

✅ **Database Connection** - PostgreSQL with connection pooling  
✅ **Auto Migrations** - Database schema created automatically  
✅ **Age Calculation** - Dynamic age calculation from date of birth  
✅ **CRUD Operations** - Create, Read, Update, Delete users  
✅ **Input Validation** - Request validation with proper error messages  
✅ **Structured Logging** - Comprehensive logging with Uber Zap  
✅ **Error Handling** - Proper HTTP status codes and error responses  
✅ **Graceful Shutdown** - Clean shutdown on SIGINT/SIGTERM  

### Troubleshooting

#### Port Already in Use
If you get a "port already in use" error:
```bash
# Check what's using port 5432
docker ps

# Stop existing PostgreSQL containers
docker stop <container-name>
docker rm <container-name>
```

#### Database Connection Issues
- Ensure PostgreSQL container is running: `docker ps`
- Check container logs: `docker logs user-age-postgres`
- Verify environment variables are set correctly

#### Build Issues
- Ensure Go 1.21+ is installed: `go version`
- Run `go mod tidy` to install dependencies
- Check for any missing imports or syntax errors

### Development

This project follows Go standard project layout and clean architecture principles.

#### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/services
```

#### Code Generation
This project uses SQLC for type-safe database operations:
```bash
# Generate database code (if queries are modified)
sqlc generate
```