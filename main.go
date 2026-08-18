package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	startTab := flag.String("tab", "paths", "starting tab: paths|json|commands|search")
	flag.Parse()

	p := tea.NewProgram(newModel(parseTab(*startTab)), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
