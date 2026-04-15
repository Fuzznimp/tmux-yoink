package main

import (
	"regexp"
	"strings"
)

// A single command and its output from the scrollback.
type Block struct {
	Command string
	Output  string
}

// Matches the end of a prompt line — the ❯ symbol followed by a space
// and the command. Captures everything after "❯ " as the command.
var promptRe = regexp.MustCompile(`❯ (.+)$`)

// Matches a trailing RPROMPT timestamp (HH:MM) padded with spaces,
// as produced by: RPROMPT='%F{240}%D{%H:%M}%f'
var rpromptRe = regexp.MustCompile(`\s+\d{1,2}:\d{2}\s*$`)

// Splits raw pane output into command blocks.
// Each block starts at a prompt line and ends just before the next one.
func ParseBlocks(raw string) []Block {
	lines := strings.Split(raw, "\n")

	type entry struct {
		lineIdx int
		command string
	}

	var prompts []entry
	for i, line := range lines {
		if m := promptRe.FindStringSubmatch(line); m != nil {
			cmd := rpromptRe.ReplaceAllString(m[1], "")
			cmd = strings.TrimSpace(cmd)
			prompts = append(prompts, entry{lineIdx: i, command: cmd})
		}
	}

	if len(prompts) == 0 {
		return nil
	}

	blocks := make([]Block, 0, len(prompts))
	for i, p := range prompts {
		// Output is the lines between this prompt and the next (or end).
		outputStart := p.lineIdx + 1
		outputEnd := len(lines)
		if i+1 < len(prompts) {
			outputEnd = prompts[i+1].lineIdx
		}

		outputLines := lines[outputStart:outputEnd]
		output := strings.TrimSpace(strings.Join(outputLines, "\n"))

		// Skip empty commands (e.g. user just hit enter).
		if p.command == "" {
			continue
		}

		blocks = append(blocks, Block{
			Command: p.command,
			Output:  output,
		})
	}

	// Return in reverse order (most recent first).
	for i, j := 0, len(blocks)-1; i < j; i, j = i+1, j-1 {
		blocks[i], blocks[j] = blocks[j], blocks[i]
	}

	return blocks
}
