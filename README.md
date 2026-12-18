# Tic-Tac-Glow

A playful, responsive Tic-Tac-Toe web game powered by a small Go server. Challenge the computer on 3×3, 4×4, or 5×5 boards, then keep a local session streak going.

## Run it

Install [Go](https://go.dev/dl/) 1.18 or newer, then from this directory run:

```sh
go run game.go
```

Open [http://localhost:8080](http://localhost:8080) in a browser.

Run the game-rule tests with:

```sh
go test ./...
```

## How it works

- Choose your board size, mark, who goes first, and computer difficulty.
- A win requires a complete row, column, or diagonal for the selected board size.
- Easy mode selects a legal move at random.
- Hard mode is unbeatable on 3×3. On larger boards it takes winning moves, blocks immediate losses, and prioritizes strong central lines.
- Wins, losses, draws, and streaks are saved for the current browser session only. They are not sent anywhere or retained after the session ends.

## API

The browser calls a server-authoritative JSON API:

- `POST /api/games` creates a game.
- `POST /api/games/{id}/moves` submits a player move.
- `POST /api/games/{id}/computer-move` makes the computer move; the browser calls it after a three-second thinking delay.
- `POST /api/games/{id}/restart` resets a game with the same settings.

Games are held in memory and disappear when the server restarts.
