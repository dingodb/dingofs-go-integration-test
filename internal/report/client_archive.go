package report

import (
	"bytes"
	"compress/gzip"
	"encoding/json"

	"dingofs-test/internal/configfile"
)

// Keep one sanitized snapshot per launch. Instances reference launches by
// index, so shared sessions don't duplicate flags for every test case.
func (r Report) writeClientArchive(dir string) error {
	if len(r.ClientConfigs) == 0 {
		return nil
	}
	type instance struct {
		Case    string `json:"case_id"`
		ID      string `json:"instance_id"`
		Session string `json:"session_id"`
		Clients []int  `json:"client_indexes"`
	}
	out := struct {
		Run     string                  `json:"run_id"`
		Clients []ClientView            `json:"clients"`
		Cases   []instance              `json:"cases"`
		Logs    map[string][]LogExcerpt `json:"failure_logs_by_session,omitempty"`
	}{Run: r.RunID, Logs: map[string][]LogExcerpt{}}
	byGroup := map[string][]int{}
	for i, e := range r.ClientConfigs {
		out.Clients = append(out.Clients, e.View())
		byGroup[e.GroupID] = append(byGroup[e.GroupID], i)
	}
	for _, c := range r.Cases {
		item := instance{Case: c.ID, ID: c.InstanceID, Session: c.SessionID}
		for _, i := range byGroup[c.GroupID] {
			if out.Clients[i].MatchesCase(c) {
				item.Clients = append(item.Clients, i)
			}
		}
		if len(item.Clients) > 0 {
			out.Cases = append(out.Cases, item)
		}
	}
	for _, g := range r.Groups {
		for _, l := range g.Logs {
			if l.Text != "" {
				l.Text, l.Note = configfile.RedactConsole([]byte(l.Text))
			}
			out.Logs[g.SessionID] = append(out.Logs[g.SessionID], l)
		}
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if err := json.NewEncoder(zw).Encode(out); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return AtomicWrite(dir, "client-diagnostics.json.gz", buf.Bytes())
}
