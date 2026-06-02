package crawler

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"readme-finder-go/internal/config"
)

func TestFindReadmeFilesSkipsHiddenAndConfiguredDirectories(t *testing.T) {
	root := t.TempDir()

	mustWrite(t, filepath.Join(root, "README.md"), "# Overview\nroot")
	mustWrite(t, filepath.Join(root, "node_modules", "README.md"), "# Overview\nskip")
	mustWrite(t, filepath.Join(root, "dist", "README.md"), "# Overview\nskip")
	mustWrite(t, filepath.Join(root, ".hidden", "README.md"), "# Overview\nskip")
	mustWrite(t, filepath.Join(root, "apps", "demo", "readme.md"), "# Overview\nnested")

	got, err := FindReadmeFiles(root, config.Default())
	if err != nil {
		t.Fatalf("FindReadmeFiles() error = %v", err)
	}

	rel := make([]string, 0, len(got))
	for _, path := range got {
		value, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatalf("filepath.Rel() error = %v", err)
		}
		rel = append(rel, filepath.ToSlash(value))
	}
	slices.Sort(rel)

	want := []string{"README.md", "apps/demo/readme.md"}
	if !slices.Equal(rel, want) {
		t.Fatalf("FindReadmeFiles() = %v, want %v", rel, want)
	}
}

func mustWrite(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
