package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBrowserHeaders(t *testing.T) {
	for _, path := range []string{"/", "/api/unknown"} {
		w := httptest.NewRecorder()
		testAPI().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		h := w.Header()
		if h.Get("X-Frame-Options") != "DENY" || !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") || h.Get("Permissions-Policy") == "" {
			t.Fatal(path, h)
		}
	}
}
