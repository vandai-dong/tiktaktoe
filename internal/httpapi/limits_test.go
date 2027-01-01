package httpapi

import (
	"github.com/vandai-dong/tiktaktoe/internal/memory"
	"github.com/vandai-dong/tiktaktoe/internal/service"
	"net/http/httptest"
	"testing"
	"time"
)

func TestQuotas(t *testing.T) {
	l := newLimits()
	now := time.Now()
	for range 20 {
		if !l.allow("a", true, now) {
			t.Fatal("early rejection")
		}
	}
	if l.allow("a", true, now) || !l.allow("b", true, now) || !l.allow("a", false, now) || !l.allow("a", true, now.Add(time.Minute)) {
		t.Fatal("quota isolation or reset")
	}
	h := testAPI()
	for range 20 {
		call(h, "/api/games", "")
	}
	if w := call(h, "/api/games", ""); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatal(w)
	}
}
func TestBusy(t *testing.T) {
	l := newLimits()
	w := httptest.NewRecorder()
	for range cap(l.slots) {
		if !l.acquire(w) {
			t.Fatal("early rejection")
		}
	}
	if l.acquire(w) || w.Code != 503 {
		t.Fatal(w)
	}
	l.release()
	if !l.acquire(httptest.NewRecorder()) {
		t.Fatal("slot leaked")
	}
}

func TestFullStoreStillAllowsMoves(t *testing.T) {
	h := withCookies(New(service.New(memory.NewWithCapacity(time.Hour, 1))))
	path := create(t, h)
	w := call(h, "/api/games", `{"size":3,"first":"player","difficulty":"easy","playerMark":"X"}`)
	if w.Code != 503 {
		t.Fatal(w)
	}
	if w = call(h, path+"/moves", `{"row":0,"col":0}`); w.Code != 200 {
		t.Fatal(w)
	}
}
