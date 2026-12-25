package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	defaultBoatBaseURL     = "https://boat.dev/api/v1"
	defaultProviderCatalog = "https://boat.dev/api/provider-models"

	defaultCodexProvider = "codex"
	defaultCodexModel    = "gpt-6.3-astra"
	defaultOpusProvider  = "claude-code"
	defaultOpusModel     = "opus-5-6"
)

type BoatClient struct {
	BaseURL string
	APIKey  string
	HTTP    *http.Client
}

func newBoatClientFromEnv() (*BoatClient, error) {
	key := strings.TrimSpace(os.Getenv("BOAT_API_KEY"))
	if key == "" {
		return nil, errors.New("BOAT_API_KEY is not set")
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("BOAT_BASE_URL")), "/")
	if base == "" {
		base = defaultBoatBaseURL
	}
	return &BoatClient{
		BaseURL: base,
		APIKey:  key,
		HTTP:    &http.Client{Timeout: 180 * time.Second},
	}, nil
}

func (c *BoatClient) doJSON(method, path string, body any) (map[string]any, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.BaseURL+path, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("boat %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("boat %s %s read: %w", method, path, err)
	}
	if c.APIKey != "" && bytes.Contains(raw, []byte(c.APIKey)) {
		return nil, errors.New("boat response contained API key; refused")
	}
	var out map[string]any
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			if resp.StatusCode >= 400 {
				return nil, fmt.Errorf("boat %s %s failed: HTTP %d", method, path, resp.StatusCode)
			}
			return nil, fmt.Errorf("boat %s %s returned invalid JSON", method, path)
		}
	} else {
		out = map[string]any{}
	}
	if resp.StatusCode >= 400 {
		msg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		if m, ok := out["message"].(string); ok && m != "" {
			msg = m
		} else if code, ok := out["code"].(string); ok && code != "" {
			msg = code
		}
		return nil, fmt.Errorf("boat %s %s failed: %s", method, path, msg)
	}
	return out, nil
}

func extractSandbox(payload map[string]any) map[string]any {
	if sb, ok := payload["sandbox"].(map[string]any); ok {
		return sb
	}
	return payload
}

func (c *BoatClient) CreateSandbox(noEnv bool, ttlSeconds int) (string, error) {
	p, err := c.doJSON("POST", "/sandboxes", map[string]any{
		"noEnv":      noEnv,
		"type":       "small",
		"ttlSeconds": ttlSeconds,
	})
	if err != nil {
		return "", err
	}
	sb := extractSandbox(p)
	id, _ := sb["id"].(string)
	if id == "" {
		return "", errors.New("boat create returned no sandbox id")
	}
	return id, nil
}

