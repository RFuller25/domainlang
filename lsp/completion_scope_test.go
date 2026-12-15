package lsp

import (
	"slices"
	"testing"
)

func labels(items []map[string]any) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it["label"].(string))
	}
	return out
}

func has(items []map[string]any, want string) bool {
	return slices.Contains(labels(items), want)
}

func TestInnateDomainOffersTheScopes(t *testing.T) {
	got := CompletionItems("Innate Domain: ")
	if !has(got, "Advent of Code") {
		t.Errorf("got %v, want the scopes this build has", labels(got))
	}
	for _, it := range got {
		if it["detail"] != "Innate Domain" {
			t.Errorf("item %v is not labelled as a scope", it["label"])
		}
	}
}
