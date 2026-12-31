package engine

import (
	"fmt"
	"reflect"
	"testing"
)

func TestHardComputerTakesImmediateWinAndBlock(t *testing.T) {

	winGame := &Game{Size: 4, Board: [][]string{{"O", "O", "O", ""}, {"X", "", "", ""}, {"", "", "", ""}, {"", "", "", ""}}, PlayerMark: "X", Computer: "O"}
	row, col := hardMove(winGame)
	if row != 0 || col != 3 {
		t.Fatalf("expected winning move at 0,3; got %d,%d", row, col)
	}
	blockGame := &Game{Size: 4, Board: [][]string{{"X", "X", "X", ""}, {"O", "", "", ""}, {"", "", "", ""}, {"", "", "", ""}}, PlayerMark: "X", Computer: "O"}
	row, col = hardMove(blockGame)
	if row != 0 || col != 3 {
		t.Fatalf("expected blocking move at 0,3; got %d,%d", row, col)
	}
}

func TestComputerFirstMovePlacesAMark(t *testing.T) {

	g := &Game{Size: 3, Board: emptyBoard(3), PlayerMark: "X", Computer: "O", Difficulty: easy, First: "computer", Turn: "O", Status: "playing"}
	if err := g.ComputerMove(); err != nil {
		t.Fatal(err)
	}
	if len(availableMoves(g.Board)) != 8 {
		t.Fatal("expected computer to make an opening move")
	}
}

func TestWinningLines(t *testing.T) {
	for _, n := range []int{3, 4, 5} {
		for line := 0; line < 2*n+2; line++ {
			t.Run(fmt.Sprintf("%dx%d/line%d", n, n, line), func(t *testing.T) {
				b := emptyBoard(n)
				for i := range n {
					if hasWon(b, "X") {
						t.Fatal("partial line won")
					}
					switch {
					case line < n:
						b[line][i] = "X"
					case line < 2*n:
						b[i][line-n] = "X"
					case line == 2*n:
						b[i][i] = "X"
					default:
						b[i][n-1-i] = "X"
					}
				}
				if !hasWon(b, "X") || hasWon(b, "O") {
					t.Fatal("wrong winner")
				}
			})
		}
	}
}

func position(rows []string) *Game {
	g, _ := New("test", Settings{len(rows), "X", "player", hard})
	for i, row := range rows {
		for j, c := range row {
			if c != '.' {
				g.Board[i][j] = string(c)
			}
		}
	}
	return g
}

func TestDraws(t *testing.T) {
	for _, rows := range [][]string{
		{"XOX", "XOO", "OX."},
		{"XXOO", "OOXX", "XXOO", "OOX."},
		{"XXOOX", "OOXXO", "XXOOX", "OOXXO", "XXOO."},
	} {
		g := position(rows)
		if g.Size == 4 {
			g.PlayerMark, g.Computer = "O", "X"
			g.Turn = "O"
		}
		if err := g.Move(g.Size-1, g.Size-1); err != nil || g.Winner != "draw" || g.Status != "complete" {
			t.Errorf("%v: %+v %v", rows, g, err)
		}
	}
}
func TestMinimax(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rows     []string
		row, col int
	}{
		{"win", []string{"OO.", "XX.", "X.."}, 0, 2},
		{"block", []string{"XX.", ".O.", "..."}, 0, 2},
		{"corner opening", []string{"X..", "...", "..."}, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := position(tc.rows)
			g.Turn = g.Computer
			if err := g.ComputerMove(); err != nil || g.Board[tc.row][tc.col] != "O" {
				t.Fatalf("%+v: %v", g, err)
			}
		})
	}
}
func TestInvalidTransitions(t *testing.T) {
	for _, tc := range []struct {
		name         string
		row, col     int
		turn, status string
	}{
		{"negative", -1, 0, "X", "playing"}, {"outside", 0, 3, "X", "playing"}, {"occupied", 0, 0, "X", "playing"}, {"turn", 1, 1, "O", "playing"}, {"finished", 1, 1, "X", "complete"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := position([]string{"X..", ".O.", "..."})
			g.Status, g.Turn = tc.status, tc.turn
			before := g.Clone()
			if g.Move(tc.row, tc.col) == nil || !reflect.DeepEqual(g, before) {
				t.Fatal("invalid move accepted or mutated state")
			}
			if g.Turn == "X" && g.ComputerMove() == nil {
				t.Fatal("unexpected computer move")
			}
		})
	}
}
func TestRestart(t *testing.T) {
	g, err := New("test", Settings{5, "O", "computer", hard})
	if err != nil {
		t.Fatal(err)
	}
	g.Status, g.Winner = "complete", "draw"
	g.Restart()
	if g.Board[2][2] != "X" || g.Turn != "O" || g.Winner != "" || g.Status != "playing" {
		t.Fatalf("%+v", g)
	}
}
