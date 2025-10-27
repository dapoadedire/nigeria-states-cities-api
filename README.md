# Nigeria States & Cities API

A simple, fast, and reliable RESTful API providing comprehensive data about Nigerian states and cities with geographic coordinates.

## Features

  **37 Nigerian States** - All 36 states + FCT (Abuja)
- **800+ Cities** - Comprehensive city database
- **RESTful Design** - Proper resource-based endpoints
- **Geographic Coordinates** - Latitude and longitude for all locations
- **Flexible Querying** - Filter by name, get by ID, or fetch all
- **No Authentication** - Free public data access
- **CORS Enabled** - Ready for web applications
- **Fast & Lightweight** - Built with Go and PostgreSQL
- **Auto-documented** - Interactive Swagger/OpenAPI docs
- **Production Ready** - Graceful shutdown, health checks, logging

## API Endpoints

### States

| Method | Endpoint                 | Description                                |
| ------ | ------------------------ | ------------------------------------------ |
| `GET`  | `/api/states`            | Get all states with nested cities          |
| `GET`  | `/api/states?name=Lagos` | Filter states by name (case-insensitive)   |
| `GET`  | `/api/states/:id`        | Get a specific state by ID with its cities |
| `GET`  | `/api/states/:id/cities` | Get all cities for a specific state        |

### Cities

| Method | Endpoint          | Description                    |
| ------ | ----------------- | ------------------------------ |
| `GET`  | `/api/cities`     | Get all cities (with state_id) |
| `GET`  | `/api/cities/:id` | Get a specific city by ID      |

### System

| Method | Endpoint        | Description                            |
| ------ | --------------- | -------------------------------------- |
| `GET`  | `/api/health`   | Health check with database status      |
| `GET`  | `/api/metadata` | API statistics (total states & cities) |
| `GET`  | `/ping`         | Simple heartbeat endpoint              |
| `GET`  | `/swagger/*`    | Interactive API documentation          |

### Admin

| Method | Endpoint          | Description                               |
| ------ | ----------------- | ----------------------------------------- |
| `POST` | `/api/admin/sync` | Sync data from GitHub source (admin only) |

## Quick Start Examples

### Get All States

```bash
curl http://localhost:8080/api/states
```

**Response:**

```json
[
  {
    "id": 25,
    "name": "Lagos",
    "state_code": "LA",
    "latitude": "6.52437930",
    "longitude": "3.37920570",
    "cities": [
      {
        "id": 350,
        "name": "Ikeja",
        "latitude": "6.59680000",
        "longitude": "3.34110000"
      }
    ]
  }
]
```

### Filter States by Name

```bash
curl "http://localhost:8080/api/states?name=Lagos"
```

### Get Specific State

```bash
curl http://localhost:8080/api/states/25
```

### Get Cities for a State

```bash
curl http://localhost:8080/api/states/25/cities
```

### Get All Cities

```bash
curl http://localhost:8080/api/cities
```

### Get Specific City

```bash
curl http://localhost:8080/api/cities/350
```

## Installation & Setup

### Prerequisites

- **Go** 1.21 or higher
- **PostgreSQL** 14 or higher
- **Make** (optional, but recommended)

### Local Development Setup

#### 1. Clone the Repository

```bash
git clone https://github.com/dapoadedire/nigeria-states-cities-api.git
cd nigeria-states-cities-api
```

#### 2. Set Up Database

Start PostgreSQL using Docker Compose:

```bash
make db-up
```

Or manually create a database:

```sql
CREATE DATABASE nigeria_states_cities_db;
```

#### 3. Configure Environment Variables

Create a `.env` file in the root directory:

```bash
# Server Configuration
ADDR=:8080
GO_ENV=development

# Database Configuration
DB_ADDR=postgres://postgres:postgres@localhost:5432/nigeria_states_cities_db?sslmode=disable
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=25
DB_MAX_IDLE_TIME=15m

# Timeouts
READ_TIMEOUT=5s
WRITE_TIMEOUT=10s
IDLE_TIMEOUT=120s
```

#### 4. Install Dependencies

```bash
go mod download
```

#### 5. Run the Application

The application will automatically run migrations on startup.

**Using Make:**

```bash
make run
```

**Using Go directly:**

```bash
go run cmd/api/*.go
```

**With hot-reload (development):**

```bash
make dev
```

The API will be available at **`http://localhost:8080`**

## Docker Setup

### Using Docker Compose (Recommended)

```bash
# Start PostgreSQL database
make db-up

# Run the application
make run
```

### Full Docker Setup

```bash
# Build and run everything
docker-compose up --build

# Run in background
docker-compose up -d

# View logs
docker-compose logs -f

# Stop everything
docker-compose down
```

## Available Make Commands

### Development

```bash
make run              # Run the application
make dev              # Run with hot-reload (Air)
make build            # Build binary
make install-tools    # Install development tools
```

### Database

```bash
make db-up            # Start PostgreSQL
make db-down          # Stop PostgreSQL
make db-restart       # Restart PostgreSQL
make db-logs          # View database logs
make db-shell         # Connect to database shell
```

