package parser

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"readme-finder-go/internal/config"
	"readme-finder-go/internal/domain"
)

var (
	overviewHeadingPattern = regexp.MustCompile(`(?i)^\s{0,3}#\s+overview\s*#*\s*$`)
	anyHeadingPattern      = regexp.MustCompile(`^\s{0,3}#{1,6}\s+.*$`)
)

func ParseReadme(path string, root string, cfg config.App) ([]domain.SearchItem, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	sections := extractOverviewContents(string(source))
	if len(sections) == 0 {
		return nil, nil
	}

	dirPath := filepath.Dir(path)
	relativePath, err := filepath.Rel(root, path)
	if err != nil {
		return nil, err
	}

	items := make([]domain.SearchItem, 0, len(sections))
	for _, content := range sections {
		flattened := strings.Join(strings.Fields(content), " ")
		summary := flattened
		if len([]rune(summary)) > cfg.SummaryMaxLength {
			summary = string([]rune(summary)[:cfg.SummaryMaxLength])
		}

		items = append(items, domain.SearchItem{
			DirPath:      dirPath,
			RelativePath: filepath.ToSlash(relativePath),
			Content:      content,
			Summary:      summary,
		})
	}

	return items, nil
}

func extractOverviewContents(source string) []string {
	lines := splitLines(source)

	var sections []string
	var content strings.Builder
	capturing := false

	flush := func() {
		trimmed := strings.TrimSpace(content.String())
		if trimmed != "" {
			sections = append(sections, trimmed)
		}
		content.Reset()
	}

	for _, line := range lines {
		trimmedLine := strings.TrimRight(line, "\r\n")
		switch {
		case overviewHeadingPattern.MatchString(trimmedLine):
			if capturing {
				flush()
			}
			capturing = true
		case capturing && anyHeadingPattern.MatchString(trimmedLine):
			flush()
			capturing = false
		case capturing:
			content.WriteString(line)
		}
	}

	if capturing {
		flush()
	}

	return sections
}

func splitLines(source string) []string {
	if source == "" {
		return nil
	}

	lines := strings.SplitAfter(source, "\n")
	if !strings.HasSuffix(source, "\n") {
		return lines
	}
	return lines[:len(lines)-1]
}
