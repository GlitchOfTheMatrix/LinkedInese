package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTranslateRequest(t *testing.T) {
	client := NewClient("test-key", "openai/gpt-oss-20b")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing expected method or authorization")
		}
		var body groqRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("invalid Groq request: %v", err)
		}
		if body.Model != "openai/gpt-oss-20b" || body.MaxCompletionTokens != maxOutputTokens || body.ReasoningEffort != "low" || len(body.Messages) != 2 {
			t.Errorf("unexpected Groq request: %+v", body)
		} else if body.Messages[0].Role != "system" || body.Messages[1].Role != "user" ||
			body.Messages[1].Content != "Decode this LinkedIn post into plain English: sample" {
			t.Errorf("unexpected messages: %+v", body.Messages)
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"the output"}}]}`)
	}))
	defer server.Close()
	client.endpoint = server.URL

	if text, err := client.Translate(t.Context(), "sample", "decode"); err != nil || text != "the output" {
		t.Fatalf("got %q, %v", text, err)
	}
}

func TestTranslateProviderFailures(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		status     int
		wantErr    error
	}{
		{name: "oversized", status: 200, body: strings.Repeat(" ", maxResponseBytes+1)},
		{name: "malformed", status: 200, body: `{"choices":[`},
		{name: "no content", status: 200, body: `{"choices":[{"message":{"content":"  "}}]}`},
		{name: "provider limit", status: 429, body: "private error details", wantErr: ErrUnavailable},
		{name: "provider timeout", status: 504, body: "private error details", wantErr: context.DeadlineExceeded},
		{name: "provider failure", status: 500, body: "private error details"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer server.Close()
			client := NewClient("test-key", "test-model")
			client.endpoint = server.URL
			if _, err := client.Translate(t.Context(), "sample", "roast"); err == nil ||
				(tt.wantErr != nil && !errors.Is(err, tt.wantErr)) || strings.Contains(err.Error(), "private error details") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestTranslateDeadline(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	client := NewClient("test-key", "test-model")
	client.endpoint = server.URL
	client.http.Timeout = 100 * time.Millisecond
	_, err := client.Translate(t.Context(), "sample", "translate")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want a deadline error", err)
	}
}
