// Package config loads harness settings from a YAML file, with environment
// variables overriding individual fields.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds everything the harness needs to run: which provider to talk
// to, where tools are allowed to touch the filesystem, and what they may
// do there without asking.
type Config struct {
	Provider struct {
		Name      string `yaml:"name"`     // e.g. "anthropic"
		Endpoint  string `yaml:"endpoint"` // base URL, Anthropic-compatible
		Model     string `yaml:"model"`
		APIKeyEnv string `yaml:"api_key_env"` // name of the env var holding the key
	} `yaml:"provider"`

	Agent struct {
		MaxSteps int `yaml:"max_steps"`
	} `yaml:"agent"`

	Tools struct {
		WorkspaceRoot string `yaml:"workspace_root"`
		BashTimeoutS  int    `yaml:"bash_timeout_s"`
	} `yaml:"tools"`

	// Permissions controls which bash commands and file writes/edits may
	// run without an interactive prompt. Allow/Deny are regular
	// expressions matched against the action (the shell command, or
	// "write_file: path" / "edit_file: path"). A small built-in deny-list
	// (rm -rf /, mkfs, dd to a device, fork bombs, curl|sh) always applies
	// on top of this, regardless of Allow or the --yes flag.
	Permissions struct {
		Allow []string `yaml:"allow"`
		Deny  []string `yaml:"deny"`
	} `yaml:"permissions"`

	// Sessions controls where conversation history is saved for resume.
	Sessions struct {
		Dir string `yaml:"dir"`
	} `yaml:"sessions"`
}

// Default returns a Config with sane defaults for local use.
func Default() Config {
	var c Config
	c.Provider.Name = "anthropic"
	c.Provider.Endpoint = "https://api.anthropic.com"
	c.Provider.Model = "claude-sonnet-4-5"
	c.Provider.APIKeyEnv = "ANTHROPIC_API_KEY"
	c.Agent.MaxSteps = 20
	c.Tools.WorkspaceRoot = "."
	c.Tools.BashTimeoutS = 30
	c.Sessions.Dir = "sessions"
	return c
}

// Load reads a YAML config file (if path is non-empty and exists) on top of
// Default, then applies environment overrides.
func Load(path string) (Config, error) {
	cfg := Default()

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			if !os.IsNotExist(err) {
				return cfg, fmt.Errorf("reading config %s: %w", path, err)
			}
		} else if err := yaml.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("parsing config %s: %w", path, err)
		}
	}

	applyEnvOverrides(&cfg)
	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("HARNESS_PROVIDER"); v != "" {
		cfg.Provider.Name = v
	}
	if v := os.Getenv("HARNESS_ENDPOINT"); v != "" {
		cfg.Provider.Endpoint = v
	}
	if v := os.Getenv("HARNESS_MODEL"); v != "" {
		cfg.Provider.Model = v
	}
	if v := os.Getenv("HARNESS_API_KEY_ENV"); v != "" {
		cfg.Provider.APIKeyEnv = v
	}
	if v := os.Getenv("HARNESS_WORKSPACE_ROOT"); v != "" {
		cfg.Tools.WorkspaceRoot = v
	}
	if v := os.Getenv("HARNESS_SESSIONS_DIR"); v != "" {
		cfg.Sessions.Dir = v
	}
}

// APIKey resolves the provider's API key from the environment variable
// named by Provider.APIKeyEnv. It never logs or returns the variable name
// alongside the value in error messages that could be printed verbatim.
func (c Config) APIKey() (string, error) {
	key := os.Getenv(c.Provider.APIKeyEnv)
	if key == "" {
		return "", fmt.Errorf("environment variable %s is not set", c.Provider.APIKeyEnv)
	}
	return key, nil
}
