package report

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"
)

func TestJUnitNeverGreensIncomplete(t *testing.T) {
	for _, r := range []Report{{}, {Cases: []CaseResult{{ID: "c", Status: Inconclusive}}}, {Cases: []CaseResult{{ID: "c", Status: Skip}}}, {Cases: []CaseResult{{ID: "c", Status: Fail}}, CleanupErrors: []string{"cleanup failed"}}} {
		d := t.TempDir()
		if err := WriteJUnit(d, r); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(d, "junit.xml"))
		if err != nil {
			t.Fatal(err)
		}
		var suite struct {
			Cases []struct {
				Failure *struct{} `xml:"failure"`
				Error   *struct{} `xml:"error"`
			} `xml:"testcase"`
		}
		if err = xml.Unmarshal(b, &suite); err != nil {
			t.Fatal(err)
		}
		errors, failures := 0, 0
		for _, c := range suite.Cases {
			if c.Error != nil {
				errors++
			}
			if c.Failure != nil {
				failures++
			}
		}
		if errors == 0 {
			t.Fatalf("green XML: %s", b)
		}
		if len(r.CleanupErrors) > 0 && failures != 1 {
			t.Fatalf("original failure lost: %s", b)
		}
	}
}
