package config

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
)

type Config struct {
	Server    ServerConfig    `json:"server"`
	LLM       LLMConfig       `json:"llm"`
	Debug     bool            `json:"debug"`
	Scheduler SchedulerConfig `json:"scheduler"`
	Payment   PaymentConfig   `json:"payment"`
	Bunny     BunnyConfig     `json:"bunny"`
}

type ServerConfig struct {
	HTTPAddress string `json:"http_address"`
}

type LLMConfig struct {
	BaseURL        string `json:"base_url"`
	APIKey         string `json:"api_key"`
	Model          string `json:"model"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	UseServerHost  bool   `json:"use_server_host"`
}

type SchedulerConfig struct {
	PollIntervalSeconds int `json:"poll_interval_seconds"`
}

type PaymentConfig struct {
	WebhookSecret string `json:"webhook_secret"`
}

type BunnyConfig struct {
	LibraryID    string `json:"library_id"`
	TokenKey     string `json:"token_key"`
	EmbedBaseURL string `json:"embed_base_url"`
}

func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, fmt.Errorf("configuration file %q is required; copy config.example.json to config.json and update it", path)
		}
		return Config{}, fmt.Errorf("open configuration file %q: %w", path, err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()

	var cfg Config
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse configuration file %q: %w", path, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Config{}, fmt.Errorf("parse configuration file %q: expected a single JSON object", path)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid configuration file %q: %w", path, err)
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.Server.HTTPAddress) == "" {
		return fmt.Errorf("server.http_address is required")
	}
	if _, _, err := net.SplitHostPort(c.Server.HTTPAddress); err != nil {
		return fmt.Errorf("server.http_address must be a host:port value: %w", err)
	}

	endpoint, err := url.ParseRequestURI(c.LLM.BaseURL)
	if err != nil || endpoint.Scheme == "" || endpoint.Host == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") {
		return fmt.Errorf("llm.base_url must be an absolute http or https URL")
	}
	if endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return fmt.Errorf("llm.base_url must not include a query string or fragment")
	}
	if strings.TrimSpace(c.LLM.Model) == "" {
		return fmt.Errorf("llm.model is required")
	}
	if c.LLM.TimeoutSeconds <= 0 {
		return fmt.Errorf("llm.timeout_seconds must be greater than zero")
	}
	if c.Scheduler.PollIntervalSeconds <= 0 {
		return fmt.Errorf("scheduler.poll_interval_seconds must be greater than zero")
	}
	return nil
}
