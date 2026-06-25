package ui

import (
	"fmt"
	"os"
	"strings"
)

type UI struct {
	noColor bool
}

func New(noColor bool) *UI {
	return &UI{noColor: noColor}
}

func (u *UI) useColor() bool {
	return !u.noColor
}

func (u *UI) colorize(value, colorCode string) string {
	if !u.useColor() {
		return value
	}
	return fmt.Sprintf("%s%s%s", colorCode, value, reset)
}

const (
	reset  = "\x1b[0m"
	red    = "\x1b[31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	blue   = "\x1b[34m"
	cyan   = "\x1b[36m"
	gray   = "\x1b[90m"
)

func (u *UI) PrintError(title string, err error) {
	u.Error(fmt.Sprintf("%s: %s", title, err.Error()))
}

func (u *UI) PrintUsage() {
	fmt.Println("Usage: envswitch [options] <command> [args]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  switch <env>               Switch active environment to .env.<env>")
	fmt.Println("  list                      List available environments")
	fmt.Println("  current                   Show currently active environment")
	fmt.Println("  info <env>                Show metadata for a specific environment")
	fmt.Println("  diff <env1> <env2>        Compare two environment files")
	fmt.Println("  backup list               List saved .env backups")
	fmt.Println("  backup restore <backup>   Restore .env from a backup")
	fmt.Println("  backup clean <days>       Remove backups older than days")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -q                        Quiet mode, minimal output")
	fmt.Println("  --no-color                Disable ANSI colors")
	fmt.Println("  -h, --help                Show help")
	fmt.Println("  -v                        Show version")
}

func (u *UI) PrintEnvList(names []string, current string) {
	if len(names) == 0 {
		u.Info("No environment files found")
		return
	}

	u.Header("Available environments")
	for _, name := range names {
		marker := " "
		line := fmt.Sprintf(" %s %s", marker, name)
		if name == current {
			marker = "*"
			line = fmt.Sprintf(" %s %s", marker, name)
			line = u.colorize(line, green)
		}
		fmt.Println(line)
	}

	if current == "" {
		u.Info("No active environment")
	}
}

func (u *UI) PrintEnvInfo(name, path string, size int64, modified string, active bool) {
	u.Header(fmt.Sprintf("Environment: %s", name))
	fmt.Printf("  Path: %s\n", path)
	fmt.Printf("  Size: %d bytes\n", size)
	fmt.Printf("  Updated: %s\n", modified)
	fmt.Printf("  Active: %s\n", u.colorize(strings.Title(fmt.Sprintf("%t", active)), boolColor(active)))
}

func (u *UI) Header(title string) {
	fmt.Println()
	fmt.Println(u.colorize(title, cyan))
	fmt.Println(u.colorize(strings.Repeat("=", len(title)), gray))
}

func (u *UI) Error(message string) {
	fmt.Fprintln(os.Stderr, u.colorize("Error: "+message, red))
}

func (u *UI) Warning(message string) {
	fmt.Fprintln(os.Stderr, u.colorize("Warning: "+message, yellow))
}

func (u *UI) Success(message string) {
	fmt.Println(u.colorize(message, green))
}

func (u *UI) Info(message string) {
	fmt.Println(u.colorize(message, blue))
}

func boolColor(active bool) string {
	if active {
		return green
	}
	return yellow
}
