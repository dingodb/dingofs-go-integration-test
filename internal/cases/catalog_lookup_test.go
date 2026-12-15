package cases

import "testing"

func TestLookupReturnsIndependentCase(t *testing.T) {
	for _, c := range Catalog() {
		actual, ok := Lookup(c.ID)
		if !ok || actual.ID != c.ID {
			t.Fatalf("lookup missed %s", c.ID)
		}
		actual.Spec.Required[0] = "changed"
		actual.Definition.Steps[0].Description = "changed"
		again, _ := Lookup(c.ID)
		if again.Spec.Required[0] == "changed" || again.Definition.Steps[0].Description == "changed" {
			t.Fatalf("lookup altered registered case %s", c.ID)
		}
	}
}
