package main

import (
	"fmt"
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

// Colors — same palette as git-commit-wizard
var colors = struct {
	orange lipgloss.Color
	green  lipgloss.Color
	red    lipgloss.Color
	dim    lipgloss.Color
}{
	orange: "#e78a4e",
	green:  "#a9b665",
	red:    "#ea6962",
	dim:    "#665c54",
}

var (
	styleTab = lipgloss.NewStyle().
			Padding(0, 2).
			Foreground(colors.dim)

	styleActiveTab = lipgloss.NewStyle().
			Padding(0, 2).
			Bold(true).
			Foreground(colors.orange)

	styleTabBar = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderBottom(true).
			BorderForeground(colors.dim)

	styleHelp = lipgloss.NewStyle().
			Foreground(colors.dim).
			Padding(0, 2)

	styleSelected = lipgloss.NewStyle().
			Foreground(colors.orange).
			Bold(true)

	styleDim = lipgloss.NewStyle().
			Foreground(colors.dim)

	styleCommand = lipgloss.NewStyle().
			Foreground(colors.green)
)

var keys = struct {
	quit         key.Binding
	tab1         key.Binding
	tab2         key.Binding
	tab3         key.Binding
	up           key.Binding
	down         key.Binding
	enter        key.Binding
	switchFocus  key.Binding
}{
	quit:        key.NewBinding(key.WithKeys("q", "ctrl+c")),
	tab1:        key.NewBinding(key.WithKeys("1")),
	tab2:        key.NewBinding(key.WithKeys("2")),
	tab3:        key.NewBinding(key.WithKeys("3")),
	up:          key.NewBinding(key.WithKeys("k", "up")),
	down:        key.NewBinding(key.WithKeys("j", "down")),
	enter:       key.NewBinding(key.WithKeys("enter")),
	switchFocus: key.NewBinding(key.WithKeys("tab")),
}

// Item is a single entry shown in a tab list.
// Label is shown in the UI; Value is what gets copied.
type Item struct {
	Label string
	Value string
}

type blocksLoadedMsg []Block

type model struct {
	activeTab      tab
	width          int
	height         int
	blocks         []Block
	cursor         int
	copied         bool
	previewFocus   bool
	previewOffset  int
}

func newModel() model {
	return model{activeTab: tabPaths}
}

func (m model) Init() tea.Cmd {
	return func() tea.Msg { return loadBlocks() }
}

func loadBlocks() tea.Msg {
	raw, err := ReadInput()
	if err != nil {
		return blocksLoadedMsg(nil)
	}
	return blocksLoadedMsg(ParseBlocks(raw))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case blocksLoadedMsg:
		m.blocks = []Block(msg)
		m.cursor = 0

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.quit):
			return m, tea.Quit
		case key.Matches(msg, keys.tab1):
			m.activeTab = tabPaths
			m.cursor = 0
			m.previewFocus = false
			m.previewOffset = 0
		case key.Matches(msg, keys.tab2):
			m.activeTab = tabJSON
			m.cursor = 0
			m.previewFocus = false
			m.previewOffset = 0
		case key.Matches(msg, keys.tab3):
			m.activeTab = tabCommands
			m.cursor = 0
			m.previewFocus = false
			m.previewOffset = 0
		case key.Matches(msg, keys.switchFocus) && m.activeTab == tabJSON:
			m.previewFocus = !m.previewFocus
		case key.Matches(msg, keys.up):
			if m.previewFocus {
				if m.previewOffset > 0 {
					m.previewOffset--
				}
			} else {
				if m.cursor > 0 {
					m.cursor--
					m.previewOffset = 0
				}
			}
		case key.Matches(msg, keys.down):
			if m.previewFocus {
				items := m.currentItems()
				if m.cursor < len(items) {
					lines := strings.Split(items[m.cursor].Value, "\n")
					if m.previewOffset < len(lines)-1 {
						m.previewOffset++
					}
				}
			} else {
				items := m.currentItems()
				if m.cursor < len(items)-1 {
					m.cursor++
					m.previewOffset = 0
				}
			}
		case key.Matches(msg, keys.enter):
			items := m.currentItems()
			if m.cursor < len(items) {
				copyToClipboard(items[m.cursor].Value)
				m.copied = true
			}
		default:
			m.copied = false
		}
	}

	return m, nil
}

