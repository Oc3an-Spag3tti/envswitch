package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Oc3an-Spag3tti/envswitch/internal/config"
	"github.com/Oc3an-Spag3tti/envswitch/internal/switcher"
	"github.com/Oc3an-Spag3tti/envswitch/internal/ui"
)

const Version = "1.0.0"

func main() {
	// Global flags
	quietFlag := flag.Bool("q", false, "quiet mode (minimal output)")
	noColorFlag := flag.Bool("no-color", false, "disable colored output")
	helpFlag := flag.Bool("h", false, "show help")
	versionFlag := flag.Bool("v", false, "show version")

	flag.Parse()

	if *helpFlag {
		printHelp()
		os.Exit(0)
	}

	if *versionFlag {
		fmt.Printf("envswitch v%s\n", Version)
		os.Exit(0)
	}

	// Initialize UI
	uiPrinter := ui.New(*noColorFlag)

	// Initialize configuration
	cfg, err := config.NewConfig()
	if err != nil {
		uiPrinter.PrintError("Configuration Error", err)
		os.Exit(1)
	}

	// Initialize switcher
	sw := switcher.New(cfg)

	// Get command
	args := flag.Args()
	if len(args) == 0 {
		uiPrinter.PrintUsage()
		os.Exit(0)
	}

	command := args[0]
	subArgs := args[1:]

	// Handle commands
	switch command {
	case "switch":
		handleSwitch(sw, uiPrinter, subArgs, *quietFlag)

	case "list":
		handleList(cfg, uiPrinter)

	case "current":
		handleCurrent(sw, uiPrinter)

	case "info":
		handleInfo(cfg, uiPrinter, subArgs)

	case "diff":
		handleDiff(sw, uiPrinter, subArgs)

	case "backup":
		handleBackup(sw, uiPrinter, subArgs)

	case "--help", "-h":
		uiPrinter.PrintUsage()

	default:
		// Assume it's environment name if no command matches
		handleSwitch(sw, uiPrinter, args, *quietFlag)
	}
}

func handleSwitch(sw *switcher.Switcher, u *ui.UI, args []string, quiet bool) {
	if len(args) == 0 {
		u.Error("No environment specified")
		fmt.Println("Usage: envswitch switch <environment>")
		os.Exit(1)
	}

	envName := args[0]

	result, err := sw.Switch(envName)
	if err != nil {
		u.PrintError("Switch Failed", err)
		os.Exit(1)
	}

	if !quiet {
		u.Success(fmt.Sprintf("Switched to '%s' environment", envName))
		if result.BackupPath != "" {
			u.Info(fmt.Sprintf("Backup created: %s", filepath.Base(result.BackupPath)))
		}
	}
}

func handleList(cfg *config.Config, u *ui.UI) {
	u.PrintEnvList(cfg.ListEnvNames(), cfg.Current)
}

func handleCurrent(sw *switcher.Switcher, u *ui.UI) {
	current := sw.GetCurrentEnv()
	if current == "" {
		u.Info("No active environment (no .env file found)")
	} else {
		u.Success(fmt.Sprintf("Currently active: %s", current))
	}
}

func handleInfo(cfg *config.Config, u *ui.UI, args []string) {
	if len(args) == 0 {
		u.Error("No environment specified")
		fmt.Println("Usage: envswitch info <environment>")
		os.Exit(1)
	}

	envName := args[0]
	envFile := cfg.GetEnvFile(envName)

	if envFile == nil {
		u.Error(fmt.Sprintf("Environment '%s' not found", envName))
		os.Exit(1)
	}

	isActive := cfg.Current == envName
	u.PrintEnvInfo(envFile.Name, envFile.Path, envFile.Size, envFile.Modified, isActive)

	// Show preview of first few lines
	content, _ := cfg.ReadEnvContent(envName)
	lines := strings.Split(content, "\n")

	if len(lines) > 0 {
		u.Header("Preview (first 10 lines)")
		count := 10
		if len(lines) < 10 {
			count = len(lines)
		}
		for i := 0; i < count; i++ {
			if lines[i] != "" {
				// Hide sensitive values
				fmt.Printf("  %s\n", maskSensitiveData(lines[i]))
			}
		}
		fmt.Println()
	}
}

