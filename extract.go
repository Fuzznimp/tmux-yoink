package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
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

// Reports whether a match starting right after c is really the tail of a
// larger token rather than the start of a path. Without this, foo/bar/baz
// yields the bogus anchored hits /bar/baz and /baz.
func isPathTailChar(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	return strings.ContainsRune(`_/\~.-`, rune(c))
}

// Replaces each matched span with spaces so a later scan of the same line
// cannot re-match characters already claimed. Preserves byte offsets.
func maskMatches(line string, re *regexp.Regexp) string {
	b := []byte(line)
	for _, loc := range re.FindAllStringIndex(line, -1) {
		for i := loc[0]; i < loc[1]; i++ {
			b[i] = ' '
		}
	}
	return string(b)
}

// Collects unique file paths and URLs from all block outputs.
func extractPaths(blocks []Block) []Item {
	seen := map[string]bool{}
	var results []Item

	add := func(s string) {
		if s != "" && !seen[s] {
			seen[s] = true
			results = append(results, Item{Label: s, Value: s})
		}
	}

	for _, b := range blocks {
		for _, text := range []string{b.Output, b.Command} {
			lines := strings.Split(text, "\n")
			// Scan lines bottom-to-top so the most recently printed line comes first.
			for i := len(lines) - 1; i >= 0; i-- {
				line := lines[i]
				for _, m := range urlRe.FindAllString(line, -1) {
					add(m)
				}
				for _, m := range gitSSHRe.FindAllString(line, -1) {
					add(m)
				}

				// URLs and git remotes contain path-shaped text. Blank them out
				// so the path scan cannot re-extract fragments of a match already
				// captured above.
				rest := maskMatches(maskMatches(line, urlRe), gitSSHRe)
				for _, loc := range pathRe.FindAllStringSubmatchIndex(rest, -1) {
					start := loc[2]
					if start > 0 && isPathTailChar(rest[start-1]) {
						continue
					}
					path := rest[start:loc[3]]
					if strings.Contains(path, "...") || strings.HasSuffix(path, ".") || strings.HasSuffix(path, "/") {
						continue
					}
					add(path)
				}
			}
		}
	}

	return results
}

// Collects valid JSON objects and arrays from all block outputs.
func extractJSON(blocks []Block) []Item {
	seen := map[string]bool{}
	var results []Item

	for _, b := range blocks {
		candidates := findJSONCandidates(b.Output)
		for i, j := 0, len(candidates)-1; i < j; i, j = i+1, j-1 {
			candidates[i], candidates[j] = candidates[j], candidates[i]
		}
		for _, candidate := range candidates {
			pretty, label := formatJSON(candidate)
			if pretty == "" {
				continue
			}
			if seen[pretty] {
				continue
			}
			seen[pretty] = true
			results = append(results, Item{Label: label, Value: pretty})
		}
	}

	return results
}

// findJSONCandidates returns substrings from text that might be JSON
// objects or arrays (starts with { or [).
func findJSONCandidates(text string) []string {
	var candidates []string
	i := 0
	for i < len(text) {
		ch := text[i]
		if ch != '{' && ch != '[' {
			i++
			continue
		}
		sub := text[i:]
		end := findMatchingBrace(sub)
		if end > 0 {
			candidates = append(candidates, sub[:end])
			i += end // skip past this value so nested objects aren't extracted separately
		} else {
			i++
		}
	}
	return candidates
}

// findMatchingBrace returns the index just past the closing brace/bracket
// that matches the opening character at position 0.
func findMatchingBrace(s string) int {
	if len(s) == 0 {
		return -1
	}
	var open, close rune
	switch s[0] {
	case '{':
		open, close = '{', '}'
	case '[':
		open, close = '[', ']'
	default:
		return -1
	}

	depth := 0
	inString := false
	escaped := false
	for i, ch := range s {
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' && inString {
			escaped = true
			continue
		}
		if ch == '"' {
			inString = !inString
			continue
		}
		if inString {
			continue
		}
		if ch == open {
			depth++
		} else if ch == close {
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

// formatJSON parses a JSON string and returns a pretty-printed version
// and a short label. Returns empty strings if invalid.
func formatJSON(raw string) (pretty, label string) {
	raw = strings.TrimSpace(raw)
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return "", ""
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", ""
	}

	pretty = strings.TrimRight(buf.String(), "\n")
	label = jsonLabel(v)
	return pretty, label
}

// jsonLabel returns a short human-readable summary of a JSON value.
func jsonLabel(v any) string {
	switch val := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(keys) > 4 {
			keys = keys[:4]
			return "{ " + strings.Join(keys, ", ") + ", … }"
		}
		return "{ " + strings.Join(keys, ", ") + " }"
	case []any:
		return fmt.Sprintf("[%d items]", len(val))
	default:
		s, _ := json.Marshal(v)
		return string(s)
	}
}
