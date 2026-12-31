package engine

import (
	"errors"
	"fmt"
)

const (
	minBoardSize = 3
	maxBoardSize = 5
)

type Difficulty string

const (
	easy Difficulty = "easy"
	hard Difficulty = "hard"
)

type Game struct {
	ID         string     `json:"id"`
	Size       int        `json:"size"`
	Board      [][]string `json:"board"`
	PlayerMark string     `json:"playerMark"`
	Computer   string     `json:"computerMark"`
	Difficulty Difficulty `json:"difficulty"`
	First      string     `json:"-"`
	Turn       string     `json:"turn"`
	Status     string     `json:"status"`
	Winner     string     `json:"winner,omitempty"`
}

type Settings struct {
	Size       int        `json:"size"`
	PlayerMark string     `json:"playerMark"`
	First      string     `json:"first"`
	Difficulty Difficulty `json:"difficulty"`
}

func New(id string, settings Settings) (*Game, error) {
	if err := validateSettings(settings); err != nil {
		return nil, err
	}
	g := &Game{ID: id, Size: settings.Size, PlayerMark: settings.PlayerMark, Computer: "O", Difficulty: settings.Difficulty, First: settings.First}
	if g.PlayerMark == "O" {
		g.Computer = "X"
	}
	g.Restart()
	return g, nil
}

func (g *Game) Restart() {
	g.Board = emptyBoard(g.Size)
	g.Status, g.Winner, g.Turn = "playing", "", g.PlayerMark
	if g.First == "computer" {
		g.Turn = g.Computer
		g.placeComputerMark()
	}
}

func (g *Game) Clone() *Game {
	copyGame := *g
	copyGame.Board = make([][]string, g.Size)
	for i, row := range g.Board {
		copyGame.Board[i] = append([]string(nil), row...)
	}
	return &copyGame
}

func validateSettings(request Settings) error {
	if request.Size < minBoardSize || request.Size > maxBoardSize {
		return fmt.Errorf("board size must be between %d and %d", minBoardSize, maxBoardSize)
	}
	if request.PlayerMark != "X" && request.PlayerMark != "O" {
		return errors.New("player mark must be X or O")
	}
	if request.First != "player" && request.First != "computer" {
		return errors.New("first turn must be player or computer")
	}
	if request.Difficulty != easy && request.Difficulty != hard {
		return errors.New("difficulty must be easy or hard")
	}
	return nil
}

func (g *Game) Move(row, col int) error {
	if g.Status != "playing" {
		return errors.New("this match is already complete")
	}
	if g.Turn != g.PlayerMark {
		return errors.New("wait for the computer turn to finish")
	}
	if row < 0 || row >= g.Size || col < 0 || col >= g.Size {
		return errors.New("that square is outside the board")
	}
	if g.Board[row][col] != "" {
		return errors.New("that square is already taken")
	}
	g.Board[row][col] = g.PlayerMark
	finishIfNeeded(g, g.PlayerMark)
	if g.Status == "playing" {
		g.Turn = g.Computer
	}
	return nil
}

func (g *Game) ComputerMove() error {
	if g.Status != "playing" || g.Turn != g.Computer {
		return errors.New("no computer turn pending")
	}
	g.placeComputerMark()
	return nil
}

func (g *Game) placeComputerMark() {
	var row, col int
	if g.Difficulty == hard {
		row, col = hardMove(g)
	} else {
		row, col = randomMove(g)
	}
	g.Board[row][col] = g.Computer
	finishIfNeeded(g, g.Computer)
	if g.Status == "playing" {
		g.Turn = g.PlayerMark
	}
}
func finishIfNeeded(g *Game, mark string) {
	if hasWon(g.Board, mark) {
		g.Status, g.Winner = "complete", mark
		return
	}
	if len(availableMoves(g.Board)) == 0 {
		g.Status, g.Winner = "complete", "draw"
	}
}

func hasWon(board [][]string, mark string) bool {
	size := len(board)
	for row := 0; row < size; row++ {
		won := true
		for col := 0; col < size; col++ {
			won = won && board[row][col] == mark
		}
		if won {
			return true
		}
	}
	for col := 0; col < size; col++ {
		won := true
		for row := 0; row < size; row++ {
			won = won && board[row][col] == mark
		}
		if won {
			return true
		}
	}
	main, anti := true, true
	for i := 0; i < size; i++ {
		main = main && board[i][i] == mark
		anti = anti && board[i][size-1-i] == mark
	}
	return main || anti
}

func emptyBoard(size int) [][]string {
	board := make([][]string, size)
	for i := range board {
		board[i] = make([]string, size)
	}
	return board
}

func availableMoves(board [][]string) [][2]int {
	moves := make([][2]int, 0)
	for row := range board {
		for col := range board[row] {
			if board[row][col] == "" {
				moves = append(moves, [2]int{row, col})
			}
		}
	}
	return moves
}
