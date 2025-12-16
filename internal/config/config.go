package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Category      map[string][]string `json:"categories"`
	DefaultFolder string              `json:"default_folder"`
	Folders       []string            `json:"folders"`
	Settings      struct {
		WatchMode  bool `json:"watch_mode"`
		LogEnabled bool `json:"log_enabled"`
		Workers    int  `json:"workers"`
	} `json:"settings"`
}

var Category map[string][]string
var CachedCategory map[string]string

func LoadConfig() (*Config, error) {

	exe, _ := os.Getwd()

	confiPath := filepath.Join(exe, "assets", "config.json")

	data, err := os.ReadFile(confiPath)

	if err != nil {
		return nil, fmt.Errorf("could not read config: %v", err)
	}
	var cfg Config

	if err = json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid json: %v", err)

	}

	// OPTIONAL: validation
	if cfg.Settings.Workers < 1 {
		cfg.Settings.Workers = 2 // fallback
	}
	if cfg.DefaultFolder == "" {
		cfg.DefaultFolder = "Others"
	}

	Category = cfg.Category

	return &cfg, nil
}
