package main

import (
	"encoding/base64"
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

// Copies text to the system clipboard via OSC 52, which tmux (set-clipboard on)
// forwards to the outer terminal (Ghostty), bypassing pbcopy's session issues.
func copyToClipboard(s string) {
	encoded := base64.StdEncoding.EncodeToString([]byte(s))
	tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	defer tty.Close()
	fmt.Fprintf(tty, "\033]52;c;%s\007", encoded)
}

// Fetches the full scrollback of the given pane as plain text.
func CapturePane(paneID string) (string, error) {
	out, err := exec.Command("tmux", "capture-pane", "-p", "-S", "-", "-t", paneID).Output()
	if err != nil {
		return "", fmt.Errorf("tmux capture-pane: %w", err)
	}
	return strings.TrimRight(string(out), "\n"), nil
}
