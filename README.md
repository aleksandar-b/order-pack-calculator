# Order Pack Calculator

This project is a Go web application for the RE Partners assessment. It exposes a JSON API and a small browser UI that calculate the best pack combination for an order while following the brief's priority order:

1. Ship the least total number of items that still fulfills the order.
2. If multiple combinations ship the same total, choose the one with the fewest packs.

The application keeps pack sizes configurable at runtime, includes unit tests for the required edge cases, and ships with Docker support for local review.

## Features

- Configurable pack sizes loaded from environment variables at startup
- Runtime pack-size updates through the API and browser UI
- Dynamic-programming calculator that avoids greedy algorithm mistakes
- JSON API for calculation and configuration
- Embedded React web UI styled with Tailwind CSS and shadcn/ui components
- Unit tests covering normal cases, validation, and the `23, 31, 53 -> 500000` regression case
- Multi-stage Docker build

## Project Structure

```text
.
├── cmd/server
├── frontend
├── internal/config
├── internal/http
├── internal/packcalc
└── web
    ├── static
    └── templates
```

## Requirements

- Go `1.25.5`
- Node.js `20+` (only needed when rebuilding the frontend)
- Docker (optional, for containerized runs)

## Configuration

The server supports these environment variables:

- `PORT`: HTTP port to listen on. Default: `8080`
- `PACK_SIZES`: Comma-separated pack sizes used at startup. Default: `250,500,1000,2000,5000`

Example:

```bash
export PORT=8080
export PACK_SIZES=250,500,1000,2000,5000
```

## Run Locally

### Option 1: Go commands

```bash
go run ./cmd/server
```

### Option 2: Make target

```bash
make run
```

The app will be available at [http://localhost:8080](http://localhost:8080).

## Run Tests

### Go command

```bash
go test ./...
```

### Make target

```bash
make test
```

## Frontend

The browser UI lives in `frontend` and uses React, Tailwind CSS, and shadcn/ui
component patterns. Built assets are embedded into the Go binary from
`web/static/app`.

Install frontend dependencies:

```bash
make frontend-install
```

Rebuild the embedded frontend assets:

```bash
make frontend-build
```

## Build a Binary

```bash
make build
```

This creates `bin/order-pack-calculator`.

## Run with Docker

### Build the image

```bash
docker build -t order-pack-calculator .
```

### Start the container

```bash
docker run --rm -p 8080:8080 order-pack-calculator
```

If local port `8080` is already in use, map another host port to the container's
port `8080`:

```bash
docker run --rm -p 18081:8080 order-pack-calculator
```

### Using the Makefile

```bash
make docker-build
make docker-run
```

After the container starts, open [http://localhost:8080](http://localhost:8080).

### Verify the running container

```bash
curl http://localhost:8080/healthz

curl -X PUT http://localhost:8080/api/pack-sizes \
  -H "Content-Type: application/json" \
  -d '{"pack_sizes":[23,31,53]}'

curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"amount":500000}'
```

The final command should return a breakdown containing `53 x 9429`, `31 x 7`,
and `23 x 2`.

## HTTP API

### Health check

```bash
curl http://localhost:8080/healthz
```

### Get current pack sizes

```bash
curl http://localhost:8080/api/pack-sizes
```

Example response:

```json
{"pack_sizes":[250,500,1000,2000,5000]}
```

### Update pack sizes

```bash
curl -X PUT http://localhost:8080/api/pack-sizes \
  -H "Content-Type: application/json" \
  -d '{"pack_sizes":[23,31,53]}'
```

Example response:

```json
{"pack_sizes":[23,31,53]}
```

### Calculate packs for an order

```bash
curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"amount":501}'
```

Example response:

```json
{
  "pack_sizes": [250, 500, 1000, 2000, 5000],
  "result": {
    "requested_items": 501,
    "total_items": 750,
    "overfill": 249,
    "total_packs": 2,
    "breakdown": [
      {"size": 500, "quantity": 1},
      {"size": 250, "quantity": 1}
    ]
  }
}
```

## Required Edge Case

The assessment explicitly asked for this validation scenario:

- Pack sizes: `23, 31, 53`
- Amount: `500000`
- Expected output: `{23: 2, 31: 7, 53: 9429}`

You can verify it with:

```bash
curl -X PUT http://localhost:8080/api/pack-sizes \
  -H "Content-Type: application/json" \
  -d '{"pack_sizes":[23,31,53]}'

curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"amount":500000}'
```

## UI

The root page provides a simple UI for reviewers:

- update the active pack sizes
- enter an order amount
- inspect the calculated breakdown
- view the JSON response directly in the browser

## Notes on Architecture

- `internal/packcalc` contains the core calculation logic and can be tested independently from HTTP delivery.
- `internal/config` handles startup configuration and the in-memory pack-size store.
- `internal/http` handles the JSON API and HTML page.
- `web` stores the embedded UI assets so the binary and Docker image are self-contained.

The current pack-size persistence is in-memory because that satisfies the task while keeping the implementation small and easy to review. A persistence layer could be added later without changing the calculator itself.
# order-pack-calculator
