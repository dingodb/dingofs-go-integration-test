package configfile

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Workspace identifies a dynamic client without carrying any host paths.
// A zero value is the pre-layout format, also used by fixed-port clients.
type Workspace struct {
	Stamp    string `json:"stamp"`
	Scenario string `json:"scenario"`
	Run      string `json:"run"`
	Session  string `json:"session"`
}

var (
	fullID      = regexp.MustCompile("^[a-f0-9]{32}$")
	unsafeLabel = regexp.MustCompile("[^A-Za-z0-9._-]+")
	clientRole  = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$")
)

func ScenarioName(group string) string {
	label, _, _ := strings.Cut(group, "--")
	label = unsafeLabel.ReplaceAllString(label, "-")
	label = strings.Trim(label[:min(48, len(label))], "-_.")
	if label == "" {
		return "group"
	}
	return label
}
func NewWorkspace(start time.Time, run, session, group string) Workspace {
	if start.IsZero() {
		start = time.Now()
	}
	return Workspace{Stamp: start.In(time.FixedZone("CST", 8*3600)).Format("20060102-150405"), Scenario: ScenarioName(group), Run: run, Session: session}
}
func (w Workspace) RoleDir(role string) (string, error) {
	if !fullID.MatchString(w.Run) || !fullID.MatchString(w.Session) || !clientRole.MatchString(role) || w.Scenario != ScenarioName(w.Scenario) {
		return "", fmt.Errorf("invalid workspace identity")
	}
	if _, err := time.Parse("20060102-150405", w.Stamp); err != nil {
		return "", err
	}
	return filepath.Join("runs", w.Stamp+"-"+w.Run, "sessions", w.Scenario+"-"+w.Session, role), nil
}
func (w Workspace) Instance(resource, role string) (string, error) {
	if w == (Workspace{}) {
		return resource, nil
	}
	if _, err := w.RoleDir(role); err != nil {
		return "", err
	}
	if resource == w.Session+"-"+role {
		return "start-01", nil
	}
	raw, ok := strings.CutPrefix(resource, w.Session+"-r")
	digits, ends := strings.CutSuffix(raw, "-"+role)
	i, err := strconv.ParseUint(digits, 10, 32)
	if !ok || !ends || err != nil || i == 0 || strconv.FormatUint(i, 10) != digits {
		return "", fmt.Errorf("invalid workspace restart identity")
	}
	return fmt.Sprintf("start-%02d", i+1), nil
}
