package cli

import (
	"io"
	"testing"

	"dingofs-test/internal/config"
	"dingofs-test/internal/testscope"
)

// Joint publication belongs to explicit regression. Check exact case/profile
// pairs against the maintained suite, even when overall module counts match.
func TestPublicationExplicitOnly(t *testing.T) {
	t.Chdir("../..")
	const file = "configs/suites/managed/filesystem/publication.yaml"
	const suite = "joint-publication"
	listing, err := config.ListFile(file)
	if err != nil {
		t.Fatal(err)
	}
	c, err := testscope.Load()
	if err != nil {
		t.Fatal(err)
	}
	type pair struct{ id, profile string }
	want := map[pair]bool{}
	var ids []string
	for _, group := range listing.Selections[suite] {
		for _, id := range group.Cases {
			k := pair{id, group.EnvironmentProfile}
			if want[k] {
				t.Fatalf("duplicate joint route: %v", k)
			}
			want[k] = true
			ids = append(ids, id)
		}
	}
	if len(want) == 0 {
		t.Fatal("empty joint-publication suite")
	}
	for _, r := range c.Selections {
		if want[pair{r.Case, r.Profile}] && (r.Sample || r.Smoke) {
			t.Errorf("%s/%s unexpectedly in default scope", r.Case, r.Profile)
		}
	}
	steps, err := businessSequence(businessFlags{standalone: true, caseIDs: ids}, false, "", devInventory, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range steps {
		if step.Config != file || step.Suite != suite {
			continue
		}
		for _, id := range step.ids {
			k := pair{id, step.profile}
			if !want[k] {
				t.Errorf("extra or repeated route: %v", k)
			}
			delete(want, k)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing joint-publication routes: %v", want)
	}
}