### Code Quality

```bash
make fmt              # Format code
make vet              # Run go vet
make lint             # Run golangci-lint
make security-check   # Run gosec
```

### Documentation

```bash
make swagger          # Generate Swagger docs
```

### Maintenance

```bash
make deps             # Download dependencies
make tidy             # Clean go.mod
make clean            # Remove build artifacts
```

## Response Formats

### State Object (with nested cities)

```json
{
  "id": 25,
  "name": "Lagos",
  "state_code": "LA",
  "latitude": "6.52437930",
  "longitude": "3.37920570",
  "cities": [
    {
      "id": 350,
      "name": "Ikeja",
      "latitude": "6.59680000",
      "longitude": "3.34110000"
    },
    {
      "id": 351,
      "name": "Lekki",
      "latitude": "6.44960000",
      "longitude": "3.57480000"
    }
  ]
}
```

### City Object

```json
{
  "id": 350,
  "name": "Ikeja",
  "state_id": 25,
  "latitude": "6.59680000",
  "longitude": "3.34110000"
}
```

### Error Response

```json
{
  "error": "Not found",
  "message": "State not found"
}
```

### Health Check Response

```json
{
  "status": "available",
  "environment": "development",
  "timestamp": "2025-10-27T10:30:00Z"
}
```

### Metadata Response

```json
{
  "total_states": 37,
  "total_cities": 805,
  "last_updated": "2025-10-27"
}
```

## Configuration

All configuration is done via environment variables. Create a `.env` file:

```env
# Server Configuration
ADDR=:8080                    # Server address
GO_ENV=development            # Environment: development, production

# Database Configuration
DB_ADDR=postgres://user:password@localhost:5432/nigeria_states_cities_db?sslmode=disable
DB_MAX_OPEN_CONNS=25          # Maximum open database connections
DB_MAX_IDLE_CONNS=25          # Maximum idle database connections
DB_MAX_IDLE_TIME=15m          # Maximum idle time for connections

# Timeouts
READ_TIMEOUT=5s               # HTTP read timeout
WRITE_TIMEOUT=10s             # HTTP write timeout
IDLE_TIMEOUT=120s             # HTTP idle timeout
```

## Use Cases

- **Form Dropdowns** - State and city selection in forms
- **Address Validation** - Verify Nigerian addresses
- **Location Services** - Get geographic coordinates
- **Data Enrichment** - Add location data to your applications
- **Mapping Applications** - Plot Nigerian locations on maps
- **Analytics** - Regional data analysis and reporting
- **Educational Projects** - Learn about Nigerian geography

## Usage Examples

### JavaScript/Fetch

```javascript
// Get all states
fetch("http://localhost:8080/api/states")
  .then((response) => response.json())
  .then((data) => console.log(data))
  .catch((error) => console.error("Error:", error));

// Get specific state
fetch("http://localhost:8080/api/states/25")
  .then((response) => response.json())
  .then((state) => console.log(state.name, state.cities))
  .catch((error) => console.error("Error:", error));

// Filter by name
fetch("http://localhost:8080/api/states?name=Lagos")
  .then((response) => response.json())
  .then((data) => console.log(data))
  .catch((error) => console.error("Error:", error));
```

### React Component

```jsx
import React, { useEffect, useState } from "react";

function StateSelector() {
  const [states, setStates] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetch("http://localhost:8080/api/states")
      .then((res) => res.json())
      .then((data) => {
        setStates(data);
        setLoading(false);
      });
  }, []);

  if (loading) return <div>Loading...</div>;

  return (
    <select>
      <option value="">Select a state</option>
      {states.map((state) => (
        <option key={state.id} value={state.id}>
          {state.name}
        </option>
      ))}
    </select>
  );
}
```

### Python

```python
import requests

# Get all states
response = requests.get('http://localhost:8080/api/states')
states = response.json()

# Get cities for Lagos
response = requests.get('http://localhost:8080/api/states/25/cities')
cities = response.json()

for city in cities:
    print(f"{city['name']}: {city['latitude']}, {city['longitude']}")
```

### cURL

```bash
# Health check
curl http://localhost:8080/api/health

# Get metadata
curl http://localhost:8080/api/metadata

# Get all cities
curl http://localhost:8080/api/cities

# Get specific city
curl http://localhost:8080/api/cities/350
```

## Interactive API Documentation

Once the server is running, access the interactive Swagger documentation at:

**http://localhost:8080/swagger/index.html**

The Swagger UI allows you to:

- Explore all available endpoints
- View request/response schemas
- Test API calls directly from the browser
- See example responses

To regenerate documentation after code changes:

```bash
make swagger
```

## Project Structure

