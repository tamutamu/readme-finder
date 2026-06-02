package ui

import (
	"fmt"
	"strings"

	"readme-finder-go/internal/config"
	"readme-finder-go/internal/domain"
	"readme-finder-go/internal/search"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	cfg       config.App
	items     []domain.SearchItem
	matches   []domain.Match
	query     []rune
	cursor    int
	offset    int
	width     int
	selected  string
	cancelled bool

	titleStyle lipgloss.Style
	helpStyle  lipgloss.Style
	infoStyle  lipgloss.Style
	warnStyle  lipgloss.Style
	presenter  Presenter
}

func NewModel(cfg config.App, items []domain.SearchItem) Model {
	m := Model{
		cfg:        cfg,
		items:      items,
		width:      100,
		titleStyle: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("0")).Background(lipgloss.Color("14")),
		helpStyle:  lipgloss.NewStyle().Faint(true),
		infoStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("10")),
		warnStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("11")),
		presenter:  NewPresenter(),
	}
	m.refreshMatches()
	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = msg.Width
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tea.Quit
		case "enter":
			if len(m.matches) > 0 && m.cursor >= 0 && m.cursor < len(m.matches) {
				m.selected = m.matches[m.cursor].Item.DirPath
			}
			return m, tea.Quit
		case "up", "ctrl+p":
			m.moveCursor(-1)
		case "down", "ctrl+n":
			m.moveCursor(1)
		case "backspace", "delete":
			if len(m.query) > 0 {
				m.query = m.query[:len(m.query)-1]
				m.refreshMatches()
			}
		case " ", "space":
			m.query = append(m.query, ' ')
			m.refreshMatches()
		case "ctrl+u":
			m.query = nil
			m.refreshMatches()
		case "ctrl+w":
			m.deleteWord()
			m.refreshMatches()
		default:
			if msg.Type == tea.KeyRunes {
				for _, r := range msg.Runes {
					if r >= ' ' && r != 127 {
						m.query = append(m.query, r)
					}
				}
				m.refreshMatches()
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	var lines []string
	lines = append(lines, "")
	lines = append(lines, m.titleStyle.Render(" README Finder "))
	lines = append(lines, "")
	lines = append(lines, m.infoStyle.Render(fmt.Sprintf("Found %d Overview(s).", len(m.items))))
	lines = append(lines, "")
	lines = append(lines, m.presenter.BuildHeader(m.widths()))
	lines = append(lines, "Search Overviews: "+lipgloss.NewStyle().Foreground(lipgloss.Color("6")).Render(string(m.query)))
	lines = append(lines, m.renderRows()...)
	if len(m.matches) == 0 && len(m.query) > 0 {
		lines = append(lines, m.warnStyle.Render("  (no results)"))
	}
	lines = append(lines, m.helpStyle.Render("↑↓ or Ctrl+P / Ctrl+N navigate  ·  Ctrl+U clear  ·  Ctrl+W delete word  ·  Enter select"))
	return strings.Join(lines, "\n")
}

func (m Model) Selected() string {
	return m.selected
}

func (m Model) Cancelled() bool {
	return m.cancelled
}

func (m *Model) refreshMatches() {
	m.matches = search.Filter(m.items, string(m.query))
	if len(m.matches) == 0 {
		m.cursor = 0
		m.offset = 0
		return
	}
	if m.cursor >= len(m.matches) {
		m.cursor = len(m.matches) - 1
	}
	m.ensureVisible()
}

func (m *Model) moveCursor(delta int) {
	if len(m.matches) == 0 {
		return
	}
	next := m.cursor + delta
	if next < 0 {
		next = 0
	}
	if next >= len(m.matches) {
		next = len(m.matches) - 1
	}
	m.cursor = next
	m.ensureVisible()
}

func (m *Model) ensureVisible() {
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	pageBottom := m.offset + m.cfg.PageSize - 1
	if m.cursor > pageBottom {
		m.offset = m.cursor - m.cfg.PageSize + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m *Model) deleteWord() {
	trimmed := strings.TrimRight(string(m.query), " ")
	if trimmed == "" {
		m.query = nil
		return
	}
	parts := strings.Fields(trimmed)
	if len(parts) <= 1 {
		m.query = nil
		return
	}
	m.query = []rune(strings.Join(parts[:len(parts)-1], " ") + " ")
}

func (m Model) widths() ColumnWidths {
	maxPathLen := 0
	for _, item := range m.items {
		if l := len([]rune(item.RelativePath)); l > maxPathLen {
			maxPathLen = l
		}
	}
	return m.presenter.ComputeColumnWidths(m.width, maxPathLen)
}

func (m Model) renderRows() []string {
	widths := m.widths()
	if len(m.matches) == 0 {
		return nil
	}

	end := min(len(m.matches), m.offset+m.cfg.PageSize)
	rows := make([]string, 0, end-m.offset)
	for idx := m.offset; idx < end; idx++ {
		match := m.matches[idx]
		cursor := " "
		if idx == m.cursor {
			cursor = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6")).Render(">")
		}
		row := m.presenter.BuildRow(match.Item.RelativePath, match.Item.Summary, widths, match.PathMatches, match.SummaryMatches)
		rows = append(rows, cursor+" "+row)
	}
	return rows
}
