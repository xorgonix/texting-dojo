package main

import (
	"net"
	"testing"

	"texting-dojo/internal/config"
)

func TestConfiguredArgsUsesConfigOnly(t *testing.T) {
	cfg := config.Config{Server: config.ServerConfig{HTTPAddress: "127.0.0.1:8090"}}
	args, err := configuredArgs([]string{"texting-dojo.exe", "serve"}, cfg)
	if err != nil {
		t.Fatalf("configuredArgs() error = %v", err)
	}
	if len(args) != 3 || args[2] != "--http=127.0.0.1:8090" {
		t.Fatalf("configuredArgs() = %#v", args)
	}

	for _, supplied := range [][]string{
		{"texting-dojo.exe", "serve", "--http=127.0.0.1:9999"},
		{"texting-dojo.exe", "serve", "--debug"},
	} {
		if _, err := configuredArgs(supplied, cfg); err == nil {
			t.Fatalf("configuredArgs(%#v) accepted a configuration flag", supplied)
		}
	}
}

func TestStartupURLUsesOnlyTheMachineLANAddress(t *testing.T) {
	endpoint, err := startupURL("0.0.0.0:8090", net.ParseIP("10.101.87.238"))
	if err != nil {
		t.Fatalf("startupURL() error = %v", err)
	}
	if endpoint != "http://10.101.87.238:8090" {
		t.Fatalf("startupURL() = %q", endpoint)
	}

	if _, err := startupURL("0.0.0.0:8090", net.ParseIP("127.0.0.1")); err == nil {
		t.Fatal("startupURL() accepted a loopback address")
	}
}