```
nigeria-states-cities-api/
├── cmd/
│   └── api/              # Application entry point
│       ├── main.go       # Main application & config
│       ├── api.go        # Server setup & routing
│       ├── states.go     # State handlers
│       ├── health.go     # Health check handler
│       ├── metadata.go   # Metadata handler
│       ├── refresh.go    # Admin sync handler
│       └── errors.go     # Error handlers & helpers
├── internal/
│   ├── db/              # Database connection & setup
│   │   └── db.go
│   ├── env/             # Environment variable helpers
│   │   └── env.go
│   ├── store/           # Data access layer
│   │   ├── storage.go   # Storage interfaces
│   │   └── cities.go    # State & City models/queries
│   ├── sync/            # GitHub data sync service
│       └── github.go
├── migrations/          # Database migration files
│   ├── 001_create_states_table.sql
│   ├── 002_create_cities_table.sql
│   └── fs.go
├── docs/                # Auto-generated Swagger docs
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── docker-compose.yml   # Docker Compose configuration
├── Makefile            # Build and development commands
├── go.mod              # Go module dependencies
├── go.sum              # Dependency checksums
├── .env                # Environment variables (create this)
└── README.md           # This file
```

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

## Development Workflow

1. **Make changes** to code
2. **Format code**: `make fmt`
3. **Check for issues**: `make vet`
4. **Run linter**: `make lint` (if golangci-lint installed)
5. **Update docs**: `make swagger`
6. **Test changes**: Run the server with `make dev`
7. **Commit changes**

## Performance

- **Fast Response Times** - Typical response < 10ms
- **Connection Pooling** - Efficient database connections
- **Lightweight** - Binary size ~15MB
- **Concurrent** - Handles multiple requests efficiently
- **Low Memory** - ~20-30MB memory footprint

## Contributing

Contributions are welcome! Whether it's bug fixes, new features, or documentation improvements.

### How to Contribute

1. **Fork** the repository
2. **Clone** your fork: `git clone https://github.com/yourusername/nigeria-states-cities-api.git`
3. **Create a branch**: `git checkout -b feature/amazing-feature`
4. **Make your changes** and commit: `git commit -m 'Add amazing feature'`
5. **Push** to your fork: `git push origin feature/amazing-feature`
6. **Open a Pull Request** with a clear description

### Contribution Guidelines

- Follow Go best practices and conventions
- Add tests for new features
- Update documentation as needed
- Run `make fmt` and `make vet` before committing
- Keep commits focused and write clear commit messages
- Update Swagger docs if API changes: `make swagger`

### Reporting Issues

Found a bug or have a feature request? [Open an issue](https://github.com/dapoadedire/nigeria-states-cities-api/issues) with:

- Clear description of the problem/feature
- Steps to reproduce (for bugs)
- Expected vs actual behavior
- Your environment (OS, Go version, etc.)

## License

This project is licensed under the MIT License.

## Acknowledgments

- Data sourced from [countries-states-cities-database](https://github.com/dr5hn/countries-states-cities-database)
- Built with [Gin Web Framework](https://github.com/gin-gonic/gin)
- Database: PostgreSQL

## Contact

- GitHub: [@dapoadedire](https://github.com/dapoadedire)
- Issues: [GitHub Issues](https://github.com/dapoadedire/nigeria-states-cities-api/issues)


## Security

- Environment-based configuration (no hardcoded secrets)
- Input validation on all endpoints
- SQL injection protection via prepared statements
- CORS properly configured
- Graceful error handling (no sensitive data in errors)
- Health checks don't expose sensitive information

**Note**: Admin endpoints (`/api/admin/*`) should be protected with authentication in production.

## Deployment

### Environment Preparation

1. Set `GO_ENV=production`
2. Use a production PostgreSQL database
3. Set appropriate timeout values
4. Enable SSL for database connections (`sslmode=require`)
5. Configure proper logging

### Recommended Setup

- **Platform**: Any cloud provider (AWS, GCP, Azure, DigitalOcean)
- **Container**: Docker with docker-compose
- **Database**: Managed PostgreSQL service
- **Reverse Proxy**: Nginx or Caddy
- **Monitoring**: Prometheus + Grafana (optional)

## Troubleshooting

### Database Connection Issues

```bash
# Check if PostgreSQL is running
make db-logs

# Restart database
make db-restart

# Verify connection string in .env
```

### Port Already in Use

```bash
# Change ADDR in .env to use a different port
ADDR=:8081
```

### Swagger Docs Not Updating

```bash
# Regenerate documentation
make swagger

# Restart the server
make run
```

## Status Codes

| Code | Description                                      |
| ---- | ------------------------------------------------ |
| 200  | Success - Request completed successfully         |
| 400  | Bad Request - Invalid input (e.g., invalid ID)   |
| 404  | Not Found - Resource doesn't exist               |
| 500  | Internal Server Error - Server-side error        |
| 503  | Service Unavailable - Database connection failed |

## Related Projects

- [Countries States Cities Database](https://github.com/dr5hn/countries-states-cities-database) - Source of geographic data
- [Gin Web Framework](https://github.com/gin-gonic/gin) - HTTP framework used
- [PostgreSQL](https://www.postgresql.org/) - Database system

## Show Your Support

If you find this project useful, please consider:

- Starring the repository
- Reporting bugs
- Suggesting new features
- Contributing code
- Sharing with others

---

Made with love for Nigerian developers by [@dapoadedire](https://github.com/dapoadedire)

License: MIT
