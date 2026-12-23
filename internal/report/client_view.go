package report

import (
	"path/filepath"
	"time"

	"dingofs-test/internal/configfile"
)

// ClientView is the allowlist shared by terminal queries and report pages.
// Launch proofs, credentials and arbitrary command output never enter this view.
type ClientView struct {
	Startup                                                string `json:",omitempty"`
	Group, Session, Role, Host, Profile, ID                string
	Generation, PID                                        int
	Started, Stopped                                       time.Time `json:",omitzero"`
	ReusedCache                                            bool
	Config, Base, SHA256, Mount, Cache, Log, Console, Port string
	Flags, Sources                                         map[string]string `json:",omitempty"`
	Status, Reason                                         string
}

func (e ClientConfigEvidence) View() ClientView {
	v := ClientView{Group: e.GroupID, Session: e.SessionID, Role: e.Role, Host: e.Host, Profile: e.Profile, ID: e.ResourceID, Generation: e.Generation, PID: e.PID, Started: e.StartedAt, Stopped: e.StoppedAt, ReusedCache: e.ReusedCache, Mount: e.Mount, Status: e.Status, Reason: e.Reason}
	if p := e.Launch; p != nil && p.Startup.Launcher != "" {
		v.Startup = p.Startup.Launcher + " / " + p.Startup.Mode
	}
	if e.BaseConfig != nil {
		v.Base = e.BaseConfig.Path
	}
	if s := e.Snapshot; s != nil {
		v.Config, v.SHA256 = s.Path, s.SHA256
		v.Flags = configfile.Redact(s.Flags)
		v.Sources = map[string]string{}
		for k, src := range s.Sources {
			switch src {
			case "profile", "runtime", "base_config", "override":
				v.Sources[k] = src
			}
		}
		v.Log, v.Cache, v.Port = v.Flags["log_dir"], v.Flags["cache_dir"], v.Flags["vfs_dummy_server_port"]
		if v.Log != "" && e.Status == "generated" {
			v.Console = filepath.Join(v.Log, "console.log")
		}
	}
	return v
}

// Overlap uses half-open lifetimes. Older reports can only identify a session.
func (v ClientView) MatchesCase(c CaseResult) bool {
	if c.SessionID == "" || v.Group != c.GroupID || v.Session != "" && v.Session != c.SessionID {
		return false
	}
	if !c.ClientWindowEnd.IsZero() && !v.Started.IsZero() && !v.Started.Before(c.ClientWindowEnd) {
		return false
	}
	return v.Stopped.IsZero() || c.ClientWindowStart.IsZero() || v.Stopped.After(c.ClientWindowStart)
}
