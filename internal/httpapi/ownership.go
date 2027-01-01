package httpapi

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
)

// The signing key lives as long as the in-memory games. A separate cookie
// path per board keeps simultaneous games independent, even across tabs.
type ownership [32]byte

func newOwnership() ownership {
	var key ownership
	rand.Read(key[:])
	return key
}

func (key ownership) token(id string) string {
	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte(id))
	return hex.EncodeToString(mac.Sum(nil))
}

func (key ownership) issue(w http.ResponseWriter, r *http.Request, id string) {
	http.SetCookie(w, &http.Cookie{Name: "game_owner", Value: key.token(id), Path: "/api/games/" + id, HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil})
}

func (key ownership) check(w http.ResponseWriter, r *http.Request) bool {
	cookie, err := r.Cookie("game_owner")
	if err != nil || !hmac.Equal([]byte(cookie.Value), []byte(key.token(r.PathValue("id")))) {
		writeError(w, http.StatusNotFound, "game not found")
		return false
	}
	return true
}
