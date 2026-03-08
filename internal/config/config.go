package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

// Context represents a single named connection profile
type Context struct {
	BaseURL     string `yaml:"base_url" json:"base_url"`
	Username    string `yaml:"username" json:"username"`
	Tenant      string `yaml:"tenant" json:"tenant"`
	Environment string `yaml:"environment" json:"environment"`
}

// Config is the top-level structure stored in ~/.eisapi/config.yaml
type Config struct {
	CurrentContext string             `yaml:"current_context" json:"current_context"`
	Contexts       map[string]Context `yaml:"contexts" json:"contexts"`
}

var (
	configDir  string
	configPath string
	once       sync.Once
)

// Dir returns the eisapi config directory (~/.eisapi)
func Dir() string {
	once.Do(func() {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error finding home directory:", err)
			os.Exit(1)
		}
		configDir = filepath.Join(home, ".eisapi")
	})
	return configDir
}

// Path returns the full path to the config file
func Path() string {
	return filepath.Join(Dir(), "config.yaml")
}

// Load reads the config from disk. Returns a default Config if the file doesn't exist.
func Load() (*Config, error) {
	cfg := &Config{
		Contexts: make(map[string]Context),
	}

	data, err := os.ReadFile(Path())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	if cfg.Contexts == nil {
		cfg.Contexts = make(map[string]Context)
	}

	return cfg, nil
}

// Save writes the config to disk
func Save(cfg *Config) error {
	if err := os.MkdirAll(Dir(), 0700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(Path(), data, 0600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}

	return nil
}

// CurrentContext returns the active context based on flag override or config file
func CurrentContext(flagOverride string) (*Context, string, error) {
	cfg, err := Load()
	if err != nil {
		return nil, "", err
	}

	name := flagOverride
	if name == "" {
		name = cfg.CurrentContext
	}

	if name == "" {
		return nil, "", fmt.Errorf("no context set. Run 'eisapi context create' first")
	}

	ctx, ok := cfg.Contexts[name]
	if !ok {
		return nil, "", fmt.Errorf("context %q not found. Run 'eisapi context list' to see available contexts", name)
	}

	return &ctx, name, nil
}

// ServiceURL returns the full base URL for a given service name,
// accounting for the environment (local uses ports, remote uses path routing).
func (c *Context) ServiceURL(serviceName string) string {
	return ServiceBaseURL(c.Environment, c.BaseURL, serviceName)
}
