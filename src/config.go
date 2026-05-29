package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Config holds the runtime settings loaded from the .ini file.
type Config struct {
	// URL is the base URL of the local LibreTranslate API, e.g.
	// http://localhost:5000
	URL string
	// APIKey is sent to LibreTranslate if it requires one (may be empty).
	APIKey string
	// Source is the LibreTranslate source language code, or "auto".
	Source string
	// Target is the LibreTranslate target language code, e.g. "nb".
	Target string
	// Voice is the htgo-tts / Google-TTS voice code for the translated
	// speech, e.g. "no" for Norwegian. Defaults to Target when unset.
	Voice string
	// Speaker is the sink description to play audio through. Empty plays on
	// the default sink.
	Speaker string
}

// defaultConfig provides sensible fallbacks; any field set in the .ini wins.
func defaultConfig() Config {
	return Config{
		URL:     "http://localhost:5000",
		Source:  "en",
		Target:  "nb",
		Voice:   "",
		Speaker: speakerDescription,
	}
}

// loadConfig reads a flat key=value .ini file (sections and #/; comments are
// allowed and ignored) and overlays it on the defaults.
func loadConfig(path string) (Config, error) {
	cfg := defaultConfig()

	f, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			continue // section header, keys are unique so we ignore it
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return cfg, fmt.Errorf("%s:%d: expected key=value, got %q", path, lineNo, line)
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)

		switch key {
		case "url":
			cfg.URL = value
		case "api_key", "apikey":
			cfg.APIKey = value
		case "source":
			cfg.Source = value
		case "target":
			cfg.Target = value
		case "voice":
			cfg.Voice = value
		case "speaker":
			cfg.Speaker = value
		default:
			return cfg, fmt.Errorf("%s:%d: unknown key %q", path, lineNo, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return cfg, err
	}

	// Fall back to the translate target as the speech voice if unset.
	if cfg.Voice == "" {
		cfg.Voice = cfg.Target
	}
	return cfg, nil
}
