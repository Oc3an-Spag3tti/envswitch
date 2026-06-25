package config

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func writeEnvFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write %s: %v", name, err)
	}
	return path
}

func TestNewConfigDetectsEnvs(t *testing.T) {
	tmp := t.TempDir()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.Chdir(oldwd)
	}()

	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}

	writeEnvFile(t, tmp, ".env.dev", "DB=dev\n")
	writeEnvFile(t, tmp, ".env.prod", "DB=prod\n")

	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig failed: %v", err)
	}

	names := cfg.ListEnvNames()
	sort.Strings(names)
	if !reflect.DeepEqual(names, []string{"dev", "prod"}) {
		t.Fatalf("expected env names [dev prod], got %v", names)
	}

	if cfg.Current != "" {
		t.Fatalf("expected no active environment, got %q", cfg.Current)
	}
}

func TestNewConfigDetectsCurrentEnv(t *testing.T) {
	tmp := t.TempDir()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.Chdir(oldwd)
	}()

	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}

	writeEnvFile(t, tmp, ".env.local", "API_KEY=abc123\n")
	writeEnvFile(t, tmp, ".env", "API_KEY=abc123\n")

	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig failed: %v", err)
	}

	if cfg.Current != "local" {
		t.Fatalf("expected current environment local, got %q", cfg.Current)
	}
}
