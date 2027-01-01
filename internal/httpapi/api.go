package httpapi

import (
	"errors"
	"net/http"

	"github.com/vandai-dong/tiktaktoe/internal/engine"
	"github.com/vandai-dong/tiktaktoe/internal/service"
)

func New(s *service.Service) http.Handler {
	limits := newLimits()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/games", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			methodNotAllowed(w)
			return
		}
		var settings engine.Settings
		if err := decodeJSON(r, &settings); err != nil {
			writeError(w, 400, err.Error())
			return
		}
		if !limits.acquire(w) {
			return
		}
		g, err := s.Create(settings)
		limits.release()
		respond(w, http.StatusCreated, g, err)
	})
	mux.HandleFunc("/api/games/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			writeError(w, 405, "method not allowed")
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		g, err := s.Current(r.PathValue("id"))
		respond(w, http.StatusOK, g, err)
	})
	mux.HandleFunc("/api/games/{id}/{action}", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			methodNotAllowed(w)
			return
		}
		id := r.PathValue("id")
		var g *engine.Game
		var err error
		switch r.PathValue("action") {
		case "moves":
			var move struct {
				Row *int `json:"row"`
				Col *int `json:"col"`
			}
			if decodeJSON(r, &move) != nil || move.Row == nil || move.Col == nil {
				writeError(w, 400, "provide integer row and col")
				return
			}
			g, err = s.Move(id, *move.Row, *move.Col)
		case "computer-move", "restart":
			if !emptyActionBody(r) {
				writeError(w, 400, "expected an empty object")
				return
			}
			if !limits.acquire(w) {
				return
			}
			if r.PathValue("action") == "restart" {
				g, err = s.Restart(id)
			} else {
				g, err = s.ComputerMove(id)
			}
			limits.release()
		default:
			writeError(w, 404, "game route not found")
			return
		}
		respond(w, http.StatusOK, g, err)
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { writeError(w, 404, "game route not found") })
	mux.Handle("/", http.FileServer(http.Dir("static")))
	return withHeaders(limits.wrap(mux))
}

func respond(w http.ResponseWriter, status int, g *engine.Game, err error) {
	switch {
	case err == nil:
		writeJSON(w, status, g)
	case errors.Is(err, service.ErrNotFound):
		writeError(w, 404, err.Error())
	case errors.Is(err, service.ErrFull):
		w.Header().Set("Retry-After", "60")
		writeError(w, 503, err.Error())
	case errors.Is(err, service.ErrInternal):
		writeError(w, 500, err.Error())
	default:
		writeError(w, 400, err.Error())
	}
}
