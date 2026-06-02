package search

import (
	"testing"

	"readme-finder-go/internal/domain"
)

func TestFilterUsesAndMatchingAndRanksPathHigher(t *testing.T) {
	items := []domain.SearchItem{
		{RelativePath: "apps/logger/README.md", Summary: "logging package for services"},
		{RelativePath: "docs/guide/README.md", Summary: "setup guide for logger"},
		{RelativePath: "apps/api/README.md", Summary: "service overview"},
	}

	results := Filter(items, "logger guide")
	if len(results) != 1 {
		t.Fatalf("Filter() count = %d, want 1", len(results))
	}
	if results[0].Item.RelativePath != "docs/guide/README.md" {
		t.Fatalf("Filter() result path = %q, want docs/guide/README.md", results[0].Item.RelativePath)
	}

	results = Filter(items, "logger")
	if len(results) != 2 {
		t.Fatalf("Filter() count = %d, want 2", len(results))
	}
	if results[0].Item.RelativePath != "apps/logger/README.md" {
		t.Fatalf("Filter() first result = %q, want path hit to rank first", results[0].Item.RelativePath)
	}
}
