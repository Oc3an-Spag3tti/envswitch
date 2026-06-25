package switcher

import (
	"crypto/md5"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Oc3an-Spag3tti/envswitch/internal/config"
)

// Switcher handles switching between environments
type Switcher struct {
	cfg *config.Config
}

// New creates a new Switcher
func New(cfg *config.Config) *Switcher {
	return &Switcher{cfg: cfg}
}

// SwitchResult holds information about a switch operation
type SwitchResult struct {
	Environment string
	SourcePath  string
	TargetPath  string
	BackupPath  string
	UsedSymlink bool
	Message     string
	FileSize    int64
	Timestamp   time.Time
}

// Switch changes the active environment
func (s *Switcher) Switch(envName string) (*SwitchResult, error) {
	// Validate environment exists
	if !s.cfg.HasEnvFile(envName) {
		return nil, fmt.Errorf("environment '%s' not found. Available: %v", envName, s.cfg.ListEnvNames())
	}

	envFile := s.cfg.GetEnvFile(envName)
	targetPath := filepath.Join(s.cfg.ProjectRoot, ".env")
	timestamp := time.Now()

	// Create backup of existing .env if it exists
	backupPath := ""
	if _, err := os.Stat(targetPath); err == nil {
		var backupErr error
		backupPath, backupErr = s.createBackup(targetPath, timestamp)
		if backupErr != nil {
			return nil, fmt.Errorf("failed to create backup: %w", backupErr)
		}
	}

	// Copy .env.* to .env
	fileSize, err := s.copyEnvFile(envFile.Path, targetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to switch environment: %w", err)
	}

	result := &SwitchResult{
		Environment: envName,
		SourcePath:  envFile.Path,
		TargetPath:  targetPath,
		BackupPath:  backupPath,
		UsedSymlink: false,
		FileSize:    fileSize,
		Timestamp:   timestamp,
		Message:     fmt.Sprintf("Successfully switched to '%s' environment", envName),
	}

	return result, nil
}

// copyEnvFile copies the source .env file to .env
func (s *Switcher) copyEnvFile(src, dst string) (int64, error) {
	srcFile, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer srcFile.Close()

	// Get file size
	srcInfo, err := os.Stat(src)
	if err != nil {
		return 0, err
	}

	// Create .env with same permissions
	dstFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, srcInfo.Mode())
	if err != nil {
		return 0, err
	}
	defer dstFile.Close()

	size, err := io.Copy(dstFile, srcFile)
	if err != nil {
		return 0, err
	}

	return size, nil
}

// createBackup creates a timestamped backup of the current .env
func (s *Switcher) createBackup(envPath string, timestamp time.Time) (string, error) {
	content, err := ioutil.ReadFile(envPath)
	if err != nil {
		return "", err
	}

	// Generate backup filename with timestamp
	backupName := fmt.Sprintf(".env.backup-%d-%02d-%02d-%02d%02d%02d-%09d",
		timestamp.Year(),
		timestamp.Month(),
		timestamp.Day(),
		timestamp.Hour(),
		timestamp.Minute(),
		timestamp.Second(),
		timestamp.Nanosecond(),
	)
	backupPath := filepath.Join(s.cfg.BackupDir, backupName)

	if err := ioutil.WriteFile(backupPath, content, 0600); err != nil {
		return "", err
	}

	return backupPath, nil
}

// Restore restores a .env from a backup
func (s *Switcher) Restore(backupPath string) (*SwitchResult, error) {
	// Validate backup exists
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("backup file not found: %s", backupPath)
	}

	targetPath := filepath.Join(s.cfg.ProjectRoot, ".env")
	timestamp := time.Now()

	// Create backup of current .env before restoring
	newBackupPath := ""
	if _, err := os.Stat(targetPath); err == nil {
		var backupErr error
		newBackupPath, backupErr = s.createBackup(targetPath, timestamp)
		if backupErr != nil {
			return nil, fmt.Errorf("failed to create backup: %w", backupErr)
		}
	}

	// Copy backup to .env
	fileSize, err := s.copyEnvFile(backupPath, targetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to restore from backup: %w", err)
	}

	result := &SwitchResult{
		Environment: "restored",
		SourcePath:  backupPath,
		TargetPath:  targetPath,
		BackupPath:  newBackupPath,
		UsedSymlink: false,
		FileSize:    fileSize,
		Timestamp:   timestamp,
		Message:     fmt.Sprintf("Successfully restored from backup: %s", filepath.Base(backupPath)),
	}

	return result, nil
}

// ListBackups returns all backup files
func (s *Switcher) ListBackups() ([]string, error) {
	entries, err := ioutil.ReadDir(s.cfg.BackupDir)
	if err != nil {
		return nil, err
	}

	var backups []string
	for _, entry := range entries {
		if !entry.IsDir() && entry.Name()[0] != '.' {
			backups = append(backups, filepath.Join(s.cfg.BackupDir, entry.Name()))
		}
	}

	return backups, nil
}

// CleanBackups removes old backup files (older than days)
func (s *Switcher) CleanBackups(days int) (int, error) {
	backups, err := s.ListBackups()
	if err != nil {
		return 0, err
	}

	cutoff := time.Now().AddDate(0, 0, -days)
	cleaned := 0

	for _, backupPath := range backups {
		info, err := os.Stat(backupPath)
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoff) {
			if err := os.Remove(backupPath); err == nil {
				cleaned++
			}
		}
	}

	return cleaned, nil
}

// GetCurrentEnv returns the name of the currently active environment
func (s *Switcher) GetCurrentEnv() string {
	return s.cfg.Current
}

// GetEnvFileHash returns MD5 hash of a .env file for comparison
func (s *Switcher) GetEnvFileHash(envName string) (string, error) {
	content, err := s.cfg.ReadEnvContent(envName)
	if err != nil {
		return "", err
	}

	hash := md5.Sum([]byte(content))
	return fmt.Sprintf("%x", hash), nil
}

// CompareEnvs compares two environments and returns differences
func (s *Switcher) CompareEnvs(env1, env2 string) (map[string]interface{}, error) {
	content1, err := s.cfg.ReadEnvContent(env1)
	if err != nil {
		return nil, err
	}

	content2, err := s.cfg.ReadEnvContent(env2)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"env1":        env1,
		"env2":        env2,
		"same_hash":   hashString(content1) == hashString(content2),
		"size1":       len(content1),
		"size2":       len(content2),
		"differences": findDifferences(content1, content2),
	}, nil
}

// Helper functions

func hashString(s string) string {
	hash := md5.Sum([]byte(s))
	return fmt.Sprintf("%x", hash)
}

func findDifferences(content1, content2 string) []string {
	// Simple diff: show lines that are different
	// More advanced implementations would use proper diff algorithms
	lines1 := make(map[string]bool)
	for _, line := range readLines(content1) {
		lines1[line] = true
	}

	var diffs []string
	for _, line := range readLines(content2) {
		if !lines1[line] {
			diffs = append(diffs, line)
		}
	}

	return diffs
}

func readLines(content string) []string {
	if content == "" {
		return nil
	}

	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return lines
}
