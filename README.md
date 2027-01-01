# Tic-Tac-Glow

A playful, responsive Tic-Tac-Toe web game powered by a small Go server. Challenge the computer on 3×3, 4×4, or 5×5 boards, then keep a local session streak going.

## Run it

Install [Go](https://go.dev/dl/) 1.26 or newer (tested with Go 1.27.5), then from this directory run:

```sh
go run ./cmd/server
```

Open [http://localhost:8080](http://localhost:8080) in a browser.

Run the game-rule tests with:

```sh
go test ./...
go test -race ./...
go test -cover ./internal/engine
go vet ./...
```

Set `ADDR` (default `:8080`) and `GAME_TTL` (default `1h`, a positive Go duration) to override the listener and idle timeout. Run from the repository root so the server can find `static/`. Interrupt or SIGTERM allows up to ten seconds for requests to finish.

## Architecture

The [modular monolith](docs/decisions/001-modular-monolith.md) uses one Go process. The server wires HTTP handlers to a game service. The engine owns rules and AI. The in-memory repository serializes changes per game and returns deep copies so network I/O never holds a game lock.

## How it works

- Choose your board size, mark, who goes first, and computer difficulty.
- A win requires a complete row, column, or diagonal for the selected board size.
- Easy mode selects a legal move at random.
- Hard mode is unbeatable on 3×3. On larger boards it takes winning moves, blocks immediate losses, and prioritizes strong central lines.
- Wins, losses, draws, and streaks are saved for the current browser session only. They are not sent anywhere or retained after the session ends.

## API

The browser calls a server-authoritative JSON API:

- `GET /api/games/{id}` returns the current board for recovery after a lost response.
- `POST /api/games` creates a game.
- `POST /api/games/{id}/moves` submits a player move.
- `POST /api/games/{id}/computer-move` makes the computer move; the browser calls it after a three-second thinking delay.
- `POST /api/games/{id}/restart` resets a game with the same settings.

Move requests require integer `row` and `col` fields indexed from zero. Errors use `{"error":"message"}`. Invalid input returns 400, missing or expired games return 404 and unsupported methods return 405.

Games are held in memory and disappear when the server restarts. Successful reads and moves reset the idle timeout. Expired games are inaccessible immediately and reclaimed on the next minute sweep.

## Browser logic tests

Run `node --test tests/app.test.cjs` with Node.js 22 or newer. The tests run the browser script with simulated DOM events, timers and network responses. No packages are required.

## Docker quick start

Install Docker with Compose v2. From a fresh checkout run `docker compose up --build --detach --wait` and open [localhost:8080](http://localhost:8080). Stop and remove the container with `docker compose down`. Games live in memory and disappear on shutdown.

Optionally copy `.env.example` to `.env` before startup. Set `PORT` to change the loopback host port and `GAME_TTL` to a positive duration such as `30m`. The container stays on port 8080 for its health check, which requests the home page. The runtime image contains the compiled server and static files, runs as UID 10001 and needs no credentials. Keep local secrets out of Git and the image.

## Development checks

With Make, Go, Node.js 24 and golangci-lint v2 installed, use these targets from the repository root.

| Target | Purpose |
| --- | --- |
| `make dev` | Run the Go server directly |
| `make build` | Compile to `bin/server` |
| `make test` | Run Go and browser logic tests |
| `make test-race` | Check Go tests for data races |
| `make lint` | Check gofmt, go vet and golangci-lint |
| `make coverage` | Generate coverage.out and coverage.html |
| `make docker-up` | Build and wait for a healthy container |
| `make docker-down` | Stop and remove the Compose service |

Pull requests run these checks alongside the Chrome gameplay test. Download the coverage artifact from the CI run to inspect individual lines. The container check verifies the runtime UID, home page and game creation. Review govulncheck findings and fixable high or critical Trivy findings before merging.

## PostgreSQL development

The optional database profile prepares storage for the next backend change. Gameplay still uses memory. Install Goose v3 and start a local database with a private password saved in your ignored .env file as POSTGRES_PASSWORD. Keep the same password for the lifetime of the volume.

```sh
docker compose up -d --wait postgres
# Export the same POSTGRES_PASSWORD in this shell first.
export PGPASSWORD="${POSTGRES_PASSWORD:?set the database password}"
goose -dir db/migrations postgres "host=127.0.0.1 port=${POSTGRES_PORT:-5432} user=game dbname=tiktaktoe sslmode=disable" up
docker compose --profile db down
```

Use the same POSTGRES_PORT in Compose and your shell if overriding 5432. The named volume survives shutdown. Goose down drops the tables and their history. Test migrations on a disposable database with `bash test-schema.sh` (Docker Compose v2 and Go required).

Each rematch gets a new game ID. Moves use one-based ply numbers and zero-based coordinates. The engine owns board contents, win detection and turn order. The database enforces participant membership, unique cells and move numbers, and board bounds. The next repository change will update the snapshot and insert the move together, checking the previous version.
