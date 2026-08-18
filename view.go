package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Colors — same palette as git-commit-wizard
var colors = struct {
	orange lipgloss.Color
	green  lipgloss.Color
	red    lipgloss.Color
	dim    lipgloss.Color
	fg     lipgloss.Color
}{
	orange: "#e78a4e",
	green:  "#a9b665",
	red:    "#ea6962",
	dim:    "#665c54",
	fg:     "#d4be98",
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

	styleMatch = lipgloss.NewStyle().
			Foreground(colors.green).
			Bold(true)

	stylePreviewMatch = lipgloss.NewStyle().
				Foreground(colors.fg).
				Bold(true)

	styleFilter = lipgloss.NewStyle().
			Foreground(colors.fg).
			Padding(0, 2)

	styleFilterIdle = lipgloss.NewStyle().
			Foreground(colors.dim).
			Padding(0, 2)
)

func (m model) View() string {
	all := m.currentItems()
	items := filterItems(all, m.queries[m.activeTab])

	tabs := make([]string, len(tabNames))
	for i, name := range tabNames {
		if tab(i) == m.activeTab {
			tabs[i] = styleActiveTab.Render(name)
		} else {
			tabs[i] = styleTab.Render(name)
		}
	}
	tabBar := styleTabBar.Width(m.width).Render(strings.Join(tabs, ""))

	sections := []string{tabBar}
	usedLines := lipgloss.Height(tabBar)

	filterLine := m.renderFilterLine()
	if filterLine != "" {
		sections = append(sections, filterLine)
		usedLines += lipgloss.Height(filterLine)
	}

	help := styleHelp.Render(m.helpText())
	usedLines += lipgloss.Height(help)

	contentHeight := m.height - usedLines
	if contentHeight < 0 {
		contentHeight = 0
	}

	sections = append(sections, m.renderContent(items, len(all), contentHeight), help)

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// Query line, only shown while filtering or when a query is still applied.
func (m model) renderFilterLine() string {
	query := m.queries[m.activeTab]
	if m.filtering {
		return styleFilter.Render("/" + query + "▊")
	}
	if query != "" {
		return styleFilterIdle.Render("/" + query)
	}
	return ""
}

func (m model) helpText() string {
	if m.filtering {
		return "type: filter  ctrl+n/p: move  esc: done  enter: copy  ctrl+c: quit"
	}
	if m.hasPreview() {
		return "h/l: tab  j/k: move  /: filter  tab: preview  enter: copy  q: quit"
	}
	return "h/l: tab  j/k: move  /: filter  enter: copy  q: quit"
}

func (m model) renderContent(items []visibleItem, total, height int) string {
	if len(items) == 0 {
		placeholder := "(empty)"
		if m.queries[m.activeTab] != "" {
			placeholder = "(no match)"
		}
		return lipgloss.NewStyle().
			Width(m.width).
			Height(height).
			Padding(0, 2).
			Render(styleDim.Render(placeholder))
	}

	if m.hasPreview() {
		return m.renderSplit(items, total, height)
	}

	return m.renderList(items, total, height, m.width)
}

func (m model) renderList(items []visibleItem, total, height, width int) string {
	lines := make([]string, len(items))
	for i, vi := range items {
		marker := "  "
		base := styleDim
		if i == m.cursor {
			marker = "❯ "
			base = styleSelected
		}
		labelWidth := width - 4 - lipgloss.Width(marker) - lipgloss.Width(vi.item.Prefix)
		label, kept := truncateLabel(vi.item.Label, labelWidth)
		lines[i] = base.Render(marker) +
			styleDim.Render(vi.item.Prefix) +
			highlightLabel(label, clampIndexes(vi.matched, kept), base)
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
	if len(items) != total {
		counter = fmt.Sprintf("%d/%d of %d", m.cursor+1, len(items), total)
	}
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

// Styles the label bytes the query matched.
func highlightLabel(label string, matched []int, base lipgloss.Style) string {
	if len(matched) == 0 {
		return base.Render(label)
	}

	isMatch := make(map[int]bool, len(matched))
	for _, idx := range matched {
		isMatch[idx] = true
	}

	var out strings.Builder
	runStart := 0
	runMatched := isMatch[0]
	for i := range label {
		if isMatch[i] == runMatched {
			continue
		}
		out.WriteString(renderRun(label[runStart:i], runMatched, base))
		runStart = i
		runMatched = isMatch[i]
	}
	out.WriteString(renderRun(label[runStart:], runMatched, base))
	return out.String()
}

func renderRun(text string, matched bool, base lipgloss.Style) string {
	if matched {
		return styleMatch.Render(text)
	}
	return base.Render(text)
}

func (m model) renderSplit(items []visibleItem, total, height int) string {
	listWidth := m.width / 3
	if m.activeTab == tabSearch {
		listWidth = m.width / 2
	}
	previewWidth := m.width - listWidth - 1

	dividerColor := colors.dim
	if m.previewFocus {
		dividerColor = colors.orange
	}
	dividerRows := make([]string, height)
	for i := range dividerRows {
		dividerRows[i] = "│"
	}
	divider := lipgloss.NewStyle().
		Width(1).
		Height(height).
		Foreground(dividerColor).
		Render(strings.Join(dividerRows, "\n"))

	var previewText string
	if m.cursor < len(items) {
		if m.activeTab == tabSearch {
			previewText = m.searchPreview(items[m.cursor].item.Line, height, previewWidth-2)
		} else {
			previewText = m.jsonPreview(items[m.cursor].item.Value, height)
		}
	}

	previewStyle := lipgloss.NewStyle().
		Width(previewWidth).
		Height(height).
		Padding(0, 1)
	if m.previewFocus && m.activeTab == tabJSON {
		previewStyle = previewStyle.Foreground(colors.fg)
	} else if m.activeTab == tabJSON {
		previewStyle = previewStyle.Foreground(colors.dim)
	}
	preview := previewStyle.Render(previewText)

	list := m.renderList(items, total, height, listWidth)

	return lipgloss.JoinHorizontal(lipgloss.Top, list, divider, preview)
}

// Pretty-printed JSON scrolled by previewOffset.
func (m model) jsonPreview(value string, height int) string {
	lines := strings.Split(value, "\n")
	start := m.previewOffset
	if start > len(lines)-1 {
		start = len(lines) - 1
	}
	if start < 0 {
		start = 0
	}
	end := start + height
	if end > len(lines) {
		end = len(lines)
	}
	return strings.Join(lines[start:end], "\n")
}
