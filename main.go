package main

import (
	"log"
	"os"

	"texting-dojo/handlers"
	"texting-dojo/models"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

func main() {
	app := pocketbase.New()

	app.OnBootstrap().BindFunc(func(e *core.BootstrapEvent) error {
		if err := e.Next(); err != nil {
			return err
		}
		if err := models.RegisterCollections(e.App); err != nil {
			return err
		}
		return models.SeedContent(e.App)
	})

	if err := handlers.InitTemplates(); err != nil {
		log.Fatal("Failed to load templates:", err)
	}

	handlers.InitLLMClient()
	handlers.RegisterRoutes(app)

	if err := app.Start(); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