// Returns the list of items shown in the active tab.
func (m model) currentItems() []Item {
	switch m.activeTab {
	case tabCommands:
		out := make([]Item, len(m.blocks))
		for i, b := range m.blocks {
			out[i] = Item{Label: b.Command, Value: b.Command}
		}
		return out
	case tabPaths:
		return extractPaths(m.blocks)
	case tabJSON:
		return extractJSON(m.blocks)
	}
	return nil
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
	var helpText string
	if m.copied {
		helpText = lipgloss.NewStyle().Foreground(colors.green).Padding(0, 2).Render("copied!")
	} else if m.activeTab == tabJSON {
		helpText = styleHelp.Render("1/2/3: switch tab  j/k: navigate  tab: switch panel  enter: copy  q: quit")
	} else {
		helpText = styleHelp.Render("1/2/3: switch tab  j/k: navigate  enter: copy  q: quit")
	}
	help := helpText

	// Content fills remaining space
	usedLines := lipgloss.Height(tabBar) + lipgloss.Height(help)
	contentHeight := m.height - usedLines
	if contentHeight < 0 {
		contentHeight = 0
	}

	content := m.renderContent(contentHeight)

	return lipgloss.JoinVertical(lipgloss.Left, tabBar, content, help)
}

func (m model) renderContent(height int) string {
	items := m.currentItems()

	if len(items) == 0 {
		placeholder := styleDim.Render("(empty)")
		return lipgloss.NewStyle().
			Width(m.width).
			Height(height).
			Padding(0, 2).
			Render(placeholder)
	}

	if m.activeTab == tabJSON {
		return m.renderJSONContent(items, height)
	}

	return m.renderList(items, height, m.width)
}

func (m model) renderList(items []Item, height, width int) string {
	var lines []string
	for i, item := range items {
		var line string
		if i == m.cursor {
			line = styleSelected.Render("❯ " + item.Label)
		} else {
			line = styleDim.Render("  " + item.Label)
		}
		lines = append(lines, line)
	}

	// Scroll window so cursor is always visible
	maxVisible := height - 1
	if maxVisible < 1 {
		maxVisible = 1
	}
	start := 0
	if m.cursor >= maxVisible {
		start = m.cursor - maxVisible + 1
	}
	end := start + maxVisible
	if end > len(lines) {
		end = len(lines)
	}
	visible := lines[start:end]

	counter := fmt.Sprintf("%d/%d", m.cursor+1, len(items))
	counterLine := lipgloss.NewStyle().
		Width(width).
		Align(lipgloss.Right).
		Foreground(colors.dim).
		Render(counter)

	body := strings.Join(visible, "\n")
	contentLines := height - lipgloss.Height(counterLine)
	if contentLines < 0 {
		contentLines = 0
	}

	listArea := lipgloss.NewStyle().
		Width(width).
		Height(contentLines).
		Padding(0, 2).
		Render(body)

	return lipgloss.JoinVertical(lipgloss.Left, listArea, counterLine)
}

func (m model) renderJSONContent(items []Item, height int) string {
	listWidth := m.width / 3
	previewWidth := m.width - listWidth - 1

	dividerColor := colors.dim
	if m.previewFocus {
		dividerColor = colors.orange
	}
	divider := lipgloss.NewStyle().
		Width(1).
		Height(height).
		Foreground(dividerColor).
		Render(strings.Repeat("│\n", height))

	var previewText string
	if m.cursor < len(items) {
		lines := strings.Split(items[m.cursor].Value, "\n")
		start := m.previewOffset
		if start >= len(lines) {
			start = len(lines) - 1
		}
		end := start + height
		if end > len(lines) {
			end = len(lines)
		}
		previewText = strings.Join(lines[start:end], "\n")
	}

	previewStyle := lipgloss.NewStyle().
		Width(previewWidth).
		Height(height).
		Padding(0, 1)
	if m.previewFocus {
		previewStyle = previewStyle.Foreground(lipgloss.Color("#d4be98"))
	} else {
		previewStyle = previewStyle.Foreground(colors.dim)
	}
	preview := previewStyle.Render(previewText)

	list := m.renderList(items, height, listWidth)

	return lipgloss.JoinHorizontal(lipgloss.Top, list, divider, preview)
}
