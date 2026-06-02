package ui

import (
	"io"

	"readme-finder-go/internal/config"
	"readme-finder-go/internal/domain"

	tea "github.com/charmbracelet/bubbletea"
)

func RunSearch(cfg config.App, items []domain.SearchItem, input io.Reader, output io.Writer) (string, bool, error) {
	model := NewModel(cfg, items)
	program := tea.NewProgram(
		model,
		tea.WithInput(input),
		tea.WithOutput(output),
		tea.WithAltScreen(),
	)

	finalModel, err := program.Run()
	if err != nil {
		return "", false, err
	}

	result, ok := finalModel.(Model)
	if !ok {
		return "", false, nil
	}
	return result.Selected(), result.Cancelled(), nil
}
