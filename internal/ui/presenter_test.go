package ui

import (
	"strings"
	"testing"
)

func TestPresenterBuildRowTruncatesAndKeepsDivider(t *testing.T) {
	p := NewPresenter()
	widths := p.ComputeColumnWidths(60, 40)

	row := p.BuildRow("nested/deeply/long/path/README.md", "summary text for testing presenter behavior", widths, nil, nil)
	if !strings.Contains(row, "│") {
		t.Fatalf("BuildRow() missing divider: %q", row)
	}
	if !strings.Contains(row, "…") {
		t.Fatalf("BuildRow() expected truncated ellipsis: %q", row)
	}
}
