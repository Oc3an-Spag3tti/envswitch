package config

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

// EnvFile represents a .env variant file
type EnvFile struct {
	Name     string // e.g., "dev", "prod", "local"
	Path     string // full file path
	Size     int64  // file size in bytes
	Modified string // last modified time
}

// Config holds all application configuration
type Config struct {
	ProjectRoot string    // root directory where .env files are
	EnvFiles    []EnvFile // all available .env.* files
	Current     string    // currently active environment (if any)
	BackupDir   string    // directory for backups
}

// NewConfig initializes configuration from current directory
func NewConfig() (*Config, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get working directory: %w", err)
	}

	cfg := &Config{
		ProjectRoot: root,
		BackupDir:   filepath.Join(root, ".envswitch-backups"),
	}

	// Create backup directory if it doesn't exist
	if err := os.MkdirAll(cfg.BackupDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create backup directory: %w", err)
	}

	// Find all .env.* files
	if err := cfg.scanEnvFiles(); err != nil {
		return nil, err
	}

	// Detect currently active environment
	cfg.detectCurrent()

	return cfg, nil
}

// scanEnvFiles finds all .env.* files in the project root
func (c *Config) scanEnvFiles() error {
	entries, err := ioutil.ReadDir(c.ProjectRoot)
	if err != nil {
		return fmt.Errorf("failed to read directory: %w", err)
	}

	c.EnvFiles = []EnvFile{}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		// Match .env.* pattern
		if strings.HasPrefix(name, ".env.") {
			envName := strings.TrimPrefix(name, ".env.")
			// Skip hidden files like .env.swp
			if !strings.HasPrefix(envName, ".") && envName != "" {
				c.EnvFiles = append(c.EnvFiles, EnvFile{
					Name:     envName,
					Path:     filepath.Join(c.ProjectRoot, name),
					Size:     entry.Size(),
					Modified: entry.ModTime().Format("2006-01-02 15:04:05"),
				})
			}
		}
	}

	if len(c.EnvFiles) == 0 {
		return fmt.Errorf("no .env.* files found in %s", c.ProjectRoot)
	}

	return nil
}

// detectCurrent detects which environment is currently active
func (c *Config) detectCurrent() {
	envPath := filepath.Join(c.ProjectRoot, ".env")

	// If no .env exists, no environment is active
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		c.Current = ""
		return
	}

	// Try to match .env content with one of the .env.* files
	content, err := ioutil.ReadFile(envPath)
	if err != nil {
		return
	}

	for _, ef := range c.EnvFiles {
		otherContent, err := ioutil.ReadFile(ef.Path)
		if err != nil {
			continue
		}

		// Simple content matching
		if string(content) == string(otherContent) {
			c.Current = ef.Name
			return
		}
	}

	// If can't match exactly, check if it's a symlink
	link, err := os.Readlink(envPath)
	if err == nil && strings.Contains(link, ".env.") {
		// Extract environment name from symlink target
		parts := strings.Split(filepath.Base(link), ".")
		if len(parts) >= 3 {
			c.Current = strings.Join(parts[2:], ".")
		}
	}
}

// GetEnvFile returns EnvFile by name, or nil if not found
func (c *Config) GetEnvFile(name string) *EnvFile {
	for i := range c.EnvFiles {
		if c.EnvFiles[i].Name == name {
			return &c.EnvFiles[i]
		}
	}
	return nil
}

// HasEnvFile checks if an environment exists
func (c *Config) HasEnvFile(name string) bool {
	return c.GetEnvFile(name) != nil
}

// ListEnvNames returns list of all environment names
func (c *Config) ListEnvNames() []string {
	names := make([]string, len(c.EnvFiles))
	for i, f := range c.EnvFiles {
		names[i] = f.Name
	}
	return names
}

// ReadEnvContent reads the content of a .env file
func (c *Config) ReadEnvContent(name string) (string, error) {
	ef := c.GetEnvFile(name)
	if ef == nil {
		return "", fmt.Errorf("environment '%s' not found", name)
	}

	content, err := ioutil.ReadFile(ef.Path)
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", ef.Path, err)
	}

	return string(content), nil
}

// ValidateEnvFile checks if a .env file has required variables
func (c *Config) ValidateEnvFile(name string, required []string) error {
	content, err := c.ReadEnvContent(name)
	if err != nil {
		return err
	}

	if len(required) == 0 {
		return nil // No validation needed
	}

	missing := []string{}
	for _, req := range required {
		if !strings.Contains(content, req+"=") {
			missing = append(missing, req)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required variables in .env.%s: %v", name, missing)
	}

	return nil
}
