package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	groqURL          = "https://api.groq.com/openai/v1/chat/completions"
	maxResponseBytes = 128 << 10
	maxOutputTokens  = 768
)

var ErrUnavailable = errors.New("Groq is temporarily unavailable")

type Client struct {
	apiKey   string
	model    string
	endpoint string
	http     *http.Client
}

func NewClient(apiKey, model string) *Client {
	return &Client{
		apiKey:   apiKey,
		model:    model,
		endpoint: groqURL,
		http: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

type groqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type groqRequest struct {
	Model               string        `json:"model"`
	Messages            []groqMessage `json:"messages"`
	MaxCompletionTokens int           `json:"max_completion_tokens"`
	ReasoningEffort     string        `json:"reasoning_effort,omitempty"`
}

type groqChoice struct {
	Message groqMessage `json:"message"`
}

type groqResponse struct {
	Choices []groqChoice `json:"choices"`
}

func (c *Client) Translate(ctx context.Context, text, mode string) (string, error) {
	system, user := buildPrompt(text, mode)
	if system == "" {
		return "", fmt.Errorf("unknown mode: %s", mode)
	}

	reqBody := groqRequest{
		Model:               c.model,
		MaxCompletionTokens: maxOutputTokens,
		Messages: []groqMessage{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
	}
	if c.model == "openai/gpt-oss-20b" || c.model == "openai/gpt-oss-120b" {
		reqBody.ReasoningEffort = "low"
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to encode request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.endpoint,
		bytes.NewBuffer(bodyBytes),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("failed to call Groq API: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return "", fmt.Errorf("%w (HTTP %d)", ErrUnavailable, resp.StatusCode)
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		return "", fmt.Errorf("Groq returned HTTP %d: %w", resp.StatusCode, context.DeadlineExceeded)
	default:
		return "", fmt.Errorf("Groq returned HTTP %d", resp.StatusCode)
	}

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return "", fmt.Errorf("failed to read Groq response: %w", err)
	}
	if len(respBytes) > maxResponseBytes {
		return "", errors.New("Groq response exceeded size limit")
	}
	var groqResp groqResponse
	if err := json.Unmarshal(respBytes, &groqResp); err != nil {
		return "", errors.New("Groq returned invalid JSON")
	}
	if len(groqResp.Choices) == 0 || strings.TrimSpace(groqResp.Choices[0].Message.Content) == "" {
		return "", errors.New("Groq returned no translation")
	}

	return groqResp.Choices[0].Message.Content, nil
}
