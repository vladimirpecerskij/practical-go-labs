package main

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

type AppConfig struct {
	ListenAddr string
	AuthToken  string
	LogLevel   int
}

// Приложение B: Загрузка конфигурации с подстановкой переменных окружения ${VAR} и валидацией
func LoadConfigFromTemplate(rawConfig string) (AppConfig, error) {
	expanded := os.ExpandEnv(rawConfig)
	cfg := AppConfig{ListenAddr: ":8080", LogLevel: 1}

	for _, line := range strings.Split(expanded, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key, val := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		switch key {
		case "listen_addr":
			if val != "" {
				cfg.ListenAddr = val
			}
		case "auth_token":
			cfg.AuthToken = val
		case "log_level":
			lvl, err := strconv.Atoi(val)
			if err != nil || lvl < -1 || lvl > 5 {
				return cfg, errors.New("invalid log_level: must be between -1 and 5")
			}
			cfg.LogLevel = lvl
		}
	}
	if cfg.AuthToken == "" {
		return cfg, errors.New("auth_token must be set via environment variable")
	}
	return cfg, nil
}
