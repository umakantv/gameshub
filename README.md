# GamesHub

A common backend service for managing multiple games with API key authentication. Built with Go, SQLite, and Gorilla Mux.

## Features

- **Game Management**: Create and manage games with auto-generated API credentials
- **API Key Authentication**: Secure endpoints using API key and secret pairs
- **SQLite Database**: Lightweight, file-based data persistence
- **Environment Configuration**: Configure via `.env` file

## Project Structure

```
gameshub/
├── .env                          # Configuration file
├── go.mod                        # Go module definition
├── main.go                       # Application entry point
└── internal/
    ├── config/
    │   └── config.go             # Environment configuration loader
    ├── database/
    │   └── database.go           # SQLite database operations
    ├── handlers/
    │   └── game.go               # HTTP handlers for game endpoints
    ├── middleware/
    │   └── auth.go               # API key authentication middleware
    ├── models/
    │   └── game.go               # Data models
    └── utils/
        └── crypto.go             # API key/secret generation utilities
```

## Prerequisites

- Go 1.21 or higher
- SQLite3 (for the database driver)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd gameshub
```

2. Install dependencies:
```bash
go mod tidy
```

3. Build the application:
```bash
go build -o gameshub .
```

## Configuration

Create a `.env` file in the project root (or use the existing one):

```bash
DATABASE_PATH=gameshub.db    # Path to SQLite database file
SERVER_PORT=8080             # HTTP server port
```

## Running the Server

```bash
./gameshub
```

The server will start on the configured port (default: 8080).

## API Documentation

### Authentication

Most endpoints require authentication using API credentials. Include the credentials in the `Authorization` header:

```
Authorization: Bearer <API_KEY>:<API_SECRET>
```

### Endpoints

#### Create a Game (Public)

Creates a new game with auto-generated API credentials.

```http
POST /game
Content-Type: application/json
```

**Request Body:**
```json
{
  "name": "My Awesome Game"
}
```

**Response:**
```json
{
  "id": 1,
  "name": "My Awesome Game",
  "api_key": "1koduyhH3HECob_oIa9TWgBHH3KX8L4N",
  "api_secret": "hBm8B_g2eDrpvIhrAy9YQRIjDu9kBgnYyZH-ma7eFdj4WOvIBk4iPe2iUZdcU8Or",
  "created_at": "2026-03-24T20:10:35.004503386Z"
}
```

**Status Codes:**
- `201 Created` - Game created successfully
- `400 Bad Request` - Missing or invalid request body
- `500 Internal Server Error` - Server error

---

#### Get All Games (Authenticated)

Returns a list of all games.

```http
GET /games
Authorization: Bearer <API_KEY>:<API_SECRET>
```

**Response:**
```json
[
  {
    "id": 1,
    "name": "My Awesome Game",
    "api_key": "1koduyhH3HECob_oIa9TWgBHH3KX8L4N",
    "api_secret": "hBm8B_g2eDrpvIhrAy9YQRIjDu9kBgnYyZH-ma7eFdj4WOvIBk4iPe2iUZdcU8Or",
    "created_at": "2026-03-24T20:10:35.004503386Z"
  }
]
```

**Status Codes:**
- `200 OK` - Success
- `401 Unauthorized` - Missing or invalid credentials

---

#### Get Game by ID (Authenticated)

Returns a specific game by its ID.

```http
GET /game/{id}
Authorization: Bearer <API_KEY>:<API_SECRET>
```

**Response:**
```json
{
  "id": 1,
  "name": "My Awesome Game",
  "api_key": "1koduyhH3HECob_oIa9TWgBHH3KX8L4N",
  "api_secret": "hBm8B_g2eDrpvIhrAy9YQRIjDu9kBgnYyZH-ma7eFdj4WOvIBk4iPe2iUZdcU8Or",
  "created_at": "2026-03-24T20:10:35.004503386Z"
}
```

**Status Codes:**
- `200 OK` - Success
- `401 Unauthorized` - Missing or invalid credentials
- `404 Not Found` - Game not found

---

#### Get Current Game (Authenticated)

Returns the game associated with the provided API credentials.

```http
GET /game/me
Authorization: Bearer <API_KEY>:<API_SECRET>
```

**Response:**
```json
{
  "id": 1,
  "name": "My Awesome Game",
  "api_key": "1koduyhH3HECob_oIa9TWgBHH3KX8L4N",
  "api_secret": "hBm8B_g2eDrpvIhrAy9YQRIjDu9kBgnYyZH-ma7eFdj4WOvIBk4iPe2iUZdcU8Or",
  "created_at": "2026-03-24T20:10:35.004503386Z"
}
```

**Status Codes:**
- `200 OK` - Success
- `401 Unauthorized` - Missing or invalid credentials

---

#### Delete Game (Authenticated)

Deletes a game by its ID.

```http
DELETE /game/{id}
Authorization: Bearer <API_KEY>:<API_SECRET>
```

**Response:**
```json
{
  "message": "game deleted successfully"
}
```

**Status Codes:**
- `200 OK` - Game deleted successfully
- `401 Unauthorized` - Missing or invalid credentials
- `404 Not Found` - Game not found

## Usage Examples

### 1. Create a Game

```bash
curl -X POST http://localhost:8080/game \
  -H "Content-Type: application/json" \
  -d '{"name": "Super Mario"}'
```

Save the `api_key` and `api_secret` from the response for subsequent requests.

### 2. Use the API Credentials

```bash
# Get all games
curl -X GET http://localhost:8080/games \
  -H "Authorization: Bearer YOUR_API_KEY:YOUR_API_SECRET"

# Get current game
curl -X GET http://localhost:8080/game/me \
  -H "Authorization: Bearer YOUR_API_KEY:YOUR_API_SECRET"

# Get specific game
curl -X GET http://localhost:8080/game/1 \
  -H "Authorization: Bearer YOUR_API_KEY:YOUR_API_SECRET"

# Delete a game
curl -X DELETE http://localhost:8080/game/1 \
  -H "Authorization: Bearer YOUR_API_KEY:YOUR_API_SECRET"
```

## Error Responses

All error responses are returned as JSON:

```json
{
  "error": "error message"
}
```

Common error messages:
- `"missing authorization header"` - No Authorization header provided
- `"invalid authorization format"` - Authorization header doesn't start with "Bearer "
- `"invalid credentials format, expected api_key:api_secret"` - Credentials not in correct format
- `"invalid credentials"` - API key or secret is incorrect
- `"name is required"` - POST /game request missing name field
- `"game not found"` - Requested game ID doesn't exist

## Database Schema

### games table

| Column      | Type      | Description                          |
|-------------|-----------|--------------------------------------|
| id          | INTEGER   | Primary key, auto-increment          |
| name        | TEXT      | Game name                            |
| api_key     | TEXT      | Unique API key for authentication    |
| api_secret  | TEXT      | API secret for authentication        |
| created_at  | DATETIME  | Timestamp when game was created      |

## Development

### Adding New Endpoints

1. Add your handler function in `internal/handlers/`
2. Register the route in `main.go`
3. Apply `authMiddleware` for protected routes

### Regenerating API Credentials

API keys and secrets are generated using cryptographic random bytes. They are:
- 32 characters long for API keys
- 64 characters long for API secrets
- URL-safe base64 encoded

## License

[Your License Here]
