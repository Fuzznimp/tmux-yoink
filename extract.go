package main

import (
	"regexp"
	"strings"
)

// Matches common URL schemes.
var urlRe = regexp.MustCompile(`(?:https?|ftp|file|git|ssh)://[-a-zA-Z0-9+&@#/%?=~_|!:,.;]*[-a-zA-Z0-9+&@#/%=~_|]`)

// Matches git SSH URLs like user@host:path.
var gitSSHRe = regexp.MustCompile(`[a-zA-Z0-9_.-]+@[a-zA-Z0-9.-]+:[a-zA-Z0-9_./-]+`)

// Matches file paths in two forms:
//   - Anchored: starts with /, ~/, ./, ../  — no extension required
//   - Loose: bare relative like src/main.go — MUST have a file extension
//
// Optional :line:col suffix is captured but not used for display yet.
var pathRe = regexp.MustCompile(`((?:[/~]|\.\.?/)[\w./-]+|(?:[\w.-]+/)+[\w.-]+\.\w+)(?::(\d+)(?::(\d+))?)?`)

// Collects unique file paths and URLs from all block outputs.
func extractPaths(blocks []Block) []string {
	seen := map[string]bool{}
	var results []string

	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			results = append(results, s)
		}
	}

	for _, b := range blocks {
		for _, text := range []string{b.Output, b.Command} {
			// URLs
			for _, m := range urlRe.FindAllString(text, -1) {
				add(m)
			}
			// Git SSH URLs
			for _, m := range gitSSHRe.FindAllString(text, -1) {
				add(m)
			}
			// File paths
			for _, m := range pathRe.FindAllStringSubmatch(text, -1) {
				path := m[1]
				if strings.Contains(path, "...") || strings.HasSuffix(path, ".") || strings.HasSuffix(path, "/") {
					continue
				}
				add(path)
			}
		}
	}

	return results
}

// Placeholder — to be implemented.
func extractJSON(blocks []Block) []string {
	return nil
}
