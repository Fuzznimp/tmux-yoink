package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sahilm/fuzzy"
)

// A list entry plus the byte offsets in its Label that the query matched.
type visibleItem struct {
	item    Item
	matched []int
}

// Adapts an item slice so fuzzy matches against labels only.
type labelSource []Item

func (s labelSource) String(i int) string { return s[i].Label }

func (s labelSource) Len() int { return len(s) }

// Keeps only items matching query, preserving the incoming order so the list
// does not reshuffle while typing.
func filterItems(items []Item, query string) []visibleItem {
	if query == "" {
		out := make([]visibleItem, len(items))
		for i, item := range items {
			out[i] = visibleItem{item: item}
		}
		return out
	}

	matches := fuzzy.FindFromNoSort(query, labelSource(items))
	out := make([]visibleItem, 0, len(matches))
	for _, match := range matches {
		out = append(out, visibleItem{item: items[match.Index], matched: match.MatchedIndexes})
	}
	return out
}

// One candidate per non-blank scrollback line, most recent first.
func searchItems(lines []string) []Item {
	numWidth := len(strconv.Itoa(len(lines)))
	items := make([]Item, 0, len(lines))
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		items = append(items, Item{
			Label:  strings.TrimRight(lines[i], " \t"),
			Value:  strings.TrimSpace(lines[i]),
			Prefix: fmt.Sprintf("%*d ", numWidth, i+1),
			Line:   i + 1,
		})
	}
	return items
}

// Narrowest text column the preview will wrap to, whatever the panel width.
const minPreviewTextWidth = 8

// Scrollback around the selected line, wrapped so nothing is cut off, that
// line marked and roughly centred. previewOffset scrolls the window when the
// preview panel has focus.
func (m model) searchPreview(line, height, width int) string {
	if height <= 0 || line <= 0 || len(m.lines) == 0 {
		return ""
	}

	numWidth := len(strconv.Itoa(len(m.lines)))
	textWidth := width - numWidth - 3
	if textWidth < minPreviewTextWidth {
		textWidth = minPreviewTextWidth
	}

	center := line - 1
	if center > len(m.lines)-1 {
		center = len(m.lines) - 1
	}

	marked := previewRows(m.lines[center], center+1, numWidth, textWidth, true)
	if len(marked) > height {
		marked = marked[:height]
	}

	above := (height-len(marked))/2 - m.previewOffset
	if above > height-len(marked) {
		above = height - len(marked)
	}
	if above < 0 {
		above = 0
	}

	var rows []string
	for i := center - 1; i >= 0 && len(rows) < above; i-- {
		rows = append(previewRows(m.lines[i], i+1, numWidth, textWidth, false), rows...)
	}
	if len(rows) > above {
		rows = rows[len(rows)-above:]
	}

	rows = append(rows, marked...)
	for i := center + 1; i < len(m.lines) && len(rows) < height; i++ {
		rows = append(rows, previewRows(m.lines[i], i+1, numWidth, textWidth, false)...)
	}
	if len(rows) > height {
		rows = rows[:height]
	}

	return strings.Join(rows, "\n")
}

// One scrollback line as display rows: numbered first row, continuations
// indented under the text column.
func previewRows(line string, number, numWidth, textWidth int, marked bool) []string {
	chunks := wrapText(line, textWidth)
	rows := make([]string, 0, len(chunks))
	for i, chunk := range chunks {
		gutter := strings.Repeat(" ", numWidth+1)
		lead := "  "
		if i == 0 {
			gutter = fmt.Sprintf("%*d ", numWidth, number)
			if marked {
				lead = "› "
			}
		}
		if marked {
			rows = append(rows, styleDim.Render(gutter)+styleMatch.Render(lead)+stylePreviewMatch.Render(chunk))
			continue
		}
		rows = append(rows, styleDim.Render(gutter+lead+chunk))
	}
	return rows
}

// Splits into chunks of at most width columns. Breaks mid-word on purpose:
// terminal output is mostly paths and code where word boundaries are rare.
func wrapText(s string, width int) []string {
	runes := []rune(strings.TrimRight(s, " \t"))
	if len(runes) == 0 {
		return []string{""}
	}

	chunks := make([]string, 0, len(runes)/width+1)
	for start := 0; start < len(runes); start += width {
		end := start + width
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[start:end]))
	}
	return chunks
}

// Cuts s to width display columns, also returning how many bytes of the
// original survived so match offsets can be clamped to the visible text.
func truncateLabel(s string, width int) (string, int) {
	if width <= 0 {
		return "", 0
	}
	runes := []rune(s)
	if len(runes) <= width {
		return s, len(s)
	}
	if width == 1 {
		return "…", 0
	}
	kept := string(runes[:width-1])
	return kept + "…", len(kept)
}

// Drops match offsets that fall outside the truncated label.
func clampIndexes(indexes []int, limit int) []int {
	out := make([]int, 0, len(indexes))
	for _, idx := range indexes {
		if idx < limit {
			out = append(out, idx)
		}
	}
	return out
}
