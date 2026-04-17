package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Returns the raw pane content to parse.
// If stdin is a pipe (e.g. launched via tmux buffer), reads from it.
// Otherwise captures the current pane directly via TMUX_PANE.
func ReadInput() (string, error) {
	stat, err := os.Stdin.Stat()
	if err == nil && (stat.Mode()&os.ModeCharDevice) == 0 {
		// stdin is a pipe
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", fmt.Errorf("reading stdin: %w", err)
		}
		return strings.TrimRight(string(data), "\n"), nil
	}

	// Direct invocation: capture current pane
	pane := os.Getenv("TMUX_PANE")
	if pane == "" {
		return "", fmt.Errorf("not inside a tmux session (TMUX_PANE not set)")
	}
	return CapturePane(pane)
}

// Copies text to the system clipboard via pbcopy.
func copyToClipboard(s string) {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(s)
	_ = cmd.Run()
}

// Fetches the full scrollback of the given pane as plain text.
func CapturePane(paneID string) (string, error) {
	out, err := exec.Command("tmux", "capture-pane", "-p", "-S", "-", "-t", paneID).Output()
	if err != nil {
		return "", fmt.Errorf("tmux capture-pane: %w", err)
	}
	return strings.TrimRight(string(out), "\n"), nil
}
