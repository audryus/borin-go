package config_test

import (
	"testing"

	"github.com/audryus/borin-go/config"
)

type Config struct {
	AppName    string `mapstructure:"app_name"`
	AppVersion string `mapstructure:"app_version"`
}

func TestNew(t *testing.T) {
	t.Run("app name", func(t *testing.T) {
		cfg, err := config.New[Config]()
		if err != nil {
			t.Fatalf("Failed to create config: %v", err)
		}
		if cfg.AppName != "MyApp" {
			t.Error("Expected non-empty app name")
		}
	})

	t.Run("app version", func(t *testing.T) {
		cfg, err := config.New[Config]()
		if err != nil {
			t.Fatalf("Failed to create config: %v", err)
		}
		if cfg.AppVersion != "v1.0.0" {
			t.Error("Expected non-empty app version")
		}
	})
}
