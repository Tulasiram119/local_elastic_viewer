# Elasticsearch Viewer

A scalable Golang web application for browsing and searching Elasticsearch indices with a clean, minimalist UI supporting light and dark modes.

## Features

- 📋 **Index Listing**: View all Elasticsearch indices with metadata (document count, size, health, status)
- 🔍 **Document Search**: Search through documents with field-specific filtering
- 🎯 **Field Selection**: Choose which field to search or search across all fields
- 🌓 **Theme Support**: Toggle between light and dark modes with persistent preference
- 🎨 **Minimal Design**: Clean white and light gray color scheme
- 📱 **Responsive**: Works on desktop and mobile devices

## Project Structure

```
local_elastic_viewer/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── elasticsearch/
│   │   └── client.go            # Elasticsearch client wrapper
│   ├── handlers/
│   │   ├── index.go             # Index listing handler
│   │   ├── search.go            # Document search handler
│   │   └── health.go            # Health check handler
│   └── models/
│       └── types.go             # Data models
├── web/
│   ├── templates/
│   │   ├── base.html            # Base template with layout
│   │   ├── index.html           # Index listing page
│   │   └── search.html          # Document search page
│   └── static/
│       └── css/
│           └── style.css        # Styles with theme support
├── go.mod
├── go.sum
├── .env.example                 # Example environment configuration
└── README.md                    # This file
```

## Prerequisites

- Go 1.21 or higher
- Elasticsearch 7.x or 8.x running and accessible

## Installation

1. Clone or navigate to the project directory:

```bash
cd local_elastic_viewer
```

2. Install dependencies:

```bash
go mod download
```

3. Configure environment variables (optional):

```bash
cp .env.example .env
# Edit .env with your Elasticsearch settings
```

## Configuration

The application can be configured using environment variables:

| Variable                 | Description                              | Default                 |
|--------------------------|------------------------------------------|-------------------------|
| `ELASTICSEARCH_URL`      | Elasticsearch server URL                 | `http://localhost:9200` |
| `ELASTICSEARCH_USERNAME` | Elasticsearch username (if auth enabled) | ``                      |
| `ELASTICSEARCH_PASSWORD` | Elasticsearch password (if auth enabled) | ``                      |
| `SERVER_PORT`            | Port for the web server                  | `8080`                  |

You can set these in a `.env` file or export them directly:

```bash
export ELASTICSEARCH_URL=http://localhost:9200
export SERVER_PORT=8080
```

## Running the Application

1. Start the server:

```bash
go run cmd/server/main.go
```

2. Open your browser and navigate to:

```
http://localhost:8080
```

## Usage

### Viewing Indices

- The home page displays all Elasticsearch indices
- Click on any index name to navigate to its search page

### Searching Documents

1. Select an index from the home page
2. Choose a field from the dropdown (or select "\_all" to search all fields)
3. Enter your search query
4. Click "Search" to view results
5. Use pagination controls to navigate through results

### Theme Toggle

- Click the theme toggle button (◐) in the header to switch between light and dark modes
- Your preference is saved in browser localStorage

## API Endpoints

- `GET /` - Index listing page
- `GET /index/{name}` - Search page for specific index
- `POST /index/{name}/search` - Execute search query
- `GET /health` - Health check endpoint

## Building for Production

Build the binary:

```bash
go build -o elastic-viewer cmd/server/main.go
```

Run the binary:

```bash
./elastic-viewer
```

## Development

The project follows a clean architecture pattern with clear separation of concerns:

- **cmd/**: Application entry points
- **internal/**: Private application code
  - **config/**: Configuration management
  - **elasticsearch/**: Elasticsearch client wrapper
  - **handlers/**: HTTP request handlers
  - **models/**: Data structures
- **web/**: Web assets (templates, CSS, JS)

