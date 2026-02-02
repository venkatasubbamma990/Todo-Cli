# Todo CRUD CLI

A Todo CRUD application built with **Go**, **Gin** (HTTP API), and **MongoDB**. It consists of a REST API server and a CLI client to manage todos from the terminal.

## Prerequisites

- Go 1.21+
- MongoDB (local or remote instance)

## Project structure

```
.
├── cmd/
│   ├── server/          # Gin API server
│   │   └── main.go
│   └── cli/             # CLI client
│       └── main.go
├── internal/
│   ├── model/           # Todo model & DTOs
│   ├── repository/      # MongoDB CRUD
│   ├── handler/         # Gin HTTP handlers
│   └── router/          # Gin routes
├── Dockerfile           # Multi-stage build for API
├── docker-compose.yml   # API + MongoDB stack
├── .dockerignore
├── go.mod
└── README.md
```

## Setup

1. **Install dependencies**

   ```bash
   go mod tidy
   ```

2. **Environment (optional)**

   - `MONGODB_URI` – MongoDB connection string (default: `mongodb://localhost:27017`)
   - `MONGODB_DB` – Database name (default: `tododb`)
   - `PORT` – API server port (default: `8080`)

## Run the API server

```bash
go run ./cmd/server
```

Server runs at `http://localhost:8080`. Endpoints:

| Method | Path       | Description        |
|--------|------------|--------------------|
| POST   | /todos     | Create a todo      |
| GET    | /todos     | List todos         |
| GET    | /todos/:id | Get one todo       |
| PUT    | /todos/:id | Update a todo      |
| DELETE | /todos/:id | Delete a todo      |
| GET    | /health    | Health check       |

### List with filter

- `GET /todos?completed=true`  – only completed
- `GET /todos?completed=false` – only incomplete

## Docker

Run the API and MongoDB with Docker Compose:

```bash
docker compose up --build
```

- API: `http://localhost:8080`
- MongoDB: `localhost:27017` (for external clients; the API uses the internal `mongo` service)

Stop and remove containers (data is kept in a named volume):

```bash
docker compose down
```

To remove the MongoDB data as well:

```bash
docker compose down -v
```

**Build only the API image** (use your own MongoDB):

```bash
docker build -t todo-api .
docker run -p 8080:8080 -e MONGODB_URI=mongodb://host.docker.internal:27017 -e MONGODB_DB=tododb todo-api
```

Use the CLI against the containerized API with `API_URL=http://localhost:8080` (default).

## Build and run the CLI

Build:

```bash
go build -o todo-server ./cmd/server
go build -o todo-cli ./cmd/cli
```

Run the CLI (server must be running):

```bash
# List all todos
./todo-cli list

# List only completed
./todo-cli list --completed=true

# Create
./todo-cli create "Buy milk" "From the store"

# Get by ID
./todo-cli get <id>

# Update
./todo-cli update <id> --title="New title" --completed=true

# Delete
./todo-cli delete <id>

# Help
./todo-cli help
```

Use `todo-cli` (or `todo-cli.exe` on Windows) from the directory where you built it, or add that directory to your `PATH`.

## API examples

**Create todo**

```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"My first todo","description":"Optional description"}'
```

**List todos**

```bash
curl http://localhost:8080/todos
```

**Update todo**

```bash
curl -X PUT http://localhost:8080/todos/<id> \
  -H "Content-Type: application/json" \
  -d '{"title":"Updated title","completed":true}'
```

**Delete todo**

```bash
curl -X DELETE http://localhost:8080/todos/<id>
```

## License

MIT
