package main

import (
	"reflect"
	"testing"
)

func TestExtractCommands(t *testing.T) {
	lines := []string{
		"~  ❯ j scripts                                                   11:38",
		"scripts  ❯ cd tmux-yoink                                         11:39",
		"(devenv) sencrop-new-backoffice  master ❯ llmr                   11:40",
		"(devenv) sencrop-new-backoffice  master ❯",
		"dotfiles  main ❯                                                     1",
		"❯ ok go",
		"",
		"⏺ Your prompt prints the dir before the symbol: <dir> ❯ <cmd>.",
		"",
		"  Deleting it is safe now. You can do it yourself, or tell me to:",
		"",
		"  rm /Users/me/repo/.git/index.lock",
		"",
		"  Then retry the switch to master in lazygit.",
		"",
		"  import { Module } from \"@nestjs/common\";",
		"  import { ModuleRef } from \"@nestjs/core\";",
		"",
		"  ❯ ok go",
		"",
		"  cd tmux-yoink",
		"",
		"  which I can't see from here. An advisor who belongs",
		"  to many farms is the edge case.",
		"",
	}
	programs := map[string]bool{"rm": true, "cd": true, "import": true, "which": true}

	got := extractCommands(lines, func(name string) bool { return programs[name] })

	want := []Item{
		{Label: "cd tmux-yoink", Value: "cd tmux-yoink", Prefix: "$ "},
		{Label: "rm /Users/me/repo/.git/index.lock", Value: "rm /Users/me/repo/.git/index.lock", Prefix: "$ "},
		{Label: "llmr", Value: "llmr", Prefix: "  "},
		{Label: "j scripts", Value: "j scripts", Prefix: "  "},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}
