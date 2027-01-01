package httpapi

import (
	"bytes"
	"encoding/json"
	"github.com/vandai-dong/tiktaktoe/internal/engine"
	"github.com/vandai-dong/tiktaktoe/internal/memory"
	"github.com/vandai-dong/tiktaktoe/internal/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func testAPI() http.Handler { return withCookies(New(service.New(memory.New(time.Hour)))) }
func availableMoves(board [][]string) int {
	n := 0
	for _, row := range board {
		for _, v := range row {
			if v == "" {
				n++
			}
		}
	}
	return n
}
func TestGameAPIValidatesAndPlaysAMove(t *testing.T) {
	store := testAPI()
	create := httptest.NewRequest(http.MethodPost, "/api/games", bytes.NewBufferString(`{"size":3,"playerMark":"X","first":"player","difficulty":"easy"}`))
	createRecorder := httptest.NewRecorder()
	store.ServeHTTP(createRecorder, create)
	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("expected create status 201; got %d", createRecorder.Code)
	}
	var created engine.Game
	if err := json.NewDecoder(createRecorder.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	move := httptest.NewRequest(http.MethodPost, "/api/games/"+created.ID+"/moves", bytes.NewBufferString(`{"row":0,"col":0}`))
	moveRecorder := httptest.NewRecorder()
	store.ServeHTTP(moveRecorder, move)
	if moveRecorder.Code != http.StatusOK {
		t.Fatalf("expected move status 200; got %d", moveRecorder.Code)
	}
	var played engine.Game
	if err := json.NewDecoder(moveRecorder.Body).Decode(&played); err != nil {
		t.Fatalf("decode move response: %v", err)
	}
	if played.Board[0][0] != "X" || availableMoves(played.Board) != 8 {
		t.Fatal("expected only the player move to be recorded before the computer turn")
	}

	computerMove := httptest.NewRequest(http.MethodPost, "/api/games/"+created.ID+"/computer-move", bytes.NewBufferString("{}"))
	computerRecorder := httptest.NewRecorder()
	store.ServeHTTP(computerRecorder, computerMove)
	if computerRecorder.Code != http.StatusOK {
		t.Fatalf("expected computer move status 200; got %d", computerRecorder.Code)
	}
	var afterComputerMove engine.Game
	if err := json.NewDecoder(computerRecorder.Body).Decode(&afterComputerMove); err != nil {
		t.Fatalf("decode computer move response: %v", err)
	}
	if availableMoves(afterComputerMove.Board) != 7 {
		t.Fatal("expected the computer move to be recorded")
	}

	invalid := httptest.NewRequest(http.MethodPost, "/api/games", bytes.NewBufferString(`{"size":8,"playerMark":"X","first":"player","difficulty":"easy"}`))
	invalidRecorder := httptest.NewRecorder()
	store.ServeHTTP(invalidRecorder, invalid)
	if invalidRecorder.Code != http.StatusBadRequest {
		t.Fatalf("expected invalid settings status 400; got %d", invalidRecorder.Code)
	}
}

func call(h http.Handler, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(body)))
	return w
}
func create(t *testing.T, h http.Handler) string {
	t.Helper()
	w := call(h, "/api/games", `{"size":3,"first":"player","difficulty":"easy","playerMark":"X"}`)
	var g engine.Game
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &g) != nil {
		t.Fatal(w.Body)
	}
	return "/api/games/" + g.ID
}
func TestInvalidBodies(t *testing.T) {
	h := testAPI()
	path := create(t, h)
	for _, body := range []string{"", "null", "{}", `{"row":0}`, `{"row":null,"col":0}`, `{"row":0,"col":0} {}`, `{"row":0,"col":0,"x":1}`, `{"row":0.1,"col":0}`} {
		w := call(h, path+"/moves", body)
		var response map[string]string
		if w.Code != 400 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response["error"] == "" {
			t.Errorf("%s: %d %s", body, w.Code, w.Body)
		}
	}
}
func TestConcurrentGames(t *testing.T) {
	h := testAPI()
	var wg sync.WaitGroup
	for range 12 {
		path := create(t, h)
		wg.Go(func() {
			codes := make(chan int, 8)
			for range cap(codes) {
				go func() { codes <- call(h, path+"/moves", `{"row":0,"col":0}`).Code }()
			}
			accepted := 0
			for range cap(codes) {
				switch <-codes {
				case 200:
					accepted++
				case 400:
				default:
					t.Error("unexpected status")
				}
			}
			if accepted != 1 {
				t.Errorf("accepted %d", accepted)
			}
			if call(h, path+"/computer-move", "{}").Code != 200 {
				t.Error("computer move failed")
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			var g engine.Game
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &g) != nil || availableMoves(g.Board) != 7 {
				t.Error(w.Body)
			}
			if call(h, path+"/restart", "{}").Code != 200 {
				t.Error("restart failed")
			}
		})
	}
	wg.Wait()
}

func TestOptionalActionBody(t *testing.T) {
	h := testAPI()
	path := create(t, h)
	for _, body := range []string{"null", `{"unexpected":true}`, "{} {}", "{"} {
		if w := call(h, path+"/restart", body); w.Code != 400 {
			t.Errorf("restart with %q: got %d", body, w.Code)
		}
	}
	for _, action := range []string{"restart", "computer-move"} {
		if action == "computer-move" {
			if w := call(h, path+"/moves", `{"row":0,"col":0}`); w.Code != 200 {
				t.Fatal(w.Body)
			}
		}
		req := httptest.NewRequest("POST", path+"/"+action, strings.NewReader(""))
		req.ContentLength = -1
		req.TransferEncoding = []string{"chunked"}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Errorf("%s with empty stream: %d %s", action, w.Code, w.Body)
		}
	}
}