func (c *BoatClient) WaitReady(id string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var lastState string
	for time.Now().Before(deadline) {
		p, err := c.doJSON("GET", "/sandboxes/"+id, nil)
		if err != nil {
			return err
		}
		sb := extractSandbox(p)
		state, _ := sb["state"].(string)
		if state == "" {
			state, _ = sb["status"].(string)
		}
		lastState = state
		switch state {
		case "ready", "idle", "running":
			return nil
		case "error", "archived", "cancelled":
			return fmt.Errorf("boat %s ended in state %s", id, state)
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("boat %s was not ready (last state: %s)", id, lastState)
}

func (c *BoatClient) RunCommand(id, command string, timeoutSec int) (map[string]any, error) {
	return c.doJSON("POST", "/sandboxes/"+id+"/commands", map[string]any{
		"command":        command,
		"timeoutSeconds": timeoutSec,
	})
}

func (c *BoatClient) Prompt(id, provider, model, text string) (map[string]any, error) {
	body := map[string]any{
		"prompt":   text,
		"provider": provider,
		"new":      true,
	}
	if model != "" {
		body["model"] = model
	}
	return c.doJSON("POST", "/sandboxes/"+id+"/prompt", body)
}

func (c *BoatClient) WaitPrompt(id, promptID string, timeout time.Duration) (map[string]any, error) {
	deadline := time.Now().Add(timeout)
	var last map[string]any
	for time.Now().Before(deadline) {
		p, err := c.doJSON("GET", "/sandboxes/"+id+"/prompts/"+promptID, nil)
		if err != nil {
			return nil, err
		}
		run, ok := p["promptRun"].(map[string]any)
		if !ok {
			run = p
		}
		last = run
		done, _ := run["done"].(bool)
		status, _ := run["status"].(string)
		if done || status == "finished" || status == "completed" || status == "failed" || status == "error" || status == "cancelled" {
			return run, nil
		}
		time.Sleep(2 * time.Second)
	}
	return last, fmt.Errorf("prompt %s did not finish in time", promptID)
}

// Events returns the sandbox's agent chat events (prompts and responses).
// This is the same record that `boat events <id>` streams from the Boat CLI.
func (c *BoatClient) Events(id string) ([]map[string]any, error) {
	out := make([]map[string]any, 0)
	cursor := ""
	for page := 0; page < 20; page++ {
		path := "/sandboxes/" + id + "/events"
		if cursor != "" {
			path += "?cursor=" + cursor
		}
		p, err := c.doJSON("GET", path, nil)
		if err != nil {
			return nil, err
		}
		if evs, ok := p["events"].([]any); ok {
			for _, e := range evs {
				if m, ok := e.(map[string]any); ok {
					out = append(out, m)
				}
			}
		}
		info, _ := p["pageInfo"].(map[string]any)
		more, _ := info["hasMore"].(bool)
		next, _ := info["nextCursor"].(string)
		if !more || next == "" {
			break
		}
		cursor = next
	}
	return out, nil
}

func eventText(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []any:
		parts := make([]string, 0, len(t))
		for _, item := range t {
			if m, ok := item.(map[string]any); ok {
				if s, ok := m["text"].(string); ok && s != "" {
					parts = append(parts, s)
				}
			} else if s, ok := item.(string); ok {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, " ")
	}
	return ""
}

// LatestReply returns the text of the newest agent response event that was not reverted.
func (c *BoatClient) LatestReply(id string) (string, error) {
	evs, err := c.Events(id)
	if err != nil {
		return "", err
	}
	best := ""
	var bestTS float64 = -1
	for i, e := range evs {
		if t, _ := e["type"].(string); t != "response" {
			continue
		}
		data, _ := e["data"].(map[string]any)
		if rev, _ := data["is_reverted"].(bool); rev {
			continue
		}
		text := strings.TrimSpace(eventText(data["content"]))
		if text == "" {
			continue
		}
		ts, ok := e["timestamp"].(float64)
		if !ok {
			ts = float64(i)
		}
		if ts >= bestTS {
			bestTS = ts
			best = text
		}
	}
	return best, nil
}

func (c *BoatClient) Stop(id string) error {
	_, err := c.doJSON("POST", "/sandboxes/"+id+"/stop", nil)
	return err
}

type ProviderModel struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

func fetchLiveCatalog(url string) (map[string][]ProviderModel, error) {
	if url == "" {
		url = defaultProviderCatalog
	}
	client := &http.Client{Timeout: 20 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("catalog request failed: HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var decoded map[string]struct {
		Models []ProviderModel `json:"models"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, err
	}
	res := make(map[string][]ProviderModel, len(decoded))
	for k, v := range decoded {
		res[k] = v.Models
	}
	return res, nil
}

func resolveModelPreset(preset string) (provider, model string) {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "", "codex", "latest-codex":
		return defaultCodexProvider, defaultCodexModel
	case "opus", "opus-5.6", "opus-5-6", "claude":
		return defaultOpusProvider, defaultOpusModel
	default:
		if strings.Contains(preset, "/") {
			parts := strings.SplitN(preset, "/", 2)
			return parts[0], parts[1]
		}
		if strings.HasPrefix(preset, "opus") || strings.HasPrefix(preset, "claude") || strings.HasPrefix(preset, "sonnet") || strings.HasPrefix(preset, "haiku") {
			return defaultOpusProvider, preset
		}
		return defaultCodexProvider, preset
	}
}
