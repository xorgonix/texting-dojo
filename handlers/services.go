package handlers

import (
	"log"
	"time"

	"texting-dojo/internal/config"
	"texting-dojo/llm"

	"github.com/pocketbase/pocketbase/core"
)

type AppServices struct {
	Engine    *llm.PersonaEngine
	Scheduler *Scheduler
	Config    config.Config
}

func NewAppServices(app core.App, cfg config.Config) *AppServices {
	log.Printf("LLM config: base=%s model=%s timeout=%ds", cfg.LLM.BaseURL, cfg.LLM.Model, cfg.LLM.TimeoutSeconds)

	client := llm.NewClient(
		cfg.LLM.BaseURL,
		cfg.LLM.APIKey,
		cfg.LLM.Model,
		time.Duration(cfg.LLM.TimeoutSeconds)*time.Second,
	)
	engine := llm.NewPersonaEngine(client)

	if err := client.HealthCheck(); err != nil {
		log.Printf("LLM health check FAILED: %v", err)
	} else {
		log.Printf("LLM health check OK: %s (%s)", cfg.LLM.BaseURL, cfg.LLM.Model)
	}

	return &AppServices{
		Engine: engine,
		Scheduler: NewScheduler(
			app,
			engine,
			time.Duration(cfg.Scheduler.PollIntervalSeconds)*time.Second,
		),
		Config: cfg,
	}
}
