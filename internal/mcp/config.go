package mcp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Servers map[string]ServerConfig
}

type ServerConfig struct {
	Name    string            `yaml:"name,omitempty"`
	Type    string            `yaml:"type"`
	Command string            `yaml:"command"`
	Args    []string          `yaml:"args"`
	Env     map[string]string `yaml:"env"`
	URL     string            `yaml:"url"`
	Headers map[string]string `yaml:"headers"`
}

const (
	serverTypeStdio = "stdio"
	serverTypeHTTP  = "http"
)

var (
	homeDir      = os.UserHomeDir
	warnf        = defaultWarnf
	envPattern   = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)\}`)
	lookupEnvVar = os.LookupEnv
)

func LoadConfig(root string) (Config, error) {
	cfg := Config{Servers: make(map[string]ServerConfig)}

	if home, err := homeDir(); err == nil && home != "" {
		mergeServers(cfg.Servers, loadLayer(filepath.Join(home, ".tilcode", "config.yaml")))
	} else if err != nil {
		warnf("mcp: cannot resolve home directory: %v", err)
	}

	mergeServers(cfg.Servers, loadLayer(filepath.Join(root, ".tilcode.yaml")))
	return cfg, nil
}

func mergeServers(dst map[string]ServerConfig, src map[string]ServerConfig) {
	for name, server := range src {
		dst[name] = server
	}
}

func loadLayer(path string) map[string]ServerConfig {
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			warnf("mcp: cannot read %s: %v", path, err)
		}
		return nil
	}

	var raw struct {
		Servers yaml.Node `yaml:"mcp_servers"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		warnf("mcp: invalid YAML in %s: %v", path, err)
		return nil
	}

	rawServers := decodeServers(path, raw.Servers)
	servers := make(map[string]ServerConfig)
	for name, server := range rawServers {
		expanded := expandServer(name, server)
		if !validServer(name, expanded) {
			continue
		}
		servers[name] = expanded
	}
	return servers
}

func decodeServers(path string, node yaml.Node) map[string]ServerConfig {
	if node.Kind == 0 {
		return nil
	}
	switch node.Kind {
	case yaml.MappingNode:
		var servers map[string]ServerConfig
		if err := node.Decode(&servers); err != nil {
			warnf("mcp: invalid mcp_servers in %s: %v", path, err)
			return nil
		}
		return servers
	case yaml.SequenceNode:
		var list []ServerConfig
		if err := node.Decode(&list); err != nil {
			warnf("mcp: invalid mcp_servers in %s: %v", path, err)
			return nil
		}
		servers := make(map[string]ServerConfig)
		for _, server := range list {
			name := server.Name
			if name == "" {
				warnf("mcp: skipping unnamed server in %s", path)
				continue
			}
			server.Name = ""
			server.Type = inferServerType(server)
			servers[name] = server
		}
		return servers
	default:
		warnf("mcp: invalid mcp_servers in %s: expected mapping or sequence", path)
		return nil
	}
}

func inferServerType(server ServerConfig) string {
	if server.Type != "" {
		return server.Type
	}
	if server.Command != "" {
		return serverTypeStdio
	}
	if server.URL != "" {
		return serverTypeHTTP
	}
	return ""
}

func expandServer(name string, server ServerConfig) ServerConfig {
	server.Env = expandMap(name, "env", server.Env)
	server.Headers = expandMap(name, "headers", server.Headers)
	return server
}

func expandMap(serverName, field string, values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	expanded := make(map[string]string, len(values))
	for key, value := range values {
		expanded[key] = envPattern.ReplaceAllStringFunc(value, func(match string) string {
			parts := envPattern.FindStringSubmatch(match)
			if len(parts) != 2 {
				return match
			}
			if v, ok := lookupEnvVar(parts[1]); ok {
				return v
			}
			warnf("mcp: server %q %s references undefined environment variable %s", serverName, field, parts[1])
			return ""
		})
	}
	return expanded
}

func validServer(name string, server ServerConfig) bool {
	switch server.Type {
	case serverTypeStdio:
		if server.Command == "" {
			warnf("mcp: skipping server %q: stdio server requires command", name)
			return false
		}
		return true
	case serverTypeHTTP:
		if server.URL == "" {
			warnf("mcp: skipping server %q: http server requires url", name)
			return false
		}
		return true
	default:
		warnf("mcp: skipping server %q: unsupported or missing type %q", name, server.Type)
		return false
	}
}

func defaultWarnf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}
