package config

import "fmt"

// CreateContext adds a new context and sets it as current
func CreateContext(name string, ctx Context) error {
	cfg, err := Load()
	if err != nil {
		return err
	}

	if _, exists := cfg.Contexts[name]; exists {
		return fmt.Errorf("context %q already exists. Use a different name or delete it first", name)
	}

	cfg.Contexts[name] = ctx
	cfg.CurrentContext = name

	return Save(cfg)
}

// SetContext switches the current context
func SetContext(name string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}

	if _, ok := cfg.Contexts[name]; !ok {
		return fmt.Errorf("context %q not found", name)
	}

	cfg.CurrentContext = name
	return Save(cfg)
}

// DeleteContext removes a context by name
func DeleteContext(name string) error {
	cfg, err := Load()
	if err != nil {
		return err
	}

	if _, ok := cfg.Contexts[name]; !ok {
		return fmt.Errorf("context %q not found", name)
	}

	delete(cfg.Contexts, name)

	if cfg.CurrentContext == name {
		cfg.CurrentContext = ""
	}

	return Save(cfg)
}

// ListContexts returns the config so callers can iterate contexts
func ListContexts() (*Config, error) {
	return Load()
}