func handleDiff(sw *switcher.Switcher, u *ui.UI, args []string) {
	if len(args) < 2 {
		u.Error("Two environments required for comparison")
		fmt.Println("Usage: envswitch diff <env1> <env2>")
		os.Exit(1)
	}

	result, err := sw.CompareEnvs(args[0], args[1])
	if err != nil {
		u.PrintError("Comparison Failed", err)
		os.Exit(1)
	}

	u.Header(fmt.Sprintf("Comparing %s vs %s", args[0], args[1]))

	if result["same_hash"].(bool) {
		u.Success("Environments are identical")
	} else {
		u.Warning("Environments have differences")
		fmt.Printf("  Size %s: %d bytes\n", args[0], result["size1"])
		fmt.Printf("  Size %s: %d bytes\n", args[1], result["size2"])
	}
	fmt.Println()
}

func handleBackup(sw *switcher.Switcher, u *ui.UI, args []string) {
	if len(args) == 0 {
		u.Error("Backup subcommand required")
		fmt.Println("Usage: envswitch backup [list|restore|clean]")
		os.Exit(1)
	}

	subcommand := args[0]

	switch subcommand {
	case "list":
		backups, err := sw.ListBackups()
		if err != nil {
			u.PrintError("Failed to list backups", err)
			os.Exit(1)
		}

		if len(backups) == 0 {
			u.Info("No backups found")
			return
		}

		u.Header("Available Backups")
		for _, backup := range backups {
			fmt.Printf("  %s\n", filepath.Base(backup))
		}
		fmt.Println()

	case "restore":
		backups, err := sw.ListBackups()
		if err != nil {
			u.PrintError("Failed to list backups", err)
			os.Exit(1)
		}

		if len(backups) == 0 {
			u.Error("No backups available")
			os.Exit(1)
		}

		// For now, restore the most recent backup
		mostRecent := backups[len(backups)-1]
		result, err := sw.Restore(mostRecent)
		if err != nil {
			u.PrintError("Restore Failed", err)
			os.Exit(1)
		}

		u.Success(fmt.Sprintf("Restored from: %s", filepath.Base(mostRecent)))
		if result.BackupPath != "" {
			u.Info(fmt.Sprintf("Current .env backed up to: %s", filepath.Base(result.BackupPath)))
		}

	case "clean":
		days := 30
		if len(args) > 1 && strings.HasPrefix(args[1], "--days") {
			fmt.Sscanf(args[1], "--days=%d", &days)
		}

		cleaned, err := sw.CleanBackups(days)
		if err != nil {
			u.PrintError("Cleanup Failed", err)
			os.Exit(1)
		}

		u.Success(fmt.Sprintf("Cleaned %d backup(s) older than %d days", cleaned, days))

	default:
		u.Error(fmt.Sprintf("Unknown backup subcommand: %s", subcommand))
		os.Exit(1)
	}
}

func maskSensitiveData(line string) string {
	sensitiveKeys := []string{
		"PASSWORD", "SECRET", "TOKEN", "KEY", "API_KEY",
		"PRIVATE", "CREDENTIAL", "OAUTH", "JWT", "HASH",
	}

	parts := strings.Split(line, "=")
	if len(parts) != 2 {
		return line
	}

	key := strings.ToUpper(parts[0])
	for _, sensitive := range sensitiveKeys {
		if strings.Contains(key, sensitive) {
			return parts[0] + "=***"
		}
	}

	return line
}

func printHelp() {
	u := ui.New(false)
	u.PrintUsage()
}
