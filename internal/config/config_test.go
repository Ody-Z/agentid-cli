package config

import (
	"testing"
	"time"
)

func TestResolvePrefersFlagsOverEnv(t *testing.T) {
	t.Parallel()

	cfg, err := Resolve(GlobalOptions{
		BaseURL: "https://flag.example",
		AGNTKey: "agnt_flag",
		Timeout: "45s",
		JSON:    true,
	}, func(key string) string {
		switch key {
		case "AGENTID_BASE_URL":
			return "https://env.example"
		case "AGENTID_AGNT_KEY":
			return "agnt_env"
		case "AGENTID_TIMEOUT":
			return "10s"
		default:
			return ""
		}
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if cfg.BaseURL != "https://flag.example" {
		t.Fatalf("BaseURL = %q", cfg.BaseURL)
	}
	if cfg.AGNTKey != "agnt_flag" {
		t.Fatalf("AGNTKey = %q", cfg.AGNTKey)
	}
	if cfg.Timeout != 45*time.Second {
		t.Fatalf("Timeout = %v", cfg.Timeout)
	}
	if !cfg.JSON {
		t.Fatal("JSON = false, want true")
	}
}

func TestResolveParsesIntegerTimeoutSeconds(t *testing.T) {
	t.Parallel()

	cfg, err := Resolve(GlobalOptions{
		AGNTKey: "agnt_test",
		Timeout: "15",
	}, func(string) string { return "" })
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if cfg.Timeout != 15*time.Second {
		t.Fatalf("Timeout = %v", cfg.Timeout)
	}
}

func TestResolveRequiresAGNTKey(t *testing.T) {
	t.Parallel()

	_, err := Resolve(GlobalOptions{}, func(string) string { return "" })
	if err == nil {
		t.Fatal("Resolve() error = nil, want error")
	}
}

