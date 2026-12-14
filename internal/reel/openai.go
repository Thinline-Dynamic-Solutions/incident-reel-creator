package reel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// OpenAI runs chat completions with strict JSON output.
type OpenAI struct {
	key   string
	model string
	http  *http.Client
}

func NewOpenAI(key, model string) *OpenAI {
	if model == "" {
		model = "gpt-4.1"
	}
	return &OpenAI{key: key, model: model, http: &http.Client{Timeout: 2 * time.Minute}}
}

func (a *OpenAI) Complete(ctx context.Context, system, user string, schema map[string]any, out any) error {
	body, _ := json.Marshal(map[string]any{
		"model": a.model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"response_format": map[string]any{
			"type":        "json_schema",
			"json_schema": map[string]any{"name": "incident_reel", "strict": true, "schema": schema},
		},
	})
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 5 * time.Second):
			}
		}
		err, retry := a.try(ctx, body, out)
		if err == nil || !retry {
			return err
		}
		lastErr = err
	}
	return lastErr
}

func (a *OpenAI) try(ctx context.Context, body []byte, out any) (error, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return err, false
	}
	req.Header.Set("Authorization", "Bearer "+a.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.http.Do(req)
	if err != nil {
		return err, true
	}
	defer resp.Body.Close()
	var r struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
				Refusal string `json:"refusal"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return fmt.Errorf("openai: %s: %w", resp.Status, err), resp.StatusCode >= 500
	}
	if resp.StatusCode != http.StatusOK {
		msg := resp.Status
		if r.Error != nil {
			msg += ": " + r.Error.Message
		}
		return fmt.Errorf("openai: %s", msg), resp.StatusCode == 429 || resp.StatusCode >= 500
	}
	if len(r.Choices) == 0 {
		return fmt.Errorf("openai: no choices"), true
	}
	if r.Choices[0].Message.Refusal != "" {
		return fmt.Errorf("openai refused: %s", r.Choices[0].Message.Refusal), false
	}
	return json.Unmarshal([]byte(r.Choices[0].Message.Content), out), false
}
