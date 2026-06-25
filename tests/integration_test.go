package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBuildBinary(t *testing.T) {
	tmp := t.TempDir()
	cmd := exec.Command("go", "build", "-o", "envswitch", "./cmd")
	cmd.Dir = filepath.Join("..")
	cmd.Env = append(os.Environ(), "GOCACHE="+tmp, "GOTMPDIR="+tmp)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(output))
	}
}
