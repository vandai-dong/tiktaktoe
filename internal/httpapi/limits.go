package httpapi

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// One bounded window per process. Count the TCP peer, never untrusted forwarding headers.
type limits struct {
	mu    sync.Mutex
	reset time.Time
	peers map[string]usage
	slots chan struct{}
}
type usage struct{ requests, creates int }

func newLimits() *limits { return &limits{slots: make(chan struct{}, 16)} }

func (l *limits) allow(peer string, create bool, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !now.Before(l.reset) {
		l.reset = now.Add(time.Minute)
		l.peers = make(map[string]usage)
	}
	u, ok := l.peers[peer]
	if (!ok && len(l.peers) >= 10000) || u.requests >= 240 || (create && u.creates >= 20) {
		return false
	}
	u.requests++
	if create {
		u.creates++
	}
	l.peers[peer] = u
	return true
}

func (l *limits) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			peer, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				peer = r.RemoteAddr
			}
			if !l.allow(peer, r.URL.Path == "/api/games", time.Now()) {
				w.Header().Set("Retry-After", "60")
				writeError(w, 429, "too many requests")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Acquire only after parsing input and release before writing a response.
func (l *limits) acquire(w http.ResponseWriter) bool {
	select {
	case l.slots <- struct{}{}:
		return true
	default:
		w.Header().Set("Retry-After", "1")
		writeError(w, 503, "server busy")
		return false
	}
}
func (l *limits) release() { <-l.slots }
