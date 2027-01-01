# Tic-Tac-Glow

Play tic-tac-toe against the computer on a 3×3, 4×4 or 5×5 board. Choose your mark, who goes first and how hard the computer plays. The Go server validates each move, and your browser keeps score for the session.

## Quick start

Clone the repository and run one of the two options below from its root.

```sh
git clone https://github.com/vandai-dong/tiktaktoe.git
cd tiktaktoe
```

### Docker Compose

With Docker and Compose v2 installed, build the image and wait for the health check to pass.

```sh
docker compose up --build --detach --wait
```

Open [localhost:8080](http://localhost:8080). To stop and remove the container, run `docker compose down`.

Compose binds the host port to loopback. The server runs as UID 10001 with a read-only filesystem. The health check requests the home page on container port 8080.

### Go

Install [Go](https://go.dev/dl/) 1.26 or newer. Run the server from the repository root so it can find `static/`.

```sh
go run ./cmd/server
```

Open [localhost:8080](http://localhost:8080). Press Ctrl+C to stop. The server allows up to ten seconds for requests to finish.

### Configuration

Defaults work without a configuration file. For Compose, copy [.env.example](.env.example) to `.env` and edit it before startup. For a direct Go run, set variables in the shell, for example `ADDR=127.0.0.1:9000 GAME_TTL=30m go run ./cmd/server`.

| Variable | Default | Applies to | Purpose |
| --- | --- | --- | --- |
| `PORT` | `8080` | Compose | Host port mapped to the container |
| `ADDR` | `127.0.0.1:8080` | Direct Go run | Listen address and port |
| `GAME_TTL` | `1h` | Both | Idle timeout as a positive Go duration |

## Gameplay

Fill a complete row, column or diagonal to win. On a 5×5 board that means five marks in a line.

- **Easy** picks a random legal move.
- **Hard** uses minimax on 3×3. On larger boards it takes immediate wins, blocks threats and favours strong central lines.

Wins, losses, draws and streaks stay in the browser tab’s session storage. The server holds active games in memory, so restarting it clears the boards. Successful reads and moves refresh the idle timeout. Expired games become inaccessible immediately, and a cleanup task removes them every minute.

## Architecture

Tic-Tac-Glow runs as a [modular monolith](docs/decisions/001-modular-monolith.md). One Go process serves the web app and validates every move. Only the score and streak stay in the browser between matches.

```mermaid
flowchart TD
    subgraph client["Browser"]
        UI["Game UI · static/app.js"] -->|Scores and streak| Session["Session storage"]
    end
    subgraph server["Go server · cmd/server"]
        HTTP["HTTP routing · internal/httpapi"] -->|Page and assets| Files["HTML, CSS and JavaScript · static/"]
        HTTP -->|Game requests| Service["Game service · internal/service"]
        Service -->|Rules and computer moves| Engine["Game engine · internal/engine"]
        Service -->|Insert or update| Repo["Repository interface"]
        Store["In-memory store · internal/memory"] -.->|Implements| Repo
    end
    UI -->|HTTP requests| HTTP
```

### How a move is processed

```mermaid
sequenceDiagram
    participant B as Browser
    participant H as HTTP handler
    participant S as Game service
    participant M as In-memory store
    participant E as Game engine
    B->>H: POST /api/games/{id}/moves
    H->>S: Submit decoded row and column
    S->>M: Update game by ID with a move callback
    activate M
    M->>M: Lock this game and check expiry
    M->>E: Apply move to a copy
    E-->>M: Valid move and updated board
    M->>M: Save state, renew timeout and unlock
    deactivate M
    M-->>S: Independent snapshot
    S-->>H: Updated game
    H-->>B: JSON response
```

The diagram follows a successful move. Invalid moves leave the stored board unchanged. Each game has its own lock, so other matches can progress while the engine evaluates a move. The handler sends the response after the lock is released.

If the response is lost, the browser fetches the current board before accepting another move. The in-memory store belongs to one process, so restarting the server clears active matches.

## JSON API

Each game requires its own HttpOnly session cookie for reads and actions. Browsers send it automatically. Serve public traffic over HTTPS and enforce Secure cookies at the proxy when terminating TLS there.

With the server running, create a game and copy the returned `id` into the second command in place of `GAME_ID`. The move places X in the centre.

```sh
jar=$(mktemp)
curl -sS -c "$jar" http://localhost:8080/api/games \
  -H 'Content-Type: application/json' \
  -d '{"size":3,"playerMark":"X","first":"player","difficulty":"hard"}'

curl -sS -b "$jar" http://localhost:8080/api/games/GAME_ID/moves \
  -H 'Content-Type: application/json' \
  -d '{"row":1,"col":1}'
rm -f "$jar"
```

| Method | Endpoint | Behaviour |
| --- | --- | --- |
| POST | `/api/games` | Create a match with the selected settings |
| GET | `/api/games/{id}` | Read the current board and turn |
| POST | `/api/games/{id}/moves` | Play a move using zero-based integer coordinates |
| POST | `/api/games/{id}/computer-move` | Play the computer’s turn after the browser’s three-second delay |
| POST | `/api/games/{id}/restart` | Reset the board with the same ID and settings |

The last two endpoints accept an empty body or `{}`. Errors use `{"error":"message"}`. Invalid input returns 400, missing or expired games return 404, and unsupported methods return 405.

## Development

Use Make from the repository root. The Go and browser logic tests run with Go and Node.js 22 or newer. The quality and dependency jobs use Go 1.27.x. The gameplay job reads the Go version from `go.mod` (currently 1.26). The quality and gameplay jobs use Node.js 24. The quality job runs golangci-lint v2.16.0.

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

Run just the browser logic tests with `node --test tests/app.test.cjs`. They simulate DOM events, timers and network responses without installing packages.

## Pull request checks

Pull requests targeting `master` must be up to date and pass the required GitHub Actions checks.

| Check | What it verifies |
| --- | --- |
| [quality](.github/workflows/ci.yml) | Build, formatting, vet, lint, Go and browser logic tests, race detection and coverage generation |
| [dependencies](.github/workflows/ci.yml) | Go vulnerability analysis with govulncheck |
| [container](.github/workflows/ci.yml) | Compose startup, non-root UID, home page, game creation and Trivy scan for fixable high or critical vulnerabilities |
| [gameplay](.github/workflows/gameplay.yml) | A Chrome match that pauses and resumes the computer turn, verifies the score and starts a rematch |

Download the `coverage` artifact from a [CI run](https://github.com/vandai-dong/tiktaktoe/actions/workflows/ci.yml) and open `coverage.html` to inspect individual lines. [Dependabot](.github/dependabot.yml) checks Go modules, Docker images and GitHub Actions weekly.
