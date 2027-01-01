package httpapi

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vandai-dong/tiktaktoe/internal/memory"
	"github.com/vandai-dong/tiktaktoe/internal/service"
)

func withCookies(h http.Handler) http.Handler {
	jar, _ := cookiejar.New(nil)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := *r.URL
		u.Scheme = "http"
		u.Host = r.Host
		for _, c := range jar.Cookies(&u) {
			r.AddCookie(c)
		}
		h.ServeHTTP(w, r)
		jar.SetCookies(&u, (&http.Response{Header: w.Header()}).Cookies())
	})
}

func TestPrivateGame(t *testing.T) {
	h := New(service.New(memory.New(time.Hour)))
	player := withCookies(h)
	path := create(t, player)
	other := withCookies(h)
	create(t, other)
	for _, action := range []string{"", "/moves", "/computer-move", "/restart"} {
		method := "POST"
		if action == "" {
			method = "GET"
		}
		r := httptest.NewRequest(method, path+action, strings.NewReader(`{"row":0,"col":0}`))
		w := httptest.NewRecorder()
		other.ServeHTTP(w, r)
		if w.Code != 404 {
			t.Fatal(action, w)
		}
	}
	if w := call(player, path+"/moves", `{"row":0,"col":0}`); w.Code != 200 {
		t.Fatal(w)
	}
	r := httptest.NewRequest("POST", path+"/restart", nil)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	player.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w)
	}
}

func TestCookieScope(t *testing.T) {
	key := newOwnership()
	r := httptest.NewRequest("GET", "https://example.org/api/games", nil)
	w := httptest.NewRecorder()
	key.issue(w, r, "one")
	c := w.Result().Cookies()[0]
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/api/games/one" {
		t.Fatal("cookie flags")
	}
	r.AddCookie(c)
	r.SetPathValue("id", "two")
	if key.check(httptest.NewRecorder(), r) {
		t.Fatal("cookie accepted for another game")
	}
}
