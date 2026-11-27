package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestExtractPathsScansPaneWithoutPrompt(t *testing.T) {
	lines := []string{
		"⏺ The lock is stale. .git/index.lock is empty.",
		"",
		"  rm /Users/me/repo/.git/index.lock",
		"",
		"  See https://example.com/docs for details.",
	}

	var got []string
	for _, item := range extractPaths(lines) {
		got = append(got, item.Value)
	}
	want := []string{"https://example.com/docs", "/Users/me/repo/.git/index.lock", ".git/index.lock"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExtractJSONScansPaneWithoutPrompt(t *testing.T) {
	text := strings.Join([]string{
		`  first {"a": 1}`,
		`  then {"b": [1, 2]}`,
		`  again {"a": 1}`,
	}, "\n")

	var got []string
	for _, item := range extractJSON(text) {
		got = append(got, item.Value)
	}
	want := []string{"{\n  \"a\": 1\n}", "{\n  \"b\": [\n    1,\n    2\n  ]\n}"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
