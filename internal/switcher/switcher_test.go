package switcher

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Oc3an-Spag3tti/envswitch/internal/config"
)

func writeEnvFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write %s: %v", name, err)
	}
	return path
}

func TestSwitchCreatesEnvFile(t *testing.T) {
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

	writeEnvFile(t, tmp, ".env.dev", "KEY=DEV\n")

	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatalf("NewConfig failed: %v", err)
	}

	sw := New(cfg)
	result, err := sw.Switch("dev")
	if err != nil {
		t.Fatalf("Switch failed: %v", err)
	}

	if result.Environment != "dev" {
		t.Fatalf("expected environment dev, got %s", result.Environment)
	}

	content, err := os.ReadFile(filepath.Join(tmp, ".env"))
	if err != nil {
		t.Fatalf("failed to read .env: %v", err)
	}
	if string(content) != "KEY=DEV\n" {
		t.Fatalf("expected .env content, got %q", string(content))
	}
}

func TestRestoreBackup(t *testing.T) {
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

	writeEnvFile(t, tmp, ".env.dev", "KEY=DEV\n")
	writeEnvFile(t, tmp, ".env", "KEY=OLD\n")

	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatalf("NewConfig failed: %v", err)
	}

	sw := New(cfg)
	result, err := sw.Switch("dev")
	if err != nil {
		t.Fatalf("Switch failed: %v", err)
	}

	if result.BackupPath == "" {
		t.Fatal("expected backup path after switch")
	}

	restored, err := sw.Restore(result.BackupPath)
	if err != nil {
		t.Fatalf("Restore failed: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmp, ".env"))
	if err != nil {
		t.Fatalf("failed to read .env after restore: %v", err)
	}
	if string(content) != "KEY=OLD\n" {
		t.Fatalf("expected restored content, got %q", string(content))
	}
	if restored.SourcePath != result.BackupPath {
		t.Fatalf("expected restored source path %s, got %s", result.BackupPath, restored.SourcePath)
	}
}
