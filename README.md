# Signup Service

Authentication and user onboarding service for Hush platform.

## Overview

**Purpose:** User authentication and onboarding (candidate, company, recruiter)
**Language:** Go
**Framework:** Gin
**Port:** 8000 (HTTP), 50051 (gRPC)
**Database:** MongoDB (user profiles) + Supabase (auth only)

## Features

- ✅ Candidate signup
- ✅ Company signup
- ✅ Recruiter signup (via invitation)
- ✅ Login/Logout
- ✅ JWT token generation & validation
- ✅ Password management (forgot, reset, setup)
- ✅ Get current user info

## Project Structure

```
signup-service/
├── main.go                          # Entry point
├── pkg/
│   ├── routes/auth/                 # HTTP route handlers
│   ├── services/auth/               # Business logic
│   ├── models/user/m_user/          # MongoDB user model
│   ├── dto/{common,auth}/           # Request/Response DTOs
│   ├── configs/{mongo,supabase}/    # Database configs
│   ├── grpc/handlers/               # gRPC handlers
│   ├── proto/auth/                  # Proto files
│   ├── consts/                      # Constants
│   └── services/utils/              # Utilities (logger, jwt, exception)
├── .env                             # Environment variables
├── go.mod                           # Go dependencies
└── README.md
```

## Setup

### 1. Install Dependencies

```bash
cd signup-service
go mod download
```

### 2. Configure Environment

Copy `.env` and update values:

```env
# App
APP_PORT=8000
ENVIRONMENT=dev

# MongoDB
MONGODB_URI=mongodb://localhost:27017
MONGO_DB=hush

# Supabase (Auth only)
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_KEY=your-service-role-key
SUPABASE_JWT_SECRET=your-jwt-secret

# gRPC
GRPC_PORT=50051

# JWT
JWT_SECRET=your-jwt-secret-key
JWT_EXPIRY=24h
```

### 3. Run Service

```bash
go run main.go
```

Or build and run:

```bash
go build -o signup-service
./signup-service
```

## API Routes

### Authentication Routes (`/auth/v1`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/auth/v1/signup/candidate` | Candidate signup |
| POST | `/auth/v1/signup/company` | Company signup |
| POST | `/auth/v1/signup/recruiter/:token` | Recruiter signup (with invitation) |
| POST | `/auth/v1/login` | Login |
| POST | `/auth/v1/logout` | Logout |
| POST | `/auth/v1/refresh` | Refresh access token |
| POST | `/auth/v1/forgot-password` | Request password reset |
| POST | `/auth/v1/reset-password` | Reset password |
| GET | `/auth/v1/me` | Get current user |

### Password Setup Routes (`/setup/v1`)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/setup/v1/validate-token/:token` | Validate setup token |
| POST | `/setup/v1/password` | Set password |

### Health Check

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Service health check |

## API Examples

### Signup Candidate

```bash
curl -X POST http://localhost:8000/auth/v1/signup/candidate \
  -H "Content-Type: application/json" \
  -d '{
    "email": "candidate@example.com",
    "password": "password123",
    "firstName": "John",
    "lastName": "Doe",
    "phone": "+1234567890"
  }'
```

**Response:**

```json
{
  "payload": {
    "accessToken": "eyJhbGci...",
    "refreshToken": "",
    "user": {
      "id": "507f1f77bcf86cd799439011",
      "email": "candidate@example.com",
      "firstName": "John",
      "lastName": "Doe",
      "role": "candidate"
    }
  },
  "status": {
    "msg": "",
    "error": false
  }
}
```

### Login

```bash
curl -X POST http://localhost:8000/auth/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "candidate@example.com",
    "password": "password123"
  }'
```

### Get Current User

```bash
curl -X GET http://localhost:8000/auth/v1/me \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Database Schema

### MongoDB (`users` collection)

```javascript
{
  _id: ObjectId("..."),
  supabase_user_id: "uuid-from-supabase",
  email: "user@example.com",
  first_name: "John",
  last_name: "Doe",
  role: "candidate",  // candidate, recruiter, company, hush_admin
  phone: "+1234567890",
  profile_completed: false,
  is_active: true,
  created_at: ISODate("..."),
  updated_at: ISODate("...")
}
```

### Supabase (`user_infos` table - minimal)

```sql
CREATE TABLE user_infos (
    id UUID PRIMARY KEY,              -- Supabase auth.users.id
    email VARCHAR UNIQUE NOT NULL,
    role VARCHAR NOT NULL,
    mongo_id VARCHAR,                 -- MongoDB users._id
    password_setup_token VARCHAR,
    password_setup_token_expires TIMESTAMPTZ,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now()
);
```

## Development

### Run Tests

```bash
go test ./...
```

### Format Code

```bash
go fmt ./...
```

### Lint

```bash
golangci-lint run
```

## Docker

### Build

```bash
docker build -t signup-service .
```

### Run

```bash
docker run -p 8000:8000 --env-file .env signup-service
```

## gRPC (Coming Soon)

gRPC server will run on port 50051 for inter-service communication.

**Services:**
- `ValidateToken(token)` - Validate JWT
- `GetUser(user_id)` - Get user info
- `CreateCandidateAccount(email, name)` - Create candidate (called by candidate-service)

## License

MIT

## Support

For issues or questions, contact the development team.
