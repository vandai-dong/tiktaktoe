package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func requestDecoder(r *http.Request) *json.Decoder {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	return decoder
}

// An empty stream may have unknown length, including chunked requests.
func emptyActionBody(r *http.Request) bool {
	decoder := requestDecoder(r)
	var body *struct{}
	err := decoder.Decode(&body)
	return err == io.EOF || (err == nil && body != nil && decoder.Decode(new(any)) == io.EOF)
}

func decodeJSON(r *http.Request, target any) error {
	decoder := requestDecoder(r)
	if err := decoder.Decode(target); err != nil || decoder.Decode(new(any)) != io.EOF {
		return errors.New("invalid request body")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func methodNotAllowed(w http.ResponseWriter) {
	w.Header().Set("Allow", "POST")
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}
