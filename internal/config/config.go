package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	ProtocolAnthropic = "anthropic"
	ProtocolOpenAI    = "openai"
)

type Config struct {
	Providers                []ProviderConfig `yaml:"providers"`
	EnableSubAgentBackground *bool            `yaml:"enableSubAgentBackground,omitempty"`
	Features                 FeaturesConfig   `yaml:"features,omitempty"`
}

type FeaturesConfig struct {
	CoordinatorMode bool `yaml:"coordinator_mode"`
	ForkTeammate    bool `yaml:"fork_teammate"`
}

type ProviderConfig struct {
	Name          string `yaml:"name"`
	Protocol      string `yaml:"protocol"`
	BaseURL       string `yaml:"base_url"`
	APIKey        string `yaml:"api_key"`
	Model         string `yaml:"model"`
	Thinking      bool   `yaml:"thinking"`
	ContextWindow int    `yaml:"context_window"`
}

func (p ProviderConfig) EffectiveContextWindow() int {
	if p.ContextWindow > 0 {
		return p.ContextWindow
	}
	switch p.Protocol {
	case ProtocolOpenAI:
		return DefaultOpenAIContextWindow
	case ProtocolAnthropic:
		return DefaultAnthropicContextWindow
	default:
		return DefaultAnthropicContextWindow
	}
}

func (c Config) EffectiveEnableSubAgentBackground() bool {
	if c.EnableSubAgentBackground == nil {
		return true
	}
	return *c.EnableSubAgentBackground
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件 %q 失败: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析 YAML 配置 %q 失败: %w", path, err)
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c Config) validate() error {
	if len(c.Providers) == 0 {
		return fmt.Errorf("providers 不能为空")
	}
	for i, provider := range c.Providers {
		prefix := fmt.Sprintf("providers[%d]", i)
		if strings.TrimSpace(provider.Name) == "" {
			return fmt.Errorf("%s.name 不能为空", prefix)
		}
		if strings.TrimSpace(provider.Protocol) == "" {
			return fmt.Errorf("%s.protocol 不能为空", prefix)
		}
		switch provider.Protocol {
		case ProtocolAnthropic, ProtocolOpenAI:
		default:
			return fmt.Errorf("%s.protocol 必须是 %q 或 %q", prefix, ProtocolAnthropic, ProtocolOpenAI)
		}
		if strings.TrimSpace(provider.APIKey) == "" {
			return fmt.Errorf("%s.api_key 不能为空", prefix)
		}
		if strings.TrimSpace(provider.Model) == "" {
			return fmt.Errorf("%s.model 不能为空", prefix)
		}
	}
	return nil
}
