package sem

import "testing"

func TestCallLikeIdentifiersReadsSpreadCalls(t *testing.T) {
	for source, want := range map[string]bool{
		"return { ...helper(id), b: 1 }":  true,
		"return { ... helper(id), b: 1 }": true,
		"return [...helper<number>(id)]":  true,
		"return Math.max(...helper(id))":  true,
		"return other.helper(id)":         false,
		"return other\n  .helper(id)":     false,
		"return other?.helper(id)":        false,
		"return { ...other.helper(id) }":  false,
	} {
		if _, got := callLikeIdentifiers(source, "TypeScript")["helper"]; got != want {
			t.Errorf("%q: found=%t, want %t", source, got, want)
		}
	}
}
