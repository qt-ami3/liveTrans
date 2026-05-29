package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// translator calls a local LibreTranslate instance to translate words.
type translator struct {
	url    string // base URL, e.g. http://localhost:5000
	source string
	target string
	apiKey string
	client *http.Client
}

func newTranslator(cfg Config) *translator {
	return &translator{
		url:    strings.TrimRight(cfg.URL, "/"),
		source: cfg.Source,
		target: cfg.Target,
		apiKey: cfg.APIKey,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

type translateRequest struct {
	Q      string `json:"q"`
	Source string `json:"source"`
	Target string `json:"target"`
	Format string `json:"format"`
	APIKey string `json:"api_key,omitempty"`
}

type translateResponse struct {
	TranslatedText string `json:"translatedText"`
	Error          string `json:"error"`
}

// Translate returns the translation of text from the configured source to
// target language via LibreTranslate's /translate endpoint.
func (t *translator) Translate(text string) (string, error) {
	body, err := json.Marshal(translateRequest{
		Q:      text,
		Source: t.source,
		Target: t.target,
		Format: "text",
		APIKey: t.apiKey,
	})
	if err != nil {
		return "", err
	}

	resp, err := t.client.Post(t.url+"/translate", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("contacting LibreTranslate at %s: %w", t.url, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var parsed translateResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("decoding LibreTranslate response (status %d): %w; body=%s", resp.StatusCode, err, string(raw))
	}
	if resp.StatusCode != http.StatusOK {
		if parsed.Error != "" {
			return "", fmt.Errorf("LibreTranslate error (status %d): %s", resp.StatusCode, parsed.Error)
		}
		return "", fmt.Errorf("LibreTranslate returned status %d: %s", resp.StatusCode, string(raw))
	}
	if parsed.TranslatedText == "" {
		return "", fmt.Errorf("LibreTranslate returned empty translation for %q", text)
	}
	return parsed.TranslatedText, nil
}
