package main

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tab int

const (
	tabPaths tab = iota
	tabJSON
	tabCommands
)

var tabNames = []string{"Paths", "JSON", "Commands"}

var (
	styleTab = lipgloss.NewStyle().
			Padding(0, 2)

	styleActiveTab = lipgloss.NewStyle().
			Padding(0, 2).
			Bold(true).
			Foreground(lipgloss.Color("6"))

	styleTabBar = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(lipgloss.Color("8"))

	styleContent = lipgloss.NewStyle().
			Padding(1, 2)

	styleHelp = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8")).
			Padding(0, 2)
)

var keys = struct {
	quit key.Binding
	tab1 key.Binding
	tab2 key.Binding
	tab3 key.Binding
}{
	quit: key.NewBinding(key.WithKeys("q", "ctrl+c")),
	tab1: key.NewBinding(key.WithKeys("1")),
	tab2: key.NewBinding(key.WithKeys("2")),
	tab3: key.NewBinding(key.WithKeys("3")),
}

type model struct {
	activeTab tab
	width     int
	height    int
}

func newModel() model {
	return model{
		activeTab: tabPaths,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.quit):
			return m, tea.Quit
		case key.Matches(msg, keys.tab1):
			m.activeTab = tabPaths
		case key.Matches(msg, keys.tab2):
			m.activeTab = tabJSON
		case key.Matches(msg, keys.tab3):
			m.activeTab = tabCommands
		}
	}

	return m, nil
}

func (m model) View() string {
	// Tab bar
	tabs := make([]string, len(tabNames))
	for i, name := range tabNames {
		if tab(i) == m.activeTab {
			tabs[i] = styleActiveTab.Render(name)
		} else {
			tabs[i] = styleTab.Render(name)
		}
	}
	tabBar := styleTabBar.Width(m.width).Render(strings.Join(tabs, ""))

	// Help line (pinned to bottom)
	help := styleHelp.Render("1/2/3: switch tab  q: quit")

	// Content fills remaining space
	usedLines := lipgloss.Height(tabBar) + lipgloss.Height(help)
	contentHeight := m.height - usedLines
	if contentHeight < 0 {
		contentHeight = 0
	}
	content := lipgloss.NewStyle().
		Width(m.width).
		Height(contentHeight).
		Padding(0, 2).
		Render("(empty)")

	return lipgloss.JoinVertical(lipgloss.Left, tabBar, content, help)
}
