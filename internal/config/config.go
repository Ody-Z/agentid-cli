package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.agent-id.dev"
	DefaultTimeout = 30 * time.Second
)

type GlobalOptions struct {
	BaseURL string
	AGNTKey string
	Timeout string
	JSON    bool
}

type Config struct {
	BaseURL string
	AGNTKey string
	Timeout time.Duration
	JSON    bool
}

func Resolve(opts GlobalOptions, getenv func(string) string) (Config, error) {
	cfg := Config{
		BaseURL: firstNonEmpty(opts.BaseURL, getenv("AGENTID_BASE_URL"), DefaultBaseURL),
		AGNTKey: firstNonEmpty(opts.AGNTKey, getenv("AGENTID_AGNT_KEY")),
		JSON:    opts.JSON,
	}

	timeout, err := resolveTimeout(opts.Timeout, getenv("AGENTID_TIMEOUT"))
	if err != nil {
		return Config{}, err
	}
	cfg.Timeout = timeout

	if cfg.AGNTKey == "" {
		return Config{}, errors.New("missing AGNT key; set AGENTID_AGNT_KEY or pass --agnt-key")
	}

	return cfg, nil
}

func resolveTimeout(flagValue string, envValue string) (time.Duration, error) {
	raw := firstNonEmpty(flagValue, envValue)
	if raw == "" {
		return DefaultTimeout, nil
	}

	if seconds, err := strconv.Atoi(raw); err == nil {
		if seconds < 0 {
			return 0, fmt.Errorf("invalid timeout %q", raw)
		}
		return time.Duration(seconds) * time.Second, nil
	}

	duration, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid timeout %q", raw)
	}
	if duration < 0 {
		return 0, fmt.Errorf("invalid timeout %q", raw)
	}

	return duration, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}

	return ""
}

