package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	c := Default()
	if c.Provider.Name != "anthropic" || c.Agent.MaxSteps != 20 || c.Sessions.Dir != "sessions" {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoad_MissingFileFallsBackToDefaults(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "does-not-exist.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Provider.Model != Default().Provider.Model {
		t.Errorf("expected default model, got %q", c.Provider.Model)
	}
}

func TestLoad_YAMLOverridesDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "harness.yaml")
	yaml := "provider:\n  model: glm-4.6\n  api_key_env: FAKE_KEY\npermissions:\n  allow:\n    - \"^git status\"\n"
	if err := os.WriteFile(path, []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}

	c, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Provider.Model != "glm-4.6" {
		t.Errorf("Model = %q, want glm-4.6", c.Provider.Model)
	}
	if len(c.Permissions.Allow) != 1 || c.Permissions.Allow[0] != "^git status" {
		t.Errorf("Permissions.Allow = %v", c.Permissions.Allow)
	}
}

func TestLoad_EnvOverridesYAML(t *testing.T) {
	t.Setenv("HARNESS_MODEL", "env-model")
	t.Setenv("HARNESS_SESSIONS_DIR", "/tmp/env-sessions")

	c, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if c.Provider.Model != "env-model" {
		t.Errorf("Model = %q, want env-model", c.Provider.Model)
	}
	if c.Sessions.Dir != "/tmp/env-sessions" {
		t.Errorf("Sessions.Dir = %q, want /tmp/env-sessions", c.Sessions.Dir)
	}
}

func TestAPIKey(t *testing.T) {
	c := Default()
	c.Provider.APIKeyEnv = "HARNESS_TEST_KEY_VAR"

	if _, err := c.APIKey(); err == nil {
		t.Error("expected error when env var is unset")
	}

	t.Setenv("HARNESS_TEST_KEY_VAR", "secret-value")
	key, err := c.APIKey()
	if err != nil {
		t.Fatalf("APIKey: %v", err)
	}
	if key != "secret-value" {
		t.Errorf("APIKey = %q, want secret-value", key)
	}
}
