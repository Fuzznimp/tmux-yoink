package main

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type tab int

const (
	tabPaths tab = iota
	tabJSON
	tabCommands
	tabSearch
	tabCount
)

var tabNames = []string{"Paths", "JSON", "Commands", "Search Pane"}

// Resolves the --tab flag value, falling back to Paths.
func parseTab(name string) tab {
	switch strings.ToLower(name) {
	case "json":
		return tabJSON
	case "commands":
		return tabCommands
	case "search":
		return tabSearch
	default:
		return tabPaths
	}
}

var keys = struct {
	quit        key.Binding
	tab1        key.Binding
	tab2        key.Binding
	tab3        key.Binding
	tab4        key.Binding
	prevTab     key.Binding
	nextTab     key.Binding
	up          key.Binding
	down        key.Binding
	enter       key.Binding
	switchFocus key.Binding
	filter      key.Binding
	escape      key.Binding
}{
	quit:        key.NewBinding(key.WithKeys("q", "ctrl+c")),
	tab1:        key.NewBinding(key.WithKeys("1")),
	tab2:        key.NewBinding(key.WithKeys("2")),
	tab3:        key.NewBinding(key.WithKeys("3")),
	tab4:        key.NewBinding(key.WithKeys("4")),
	prevTab:     key.NewBinding(key.WithKeys("h", "left")),
	nextTab:     key.NewBinding(key.WithKeys("l", "right")),
	up:          key.NewBinding(key.WithKeys("k", "up", "ctrl+p")),
	down:        key.NewBinding(key.WithKeys("j", "down", "ctrl+n")),
	enter:       key.NewBinding(key.WithKeys("enter")),
	switchFocus: key.NewBinding(key.WithKeys("tab")),
	filter:      key.NewBinding(key.WithKeys("/")),
	escape:      key.NewBinding(key.WithKeys("esc")),
}

// Item is a single entry shown in a tab list.
// Label is what the fuzzy filter matches and what the list shows; Value is
// what gets copied; Prefix is dim gutter text excluded from both.
type Item struct {
	Label  string
	Value  string
	Prefix string
	Line   int // 1-based scrollback line, 0 for items not tied to one
}

type paneLoadedMsg struct {
	blocks []Block
	lines  []string
}

type model struct {
	activeTab     tab
	width         int
	height        int
	blocks        []Block
	lines         []string
	cursor        int
	filtering     bool
	queries       [tabCount]string
	previewFocus  bool
	previewOffset int
}

func newModel(startTab tab) model {
	return model{activeTab: startTab}
}

func (m model) Init() tea.Cmd {
	return loadPane
}

func loadPane() tea.Msg {
	raw, err := ReadInput()
	if err != nil {
		return paneLoadedMsg{}
	}
	return paneLoadedMsg{blocks: ParseBlocks(raw), lines: strings.Split(raw, "\n")}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case paneLoadedMsg:
		m.blocks = msg.blocks
		m.lines = msg.lines
		m.cursor = 0

	case tea.KeyMsg:
		if m.filtering {
			return m.updateFilter(msg)
		}
		return m.updateNormal(msg)
	}

	return m, nil
}

func (m model) updateNormal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.quit):
		return m, tea.Quit
	case key.Matches(msg, keys.filter):
		m.filtering = true
		m.previewFocus = false
	case key.Matches(msg, keys.escape):
		m.queries[m.activeTab] = ""
		m.cursor = 0
		m.previewOffset = 0
	case key.Matches(msg, keys.tab1):
		return m.selectTab(tabPaths), nil
	case key.Matches(msg, keys.tab2):
		return m.selectTab(tabJSON), nil
	case key.Matches(msg, keys.tab3):
		return m.selectTab(tabCommands), nil
	case key.Matches(msg, keys.tab4):
		return m.selectTab(tabSearch), nil
	case key.Matches(msg, keys.prevTab):
		return m.selectTab((m.activeTab + tabCount - 1) % tabCount), nil
	case key.Matches(msg, keys.nextTab):
		return m.selectTab((m.activeTab + 1) % tabCount), nil
	case key.Matches(msg, keys.switchFocus) && m.hasPreview():
		m.previewFocus = !m.previewFocus
	case key.Matches(msg, keys.up):
		return m.moveUp(), nil
	case key.Matches(msg, keys.down):
		return m.moveDown(), nil
	case key.Matches(msg, keys.enter):
		return m.copySelection()
	}

	return m, nil
}

func (m model) updateFilter(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc:
		m.filtering = false
	case tea.KeyEnter:
		return m.copySelection()
	case tea.KeyUp, tea.KeyCtrlP:
		return m.moveUp(), nil
	case tea.KeyDown, tea.KeyCtrlN:
		return m.moveDown(), nil
	case tea.KeyCtrlU:
		m.queries[m.activeTab] = ""
		m.cursor = 0
		m.previewOffset = 0
	case tea.KeyBackspace:
		query := []rune(m.queries[m.activeTab])
		if len(query) > 0 {
			m.queries[m.activeTab] = string(query[:len(query)-1])
			m.cursor = 0
			m.previewOffset = 0
		}
	case tea.KeyRunes, tea.KeySpace:
		m.queries[m.activeTab] += typedText(msg)
		m.cursor = 0
		m.previewOffset = 0
	}

	return m, nil
}

// Text a key press contributes to the query. Space arrives as its own key
// type, sometimes without runes attached.
func typedText(msg tea.KeyMsg) string {
	if len(msg.Runes) > 0 {
		return string(msg.Runes)
	}
	if msg.Type == tea.KeySpace {
		return " "
	}
	return ""
}

func (m model) selectTab(target tab) model {
	m.activeTab = target
	m.cursor = 0
	m.previewFocus = false
	m.previewOffset = 0
	return m
}

func (m model) moveUp() model {
	if m.previewFocus {
		m.previewOffset--
		return m
	}
	if m.cursor > 0 {
		m.cursor--
		m.previewOffset = 0
	}
	return m
}

func (m model) moveDown() model {
	if m.previewFocus {
		m.previewOffset++
		return m
	}
	if m.cursor < len(m.visibleItems())-1 {
		m.cursor++
		m.previewOffset = 0
	}
	return m
}

func (m model) copySelection() (tea.Model, tea.Cmd) {
	items := m.visibleItems()
	if m.cursor >= len(items) {
		return m, nil
	}
	copyToClipboard(items[m.cursor].item.Value)
	return m, tea.Quit
}

// Tabs that render a side preview panel.
func (m model) hasPreview() bool {
	return m.activeTab == tabJSON || m.activeTab == tabSearch
}

// Every entry of the active tab, before filtering.
func (m model) currentItems() []Item {
	switch m.activeTab {
	case tabCommands:
		out := make([]Item, len(m.blocks))
		for i, b := range m.blocks {
			out[i] = Item{Label: b.Command, Value: b.Command}
		}
		return out
	case tabPaths:
		return extractPaths(m.lines)
	case tabJSON:
		return extractJSON(strings.Join(m.lines, "\n"))
	case tabSearch:
		return searchItems(m.lines)
	}
	return nil
}

func (m model) visibleItems() []visibleItem {
	return filterItems(m.currentItems(), m.queries[m.activeTab])
}
