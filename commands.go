package main

import (
	"os/exec"
	"regexp"
	"strings"
)

// Matches a zsh prompt line: prompt segments (dir, branch…) starting at column
// 0, then "❯", then the command. Claude Code prints the user's own messages
// as "❯ text" with nothing before the symbol, and indents its replies, so
// neither can match. "⏺" opens a Claude reply that may quote a prompt.
var shellPromptRe = regexp.MustCompile(`^[^\s❯⏺●⎿│][^❯]*\s❯(?:\s(.*))?$`)

// Matches the RPROMPT clock (HH:MM) right-aligned after the command, or what
// is left of it once a narrower pane cut it.
var rpromptRe = regexp.MustCompile(`(?:\s+\d{1,2}:\d{2}|\s{2,}[\d:]+)\s*$`)

// Shell builtins never resolve through PATH but are common in suggested
// commands.
var shellBuiltins = map[string]bool{
	"alias": true, "cd": true, "eval": true, "exec": true, "export": true,
	"popd": true, "pushd": true, "source": true, "unset": true,
}

// Gutter marker for commands found in output rather than typed at a prompt.
const proposedPrefix = "$ "

// Collects commands typed at a shell prompt and commands proposed in output,
// newest first. A proposed command is a line that stands alone between blank
// lines and starts with a program: that is how Claude Code renders a code
// block once its fences are stripped.
func extractCommands(lines []string, isProgram func(name string) bool) []Item {
	seen := map[string]bool{}
	var results []Item

	for i := len(lines) - 1; i >= 0; i-- {
		command, prefix := shellCommand(lines[i]), "  "
		if command == "" && isStandalone(lines, i) {
			command, prefix = proposedCommand(lines[i], isProgram), proposedPrefix
		}
		if command == "" || seen[command] {
			continue
		}
		seen[command] = true
		results = append(results, Item{Label: command, Value: command, Prefix: prefix})
	}

	return results
}

// The command typed after a shell prompt, or "" when line is not a prompt.
func shellCommand(line string) string {
	m := shellPromptRe.FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(rpromptRe.ReplaceAllString(m[1], ""))
}

func isStandalone(lines []string, i int) bool {
	above := i == 0 || strings.TrimSpace(lines[i-1]) == ""
	below := i == len(lines)-1 || strings.TrimSpace(lines[i+1]) == ""
	return above && below
}

// The line as a command when it starts with a lowercase program name, or "".
// Prose sentences start with a capital letter, which rules most of them out.
func proposedCommand(line string, isProgram func(name string) bool) string {
	command := strings.TrimSpace(line)
	if command == "" || strings.Contains(command, "❯") {
		return ""
	}
	name, _, _ := strings.Cut(command, " ")
	if name[0] < 'a' || name[0] > 'z' || !isProgram(name) {
		return ""
	}
	return command
}

// Remembers PATH lookups, since a scrollback repeats the same first words
// many times.
type programCache map[string]bool

// Reports whether name is a shell builtin or an executable on PATH.
func (c programCache) isProgram(name string) bool {
	if found, ok := c[name]; ok {
		return found
	}
	_, err := exec.LookPath(name)
	found := shellBuiltins[name] || err == nil
	c[name] = found
	return found
}
