package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	mathrand "math/rand"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	minBoardSize = 3
	maxBoardSize = 5
)

type difficulty string

const (
	easy difficulty = "easy"
	hard difficulty = "hard"
)

type game struct {
	ID         string
	Size       int
	Board      [][]string
	PlayerMark string
	Computer   string
	Difficulty difficulty
	First      string
	Turn       string
	Status     string
	Winner     string
}

type gameSnapshot struct {
	ID         string     `json:"id"`
	Size       int        `json:"size"`
	Board      [][]string `json:"board"`
	PlayerMark string     `json:"playerMark"`
	Computer   string     `json:"computerMark"`
	Difficulty difficulty `json:"difficulty"`
	Turn       string     `json:"turn"`
	Status     string     `json:"status"`
	Winner     string     `json:"winner,omitempty"`
}

type createGameRequest struct {
	Size       int        `json:"size"`
	PlayerMark string     `json:"playerMark"`
	First      string     `json:"first"`
	Difficulty difficulty `json:"difficulty"`
}

type moveRequest struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

type gameStore struct {
	mu    sync.RWMutex
	games map[string]*game
	rng   *mathrand.Rand
}

func newGameStore() *gameStore {
	return &gameStore{games: make(map[string]*game), rng: mathrand.New(mathrand.NewSource(time.Now().UnixNano()))}
}

