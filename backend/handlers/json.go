package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	maxBodyBytes = 64 << 10
	maxTextRunes = 4000
)

type translateRequest struct {
	Text string `json:"text"`
	Mode string `json:"mode"`
}

func readTranslateRequest(w http.ResponseWriter, r *http.Request) (translateRequest, bool) {
	contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return translateRequest{}, false
	}
	if r.ContentLength > maxBodyBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return translateRequest{}, false
	}

	var body translateRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeDecodeError(w, err)
		return translateRequest{}, false
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		writeDecodeError(w, err)
		return translateRequest{}, false
	}

	if strings.TrimSpace(body.Text) == "" {
		writeError(w, http.StatusBadRequest, "text is required")
		return translateRequest{}, false
	}
	if utf8.RuneCountInString(body.Text) > maxTextRunes {
		writeError(w, http.StatusBadRequest, "text must be at most 4000 characters")
		return translateRequest{}, false
	}
	switch body.Mode {
	case "translate", "decode", "roast":
		return body, true
	default:
		writeError(w, http.StatusBadRequest, "mode must be one of translate, decode, or roast")
		return translateRequest{}, false
	}
}

func writeDecodeError(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return
	}
	writeError(w, http.StatusBadRequest, "invalid request body")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, body map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
