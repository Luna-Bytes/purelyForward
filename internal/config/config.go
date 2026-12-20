package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	APIToken     string
	Domains      []string
	ForwardEmail string
	Suffix       string
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("finding config dir: %w", err)
	}
	return filepath.Join(dir, "luna", "email", ".env"), nil
}

func Load(path string) (*Config, error) {
	env, err := godotenv.Read(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	cfg := &Config{APIToken: env["API_TOKEN"]}
	cfg.ForwardEmail = env["FORWARD_EMAIL"]
	cfg.Suffix = env["SUFFIX"]
	for d := range strings.SplitSeq(env["DOMAINS"], ",") {
		if d = strings.TrimSpace(d); d != "" {
			cfg.Domains = append(cfg.Domains, d)
		}
	}
	return cfg, nil
}