func main() {
	store := newGameStore()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/games", store.handleGames)
	mux.HandleFunc("/api/games/", store.handleGame)
	mux.Handle("/", http.FileServer(http.Dir("static")))

	server := &http.Server{Addr: ":8080", Handler: withHeaders(mux), ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("Tic-Tac-Toe is ready at http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}

func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

func (s *gameStore) handleGames(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}

	var request createGameRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validateSettings(request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := newID()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create a game")
		return
	}
	computer := "O"
	if request.PlayerMark == "O" {
		computer = "X"
	}
	g := &game{ID: id, Size: request.Size, Board: emptyBoard(request.Size), PlayerMark: request.PlayerMark, Computer: computer, Difficulty: request.Difficulty, First: request.First, Turn: request.PlayerMark, Status: "playing"}

	s.mu.Lock()
	if request.First == "computer" {
		g.Turn = g.Computer
		s.playComputer(g)
	}
	s.games[id] = g
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, snapshot(g))
}

func (s *gameStore) handleGame(w http.ResponseWriter, r *http.Request) {
	// Expected routes: /api/games/{id}/moves, /computer-move, and /restart.
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/games/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		writeError(w, http.StatusNotFound, "game route not found")
		return
	}
	id, action := parts[0], parts[1]
	if r.Method != http.MethodPost {
		methodNotAllowed(w)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.games[id]
	if !ok {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	switch action {
	case "moves":
		var request moveRequest
		if err := decodeJSON(r, &request); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := applyPlayerMove(g, request); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, snapshot(g))
	case "computer-move":
		if g.Status != "playing" {
			writeError(w, http.StatusBadRequest, "this match is already complete")
			return
		}
		if g.Turn != g.Computer {
			writeError(w, http.StatusBadRequest, "it is not the computer turn")
			return
		}
		s.playComputer(g)
		writeJSON(w, http.StatusOK, snapshot(g))
	case "restart":
		g.Board = emptyBoard(g.Size)
		g.Status, g.Winner, g.Turn = "playing", "", g.PlayerMark
		if g.First == "computer" {
			g.Turn = g.Computer
			s.playComputer(g)
		}
		writeJSON(w, http.StatusOK, snapshot(g))
	default:
		writeError(w, http.StatusNotFound, "game route not found")
	}
}

func validateSettings(request createGameRequest) error {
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

func applyPlayerMove(g *game, move moveRequest) error {
	if g.Status != "playing" {
		return errors.New("this match is already complete")
	}
	if g.Turn != g.PlayerMark {
		return errors.New("wait for the computer turn to finish")
	}
	if move.Row < 0 || move.Row >= g.Size || move.Col < 0 || move.Col >= g.Size {
		return errors.New("that square is outside the board")
	}
	if g.Board[move.Row][move.Col] != "" {
		return errors.New("that square is already taken")
	}
	g.Board[move.Row][move.Col] = g.PlayerMark
	finishIfNeeded(g, g.PlayerMark)
	if g.Status == "playing" {
		g.Turn = g.Computer
	}
	return nil
}

func (s *gameStore) playComputer(g *game) {
	if g.Status != "playing" || g.Turn != g.Computer {
		return
	}
	var row, col int
	if g.Difficulty == hard {
		row, col = s.hardMove(g)
	} else {
		row, col = s.randomMove(g)
	}
	g.Board[row][col] = g.Computer
	finishIfNeeded(g, g.Computer)
	if g.Status == "playing" {
		g.Turn = g.PlayerMark
	}
}

func (s *gameStore) randomMove(g *game) (int, int) {
	moves := availableMoves(g.Board)
	move := moves[s.rng.Intn(len(moves))]
	return move[0], move[1]
}

func (s *gameStore) hardMove(g *game) (int, int) {
	if g.Size == 3 {
		return bestMinimaxMove(g)
	}
	if move, ok := immediateMove(g.Board, g.Computer); ok {
		return move[0], move[1]
	}
	if move, ok := immediateMove(g.Board, g.PlayerMark); ok {
		return move[0], move[1]
	}
	return bestHeuristicMove(g)
}

func bestMinimaxMove(g *game) (int, int) {
	bestScore := -100000
	best := [2]int{}
	for _, move := range availableMoves(g.Board) {
		g.Board[move[0]][move[1]] = g.Computer
		score := minimax(g.Board, g.PlayerMark, g.Computer, g.PlayerMark, 0)
		g.Board[move[0]][move[1]] = ""
		if score > bestScore {
			bestScore, best = score, move
		}
	}
	return best[0], best[1]
}

func minimax(board [][]string, turn, computer, player string, depth int) int {
	if hasWon(board, computer) {
		return 10 - depth
	}
	if hasWon(board, player) {
		return depth - 10
	}
	moves := availableMoves(board)
	if len(moves) == 0 {
		return 0
	}
	if turn == computer {
		best := -100000
		for _, move := range moves {
			board[move[0]][move[1]] = computer
			best = max(best, minimax(board, player, computer, player, depth+1))
			board[move[0]][move[1]] = ""
		}
		return best
	}
	best := 100000
	for _, move := range moves {
		board[move[0]][move[1]] = player
		best = min(best, minimax(board, computer, computer, player, depth+1))
		board[move[0]][move[1]] = ""
	}
	return best
}

func bestHeuristicMove(g *game) (int, int) {
	moves := availableMoves(g.Board)
	center := float64(g.Size-1) / 2
	sort.Slice(moves, func(i, j int) bool {
		return scoreMove(g.Board, moves[i], g.Computer, g.PlayerMark, center) > scoreMove(g.Board, moves[j], g.Computer, g.PlayerMark, center)
	})
	return moves[0][0], moves[0][1]
}

func scoreMove(board [][]string, move [2]int, computer, player string, center float64) float64 {
	row, col := move[0], move[1]
	score := 10 - (math.Abs(float64(row)-center) + math.Abs(float64(col)-center))
	for _, line := range linesForCell(len(board), row, col) {
		computerCount, playerCount := 0, 0
		for _, cell := range line {
			switch board[cell[0]][cell[1]] {
			case computer:
				computerCount++
			case player:
				playerCount++
			}
		}
		if playerCount == 0 {
			score += math.Pow(4, float64(computerCount))
		}
		if computerCount == 0 {
			score += math.Pow(2, float64(playerCount))
		}
	}
	return score
}

func immediateMove(board [][]string, mark string) ([2]int, bool) {
	for _, move := range availableMoves(board) {
		board[move[0]][move[1]] = mark
		won := hasWon(board, mark)
		board[move[0]][move[1]] = ""
		if won {
			return move, true
		}
	}
	return [2]int{}, false
}

func finishIfNeeded(g *game, mark string) {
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

func linesForCell(size, row, col int) [][][2]int {
	lines := [][][2]int{}
	horizontal, vertical := make([][2]int, size), make([][2]int, size)
	for i := 0; i < size; i++ {
		horizontal[i], vertical[i] = [2]int{row, i}, [2]int{i, col}
	}
	lines = append(lines, horizontal, vertical)
	if row == col {
		diagonal := make([][2]int, size)
		for i := 0; i < size; i++ {
			diagonal[i] = [2]int{i, i}
		}
		lines = append(lines, diagonal)
	}
	if row+col == size-1 {
		diagonal := make([][2]int, size)
		for i := 0; i < size; i++ {
			diagonal[i] = [2]int{i, size - 1 - i}
		}
		lines = append(lines, diagonal)
	}
	return lines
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

func snapshot(g *game) gameSnapshot {
	board := make([][]string, g.Size)
	for row := range g.Board {
		board[row] = append([]string(nil), g.Board[row]...)
	}
	return gameSnapshot{ID: g.ID, Size: g.Size, Board: board, PlayerMark: g.PlayerMark, Computer: g.Computer, Difficulty: g.Difficulty, Turn: g.Turn, Status: g.Status, Winner: g.Winner}
}

func newID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return errors.New("invalid request body")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func methodNotAllowed(w http.ResponseWriter) {
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
