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
	Seconds float64     `xml:"time,attr"`
	Name    string      `xml:"name,attr"`
	Class   string      `xml:"classname,attr,omitempty"`
	Failure *junitIssue `xml:"failure,omitempty"`
	Error   *junitIssue `xml:"error,omitempty"`
	Skipped *junitIssue `xml:"skipped,omitempty"`
	Output  string      `xml:"system-out,omitempty"`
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
	summary := r.Summary()
	observed := false
	for _, c := range r.Cases {
		j := junitCase{Name: c.ID, Class: c.GroupID, Seconds: c.RunDuration.Seconds()}
		issue := &junitIssue{Message: string(c.Status), Text: strings.Join(c.Errors, "\n")}
		switch c.Status {
		case Pass:
		case Observed:
			issue.Type = "diagnostic"
			j.Skipped = issue
			observed = true
		case Fail:
			j.Failure = issue
		case Error, Blocked, Timeout, CancelledStatus:
			issue.Type = string(c.Status)
			j.Error = issue
		case Inconclusive:
			issue.Type = "inconclusive"
			j.Error = issue
		case Skip:
			j.Skipped = issue
			if c.SkipReason != "" {
				issue.Text = c.SkipReason
				issue.Type = "unsupported-capability"
			}
		default:
			issue.Type = "invalid-status"
			j.Error = issue
		}
		var lines []string
		if r.RunName != "" {
			lines = append(lines, "run_name="+r.RunName+" execution_id="+r.ExecutionID)
		}
		for _, match := range r.Matches(c) {
			lines = append(lines, "issue="+match.Issue+" status="+string(match.Status)+" step="+match.Step+" check="+match.Check+" "+match.Reason)
		}
		if c.EnvironmentProfile != "" || c.InstanceID != "" {
			lines = append(lines, "suite="+c.Suite+" environment_profile="+c.EnvironmentProfile+" session="+c.SessionID+" instance="+c.InstanceID)
		}
		for _, step := range c.StepExecutions {
			line := StepLine(step)
			lines = append(lines, line)
			switch step.Status {
			case "FAIL", "ERROR", "INCONCLUSIVE", "UNKNOWN", "BLOCKED", "TIMEOUT", "CANCELLED":
				issue.Text = strings.TrimSpace(issue.Text + "\n" + line)
			}
		}
		j.Output = strings.Join(lines, "\n")
		s.Cases = append(s.Cases, j)
	}
	if observed {
		s.Cases = append(s.Cases, junitCase{Name: "diagnostic-observations", Error: &junitIssue{Type: "diagnostic-observation", Message: "observations do not establish persistence PASS"}})
	}
	// Observations already have their own failing sentinel. Missing required
	// tasks may have no testcase at all, so always publish coverage gaps.
	if summary.Verdict == "UNFINISHED" || (summary.Verdict == "INCOMPLETE" && !observed) || len(summary.Gaps) > 0 {
		s.Cases = append(s.Cases, junitCase{Name: "coverage", Error: &junitIssue{Type: "coverage", Message: "required coverage incomplete", Text: strings.Join(append([]string{summary.Line()}, summary.Gaps...), "\n")}})
	}
	errors := summary.Errors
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
