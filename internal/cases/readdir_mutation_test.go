package cases

import "testing"

func TestMutationPageStatusAllowsStaleNamesUntilConvergence(t *testing.T) {
	expected := map[string]bool{"new": true}
	for _, tc := range []struct {
		name         string
		pages        [][]string
		valid, exact bool
	}{
		{"stale name", [][]string{{"old"}}, true, false},
		{"missing final entry", nil, true, false},
		{"target", [][]string{{"new"}}, true, true},
		{"duplicate", [][]string{{"new"}, {"new"}}, false, false},
		{"oversized page", [][]string{{"old", "new"}}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			valid, exact := mutationPageStatus(tc.pages, expected, 1)
			if valid != tc.valid || exact != tc.exact {
				t.Fatalf("valid=%v exact=%v", valid, exact)
			}
		})
	}
}
