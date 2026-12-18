package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHasWonRecognizesEveryLine(t *testing.T) {
	tests := []struct {
		name  string
		board [][]string
		mark  string
	}{
		{"row", [][]string{{"X", "X", "X"}, {"", "O", ""}, {"O", "", ""}}, "X"},
		{"column", [][]string{{"O", "X", ""}, {"O", "X", ""}, {"O", "", "X"}}, "O"},
		{"main diagonal", [][]string{{"X", "O", ""}, {"O", "X", ""}, {"", "", "X"}}, "X"},
		{"anti diagonal on five", [][]string{{"", "", "", "", "O"}, {"", "", "", "O", ""}, {"", "", "O", "", ""}, {"", "O", "", "", ""}, {"O", "", "", "", ""}}, "O"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if !hasWon(test.board, test.mark) {
				t.Fatalf("expected %s to win", test.mark)
			}
		})
	}
}

func TestApplyPlayerMoveRejectsInvalidMoves(t *testing.T) {
	g := &game{Size: 3, Board: emptyBoard(3), PlayerMark: "X", Computer: "O", Turn: "X", Status: "playing"}
	if err := applyPlayerMove(g, moveRequest{Row: -1, Col: 0}); err == nil {
		t.Fatal("expected an out-of-range move error")
	}
	if err := applyPlayerMove(g, moveRequest{Row: 0, Col: 0}); err != nil {
		t.Fatalf("first move failed: %v", err)
	}
	if err := applyPlayerMove(g, moveRequest{Row: 0, Col: 0}); err == nil {
		t.Fatal("expected an out-of-turn or occupied-cell error")
	}
}

func TestHardComputerTakesImmediateWinAndBlock(t *testing.T) {
	store := newGameStore()
	winGame := &game{Size: 4, Board: [][]string{{"O", "O", "O", ""}, {"X", "", "", ""}, {"", "", "", ""}, {"", "", "", ""}}, PlayerMark: "X", Computer: "O"}
	row, col := store.hardMove(winGame)
	if row != 0 || col != 3 {
		t.Fatalf("expected winning move at 0,3; got %d,%d", row, col)
	}
	blockGame := &game{Size: 4, Board: [][]string{{"X", "X", "X", ""}, {"O", "", "", ""}, {"", "", "", ""}, {"", "", "", ""}}, PlayerMark: "X", Computer: "O"}
	row, col = store.hardMove(blockGame)
	if row != 0 || col != 3 {
		t.Fatalf("expected blocking move at 0,3; got %d,%d", row, col)
	}
}

func TestComputerFirstMovePlacesAMark(t *testing.T) {
	store := newGameStore()
	g := &game{Size: 3, Board: emptyBoard(3), PlayerMark: "X", Computer: "O", Difficulty: easy, First: "computer", Turn: "O", Status: "playing"}
	store.playComputer(g)
	if len(availableMoves(g.Board)) != 8 {
		t.Fatal("expected computer to make an opening move")
	}
}

func TestGameAPIValidatesAndPlaysAMove(t *testing.T) {
	store := newGameStore()
	create := httptest.NewRequest(http.MethodPost, "/api/games", bytes.NewBufferString(`{"size":3,"playerMark":"X","first":"player","difficulty":"easy"}`))
	createRecorder := httptest.NewRecorder()
	store.handleGames(createRecorder, create)
	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("expected create status 201; got %d", createRecorder.Code)
	}
	var created gameSnapshot
	if err := json.NewDecoder(createRecorder.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	move := httptest.NewRequest(http.MethodPost, "/api/games/"+created.ID+"/moves", bytes.NewBufferString(`{"row":0,"col":0}`))
	moveRecorder := httptest.NewRecorder()
	store.handleGame(moveRecorder, move)
	if moveRecorder.Code != http.StatusOK {
		t.Fatalf("expected move status 200; got %d", moveRecorder.Code)
	}
	var played gameSnapshot
	if err := json.NewDecoder(moveRecorder.Body).Decode(&played); err != nil {
		t.Fatalf("decode move response: %v", err)
	}
	if played.Board[0][0] != "X" || len(availableMoves(played.Board)) != 8 {
		t.Fatal("expected only the player move to be recorded before the computer turn")
	}

	computerMove := httptest.NewRequest(http.MethodPost, "/api/games/"+created.ID+"/computer-move", bytes.NewBufferString("{}"))
	computerRecorder := httptest.NewRecorder()
	store.handleGame(computerRecorder, computerMove)
	if computerRecorder.Code != http.StatusOK {
		t.Fatalf("expected computer move status 200; got %d", computerRecorder.Code)
	}
	var afterComputerMove gameSnapshot
	if err := json.NewDecoder(computerRecorder.Body).Decode(&afterComputerMove); err != nil {
		t.Fatalf("decode computer move response: %v", err)
	}
	if len(availableMoves(afterComputerMove.Board)) != 7 {
		t.Fatal("expected the computer move to be recorded")
	}

invalid := httptest.NewRequest(http.MethodPost, "/api/games", bytes.NewBufferString(`{"size":8,"playerMark":"X","first":"player","difficulty":"easy"}`))
	invalidRecorder := httptest.NewRecorder()
	store.handleGames(invalidRecorder, invalid)
	if invalidRecorder.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid settings status 400; got %d", invalidRecorder.Code)
	}
}
