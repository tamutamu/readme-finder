package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

const (
	minPathWidth       = 20
	minSummaryWidth    = 20
	pathColumnMaxRatio = 0.5
)

type ColumnWidths struct {
	PathWidth    int
	SummaryWidth int
}

type Presenter struct {
	basePathStyle    lipgloss.Style
	baseSummaryStyle lipgloss.Style
	headerStyle      lipgloss.Style
	dividerStyle     lipgloss.Style
	matchStyle       lipgloss.Style
}

func NewPresenter() Presenter {
	return Presenter{
		basePathStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("6")),
		baseSummaryStyle: lipgloss.NewStyle().Faint(true),
		headerStyle:      lipgloss.NewStyle().Bold(true),
		dividerStyle:     lipgloss.NewStyle().Faint(true),
		matchStyle:       lipgloss.NewStyle().Background(lipgloss.Color("11")).Foreground(lipgloss.Color("0")),
	}
}

func (p Presenter) ComputeColumnWidths(terminalWidth int, maxPathLen int) ColumnWidths {
	available := max(minPathWidth+minSummaryWidth+7, terminalWidth)
	usable := available - 7

	pathCap := max(minPathWidth, int(float64(usable)*pathColumnMaxRatio))
	pathWidth := max(minPathWidth, min(displayWidth(maxPathLen), pathCap))
	summaryWidth := max(minSummaryWidth, usable-pathWidth)

	return ColumnWidths{
		PathWidth:    pathWidth,
		SummaryWidth: summaryWidth,
	}
}

func (p Presenter) BuildHeader(widths ColumnWidths) string {
	pathCell := p.headerStyle.Render(padRight("PATH", widths.PathWidth))
	summaryCell := p.headerStyle.Render(padRight("OVERVIEW", widths.SummaryWidth))
	return "  " + pathCell + " " + p.dividerStyle.Render("│") + " " + summaryCell
}

func (p Presenter) BuildRow(relativePath string, summary string, widths ColumnWidths, pathMatches [][2]int, summaryMatches [][2]int) string {
	pathRaw := truncateWidth(relativePath, widths.PathWidth)
	summaryRaw := truncateWidth(summary, widths.SummaryWidth)

	pathCell := p.highlight(pathRaw, clipMatches(pathMatches, len([]rune(pathRaw))), p.basePathStyle) +
		strings.Repeat(" ", max(0, widths.PathWidth-runewidth.StringWidth(pathRaw)))
	summaryCell := p.highlight(summaryRaw, clipMatches(summaryMatches, len([]rune(summaryRaw))), p.baseSummaryStyle) +
		strings.Repeat(" ", max(0, widths.SummaryWidth-runewidth.StringWidth(summaryRaw)))

	return pathCell + " " + p.dividerStyle.Render("│") + " " + summaryCell
}

func (p Presenter) highlight(text string, matches [][2]int, base lipgloss.Style) string {
	if len(matches) == 0 {
		return base.Render(text)
	}

	runes := []rune(text)
	var out strings.Builder
	last := 0
	for _, match := range matches {
		start := max(0, min(match[0], len(runes)))
		end := max(start, min(match[1]+1, len(runes)))
		if start > last {
			out.WriteString(base.Render(string(runes[last:start])))
		}
		if end > start {
			out.WriteString(p.matchStyle.Render(string(runes[start:end])))
		}
		last = end
	}
	if last < len(runes) {
		out.WriteString(base.Render(string(runes[last:])))
	}
	return out.String()
}

func clipMatches(matches [][2]int, visibleLen int) [][2]int {
	clipped := make([][2]int, 0, len(matches))
	for _, match := range matches {
		if match[0] >= visibleLen {
			continue
		}
		end := match[1]
		if end >= visibleLen {
			end = visibleLen - 1
		}
		clipped = append(clipped, [2]int{match[0], end})
	}
	return clipped
}

func truncateWidth(text string, width int) string {
	if runewidth.StringWidth(text) <= width {
		return text
	}
	if width <= 1 {
		return runewidth.Truncate(text, width, "")
	}
	return runewidth.Truncate(text, width, "…")
}

func padRight(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-runewidth.StringWidth(text)))
}

func displayWidth(length int) int {
	return length
}

func min(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a int, b int) int {
	if a > b {
		return a
	}
	return b
}
