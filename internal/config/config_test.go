package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadValidConfig(t *testing.T) {
	path := writeConfig(t, `
providers:
  - name: Claude
    protocol: anthropic
    api_key: sk-test
    model: claude-test
    thinking: true
  - name: OpenAI
    protocol: openai
    base_url: https://example.test/v1
    api_key: sk-test
    model: gpt-test
features:
  coordinator_mode: true
  fork_teammate: true
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if len(cfg.Providers) != 2 {
		t.Fatalf("expected 2 providers, got %d", len(cfg.Providers))
	}
	if !cfg.Providers[0].Thinking {
		t.Fatalf("expected first provider thinking enabled")
	}
	if !cfg.Features.CoordinatorMode || !cfg.Features.ForkTeammate {
		t.Fatalf("expected features to load: %+v", cfg.Features)
	}
}

func TestLoadValidationErrors(t *testing.T) {
	tests := map[string]string{
		"empty providers": `
providers: []
`,
		"missing api key": `
providers:
  - name: Claude
    protocol: anthropic
    model: claude-test
`,
		"invalid protocol": `
providers:
  - name: Local
    protocol: local
    api_key: sk-test
    model: test
`,
	}

	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Load(writeConfig(t, body))
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err == nil {
		t.Fatal("expected missing file error, got nil")
	}
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}
