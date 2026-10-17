package main

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strings"

	"texting-dojo/handlers"
	"texting-dojo/internal/config"
	"texting-dojo/internal/debuglog"
	"texting-dojo/models"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

const configPath = "config.json"

func main() {
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatal(err)
	}
	machineIP := primaryIPv4Address()
	if err := useServerHostForLLM(&cfg, machineIP); err != nil {
		log.Fatal(err)
	}
	debuglog.SetEnabled(cfg.Debug)

	args, err := configuredArgs(os.Args, cfg)
	if err != nil {
		log.Fatal(err)
	}
	os.Args = args

	debuglog.Printf("startup: loaded %s", configPath)
	debuglog.Printf("startup: creating PocketBase application")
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
	debuglog.Printf("startup: templates loaded")

	services := handlers.NewAppServices(app, cfg)
	handlers.RegisterRoutes(app, services)
	debuglog.Printf("startup: services and routes registered")
	logStartupURLs(cfg.Server.HTTPAddress, machineIP)

	// Stop the scheduler goroutine cleanly when the server shuts down.
	app.OnTerminate().BindFunc(func(e *core.TerminateEvent) error {
		if services != nil && services.Scheduler != nil {
			services.Scheduler.Stop()
		}
		return e.Next()
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func configuredArgs(args []string, cfg config.Config) ([]string, error) {
	if len(args) != 2 || args[1] != "serve" {
		return nil, fmt.Errorf("run the application as %q; server and debug settings are configured only in %s", "texting-dojo.exe serve", configPath)
	}
	return []string{args[0], "serve", "--http=" + cfg.Server.HTTPAddress}, nil
}

func useServerHostForLLM(cfg *config.Config, machineIP net.IP) error {
	if !cfg.LLM.UseServerHost {
		return nil
	}
	if machineIP == nil || machineIP.To4() == nil || machineIP.IsLoopback() || machineIP.IsLinkLocalUnicast() {
		return fmt.Errorf("llm.use_server_host requires a usable LAN IPv4 address")
	}
	endpoint, err := url.Parse(cfg.LLM.BaseURL)
	if err != nil {
		return fmt.Errorf("parse llm.base_url: %w", err)
	}
	port := endpoint.Port()
	if port == "" {
		return fmt.Errorf("llm.base_url must include a port when llm.use_server_host is true")
	}
	endpoint.Host = net.JoinHostPort(machineIP.To4().String(), port)
	cfg.LLM.BaseURL = strings.TrimRight(endpoint.String(), "/")
	return nil
}

func logStartupURLs(address string, machineIP net.IP) {
	endpoint, err := startupURL(address, machineIP)
	if err != nil {
		log.Printf("Server is listening on %s, but no LAN IPv4 address could be determined: %v", address, err)
		return
	}
	log.Printf("Open Texting Dojo: %s", endpoint)
}

func startupURL(address string, primaryIP net.IP) (string, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return "", err
	}

	host = strings.Trim(host, "[]")
	if host != "0.0.0.0" && host != "::" {
		return "http://" + net.JoinHostPort(host, port), nil
	}
	if primaryIP == nil || primaryIP.To4() == nil || primaryIP.IsLoopback() || primaryIP.IsLinkLocalUnicast() {
		return "", fmt.Errorf("no usable LAN IPv4 address")
	}
	return "http://" + net.JoinHostPort(primaryIP.To4().String(), port), nil
}

func primaryIPv4Address() net.IP {
	connection, err := net.Dial("udp", "1.1.1.1:80")
	if err != nil {
		return nil
	}
	defer connection.Close()

	address, ok := connection.LocalAddr().(*net.UDPAddr)
	if !ok {
		return nil
	}
	return address.IP.To4()
}
