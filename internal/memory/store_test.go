package memory

import (
	"github.com/vandai-dong/tiktaktoe/internal/engine"
	"github.com/vandai-dong/tiktaktoe/internal/service"
	"testing"
	"time"
)

func TestIsolationAndExpiry(t *testing.T) {
	s := New(time.Hour)
	for _, id := range []string{"a", "b"} {
		g, _ := engine.New(id, engine.Settings{Size: 3, PlayerMark: "X", First: "player", Difficulty: "easy"})
		s.Insert(g)
	}
	a := s.games["a"]
	a.mu.Lock()
	defer a.mu.Unlock()
	done := make(chan error, 1)
	go func() {
		s.Sweep()
		svc := service.New(s)
		g, err := svc.Move("b", 0, 0)
		if err == nil {
			g.Board[0][0] = ""
			saved, e := svc.Current("b")
			if e != nil || saved.Board[0][0] != "X" {
				t.Error("snapshot leaked")
			}
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("game A blocked game B")
	}
	s.games["b"].expires = time.Now()
	if _, err := service.New(s).Current("b"); err != service.ErrNotFound {
		t.Fatal(err)
	}
	s.Sweep()
	if len(s.games) != 1 || s.games["a"] == nil {
		t.Fatal("incorrect cleanup")
	}
}
