package cli

import (
	_ "embed"
	"encoding/xml"
	"html/template"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"dingofs-test/internal/report"
)

//go:embed execution_page.html.tmpl
var executionPage string

func relativeLink(dir, path string) string {
	if path == "" {
		return ""
	}
	if filepath.Base(path) == "report.json" {
		path = filepath.Join(filepath.Dir(path), "report.html")
	}
	if filepath.Ext(path) != ".html" {
		return ""
	}
	if st, err := os.Lstat(path); err != nil || !st.Mode().IsRegular() {
		return ""
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return ""
	}
	return (&url.URL{Path: "./" + filepath.ToSlash(rel)}).String()
}

var executionTemplate = makeExecutionTemplate(relativeLink, executionPage, false)

func makeExecutionTemplate(link func(string, string) string, page string, online bool) *template.Template {
	return template.Must(template.New("execution").Funcs(template.FuncMap{
		"unavailable": func(id string, b executionBatch) string { return resolveBatch(id, b).reason },
		"online":      func() bool { return online }, "portalRail": report.ExecutionRail, "link": link, "join": strings.Join,
		"bad": func(s report.Status) bool { return s != report.Pass && s != report.Skip && s != report.Observed },
	}).Parse(page))
}

func (x executionRecord) junit(dir string) error {
	type item struct {
		Name    string  `xml:"name,attr"`
		Class   string  `xml:"classname,attr"`
		Failure *string `xml:"failure,omitempty"`
		Error   *string `xml:"error,omitempty"`
		Skipped *string `xml:"skipped,omitempty"`
	}
	suite := struct {
		XMLName  xml.Name `xml:"testsuite"`
		Name     string   `xml:"name,attr"`
		Tests    int      `xml:"tests,attr"`
		Failures int      `xml:"failures,attr"`
		Errors   int      `xml:"errors,attr"`
		Skipped  int      `xml:"skipped,attr"`
		Cases    []item   `xml:"testcase"`
	}{Name: x.ID}
	for _, t := range x.tasks() {
		c := item{Name: t.ID, Class: t.Group + "." + t.Profile}
		msg := string(t.Status) + " " + t.Reason
		switch t.Status {
		case report.Pass:
		case report.Skip, report.Observed:
			c.Skipped = &msg
			suite.Skipped++
		case report.Fail:
			c.Failure = &msg
			suite.Failures++
		default:
			c.Error = &msg
			suite.Errors++
		}
		suite.Cases = append(suite.Cases, c)
	}
	if x.Verdict != "PASS" && (x.Verdict != "FAIL" || suite.Failures == 0) {
		msg := x.Verdict + " " + strings.Join(x.Problems, " ")
		suite.Cases = append(suite.Cases, item{Name: "execution", Class: "controller", Error: &msg})
		suite.Errors++
	}
	suite.Tests = len(suite.Cases)
	b, err := xml.MarshalIndent(suite, "", "  ")
	if err != nil {
		return err
	}
	return report.AtomicWrite(dir, "junit.xml", append([]byte(xml.Header), b...))
}
