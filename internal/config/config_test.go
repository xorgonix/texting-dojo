package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadValidConfig(t *testing.T) {
	path := writeConfig(t, `{
		"server": {"http_address": "127.0.0.1:8090"},
		"llm": {"base_url": "http://127.0.0.1:1234", "api_key": "", "model": "test-model", "timeout_seconds": 60},
		"debug": true,
		"scheduler": {"poll_interval_seconds": 30}
	}`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Server.HTTPAddress != "127.0.0.1:8090" || cfg.LLM.Model != "test-model" || !cfg.Debug {
		t.Fatalf("Load() returned unexpected config: %#v", cfg)
	}
}

func TestLoadRejectsUnknownAndInvalidFields(t *testing.T) {
	unknown := writeConfig(t, `{
		"server": {"http_address": "127.0.0.1:8090"},
		"llm": {"base_url": "http://127.0.0.1:1234", "api_key": "", "model": "test-model", "timeout_seconds": 60},
		"debug": false,
		"scheduler": {"poll_interval_seconds": 30},
		"extra": true
	}`)
	if _, err := Load(unknown); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("Load() unknown field error = %v", err)
	}

	invalid := writeConfig(t, `{
		"server": {"http_address": "not-an-address"},
		"llm": {"base_url": "ftp://example.test", "api_key": "", "model": "", "timeout_seconds": 0},
		"debug": false,
		"scheduler": {"poll_interval_seconds": 0}
	}`)
	if _, err := Load(invalid); err == nil || !strings.Contains(err.Error(), "server.http_address") {
		t.Fatalf("Load() invalid config error = %v", err)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "config.json"))
	if err == nil || !strings.Contains(err.Error(), "is required") {
		t.Fatalf("Load() missing config error = %v", err)
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
