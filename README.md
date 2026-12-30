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
