package parser

import (
	"path/filepath"
	"strings"
	"testing"

	"readme-finder-go/internal/config"
)

func TestParseReadmeSamples(t *testing.T) {
	root := filepath.Join("..", "..", "docs", "readme-finder", "samples")
	cfg := config.Default()

	tests := []struct {
		name         string
		relativePath string
		wantCount    int
		wantContains []string
	}{
		{name: "valid", relativePath: "valid/README.md", wantCount: 1, wantContains: []string{"This is a valid overview text for testing."}},
		{name: "wrong level", relativePath: "invalid/wrong-level/README.md", wantCount: 0},
		{name: "no space", relativePath: "invalid/no-space/README.md", wantCount: 0},
		{name: "japanese heading", relativePath: "invalid/japanese-heading/README.md", wantCount: 0},
		{name: "multi overview", relativePath: "multi-overview/README.md", wantCount: 2, wantContains: []string{"FIRST overview", "SECOND overview"}},
		{name: "case insensitive", relativePath: "edge-cases/case-insensitive/README.md", wantCount: 1, wantContains: []string{"matched because of the 'i' flag"}},
		{name: "extra spaces", relativePath: "edge-cases/extra-spaces/README.md", wantCount: 1, wantContains: []string{"Content after extra spaces in heading."}},
		{name: "at end", relativePath: "edge-cases/at-end/README.md", wantCount: 1, wantContains: []string{"end of the file"}},
		{name: "immediately followed", relativePath: "edge-cases/immediately-followed/README.md", wantCount: 0},
		{name: "multiline", relativePath: "edge-cases/multiline/README.md", wantCount: 1, wantContains: []string{"Line 1", "Line 2", "Line 3"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(root, filepath.FromSlash(tt.relativePath))
			items, err := ParseReadme(path, root, cfg)
			if err != nil {
				t.Fatalf("ParseReadme() error = %v", err)
			}
			if len(items) != tt.wantCount {
				t.Fatalf("ParseReadme() count = %d, want %d", len(items), tt.wantCount)
			}
			for _, want := range tt.wantContains {
				found := false
				for _, item := range items {
					if strings.Contains(item.Content, want) || strings.Contains(item.Summary, want) {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("ParseReadme() did not include %q in any item", want)
				}
			}
		})
	}
}
