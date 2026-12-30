package engine

import (
	"math"
	"math/rand/v2"
	"sort"
)

func randomMove(g *Game) (int, int) {
	moves := availableMoves(g.Board)
	move := moves[rand.IntN(len(moves))]
	return move[0], move[1]
}

func hardMove(g *Game) (int, int) {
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

func bestMinimaxMove(g *Game) (int, int) {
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

func bestHeuristicMove(g *Game) (int, int) {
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
