package engine

import (
	"testing"
	"time"
)

func TestSuggestReturnsRankedPrefixMatches(t *testing.T) {
	now := time.Now().UTC()
	eng := New()
	err := eng.Build([]Suggestion{
		{Text: "autocomplete", Frequency: 90, LastSeen: now},
		{Text: "autocomplete api", Frequency: 70, LastSeen: now.Add(-2 * time.Hour)},
		{Text: "algorithm", Frequency: 150, LastSeen: now},
	})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	results := eng.Suggest("aut", 5)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Text != "autocomplete" {
		t.Fatalf("expected best result to be autocomplete, got %q", results[0].Text)
	}
}
