package config

import (
	"os"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestEffectiveContextWindow(t *testing.T) {
	tests := []struct {
		name string
		cfg  ProviderConfig
		want int
	}{
		{name: "anthropic default", cfg: ProviderConfig{Protocol: ProtocolAnthropic}, want: DefaultAnthropicContextWindow},
		{name: "openai zero", cfg: ProviderConfig{Protocol: ProtocolOpenAI, ContextWindow: 0}, want: DefaultOpenAIContextWindow},
		{name: "override", cfg: ProviderConfig{Protocol: ProtocolAnthropic, ContextWindow: 80000}, want: 80000},
		{name: "unknown default", cfg: ProviderConfig{Protocol: "other"}, want: DefaultAnthropicContextWindow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.EffectiveContextWindow(); got != tt.want {
				t.Fatalf("EffectiveContextWindow() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestConfigExampleContextWindowParses(t *testing.T) {
	data, err := os.ReadFile("../../.tilcode/config.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if err := cfg.validate(); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Providers) == 0 || cfg.Providers[0].ContextWindow == 0 {
		t.Fatalf("context_window not parsed: %+v", cfg.Providers)
	}
}
