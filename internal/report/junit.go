package report

import (
	"encoding/xml"
	"strings"
)

type junitIssue struct {
	Type    string `xml:"type,attr,omitempty"`
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}
type junitCase struct {
	Name    string      `xml:"name,attr"`
	Class   string      `xml:"classname,attr,omitempty"`
	Failure *junitIssue `xml:"failure,omitempty"`
	Error   *junitIssue `xml:"error,omitempty"`
	Skipped *junitIssue `xml:"skipped,omitempty"`
}
type junitSuite struct {
	XMLName  xml.Name    `xml:"testsuite"`
	Name     string      `xml:"name,attr"`
	Tests    int         `xml:"tests,attr"`
	Failures int         `xml:"failures,attr"`
	Errors   int         `xml:"errors,attr"`
	Skipped  int         `xml:"skipped,attr"`
	Cases    []junitCase `xml:"testcase"`
}

func WriteJUnit(dir string, r Report) error {
	s := junitSuite{Name: "DingoFSTest"}
	coverage := len(r.Cases) == 0
	passed := 0
	observed := false
	for _, c := range r.Cases {
		j := junitCase{Name: c.ID, Class: c.GroupID}
		issue := &junitIssue{Message: string(c.Status), Text: strings.Join(c.Errors, "\n")}
		switch c.Status {
		case Pass:
			passed++
		case Observed:
			issue.Type = "diagnostic"
			j.Skipped = issue
			observed = true
		case Fail:
			j.Failure = issue
		case Error:
			j.Error = issue
		case Inconclusive:
			issue.Type = "inconclusive"
			j.Error = issue
		case Skip:
			j.Skipped = issue
			coverage = coverage || (!c.Optional && len(c.MissingCapabilities) == 0)
			if c.SkipReason != "" {
				issue.Text = c.SkipReason
				issue.Type = "unsupported-capability"
			}
		default:
			issue.Type = "invalid-status"
			j.Error = issue
		}
		s.Cases = append(s.Cases, j)
	}
	if observed {
		s.Cases = append(s.Cases, junitCase{Name: "diagnostic-observations", Error: &junitIssue{Type: "diagnostic-observation", Message: "observations do not establish persistence PASS"}})
	}
	if coverage || !observed && passed == 0 && len(r.Cases) > 0 && r.ExitCode() == 3 {
		s.Cases = append(s.Cases, junitCase{Name: "coverage", Error: &junitIssue{Type: "coverage", Message: "required coverage incomplete"}})
	}
	errors := append(append([]string{}, r.Errors...), r.CleanupErrors...)
	for _, g := range r.Groups {
		errors = append(errors, g.Errors...)
	}
	if r.Cancelled {
		errors = append(errors, "run cancelled")
	}
	if len(errors) > 0 {
		s.Cases = append(s.Cases, junitCase{Name: "infrastructure", Error: &junitIssue{Type: "infrastructure", Message: "run infrastructure failure", Text: strings.Join(errors, "\n")}})
	}
	for _, c := range s.Cases {
		s.Tests++
		if c.Failure != nil {
			s.Failures++
		}
		if c.Error != nil {
			s.Errors++
		}
		if c.Skipped != nil {
			s.Skipped++
		}
	}
	b, err := xml.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWrite(dir, "junit.xml", append([]byte(xml.Header), b...))
}
