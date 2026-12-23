package report

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// Only publish known artifacts of indexed runs. In particular an archived
// report.html is untrusted input. Always rebuild it from its JSON snapshot.
type reportSite struct {
	owner                 string
	root                  *os.Root
	workers               map[string]bool
	index, history, daily []byte
	gzipIndex             []byte
	packets               map[string][]byte
	runs                  map[string]string // slash-separated directory -> RunID
}

func loadSite(dir string, root *os.Root) (*reportSite, error) {
	h, err := ScanHistory(dir, time.Now())
	if err != nil {
		return nil, err
	}
	h.Archives = nil
	site := &reportSite{packets: map[string][]byte{}, root: root, workers: map[string]bool{}, runs: map[string]string{}}
	for i := range h.Runs {
		row := &h.Runs[i]
		if workerFile.MatchString(filepath.Base(row.reportPath)) {
			site.workers[filepath.ToSlash(row.reportPath)] = true
			continue
		}
		folder := filepath.ToSlash(filepath.Dir(row.reportPath))
		site.runs[folder] = row.ID
		row.URL = row.URL[:strings.LastIndex(row.URL, "/")+1] + "report.html"
		row.portal.URL = row.URL
		row.Format = "HTML"
	}
	// Keep the offline file self contained. The live view only loads the
	// selected evidence. Content addresses prevent mixing different refreshes.
	pack := func(p *portalRun) error {
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		key := fmt.Sprintf("portal/%x.json", sha256.Sum256(data))
		site.packets[key] = data
		p.DetailURL = key
		p.Instances = nil
		p.Groups, p.Excluded, p.Replay = nil, nil, nil
		for n := range p.Tasks {
			t := &p.Tasks[n]
			t.Steps, t.Checks, t.Files, t.Observations, t.Mount, t.Paths, t.Cache = nil, nil, nil, nil, nil, nil, nil
			t.Description, t.Session, t.Instance, t.Remount = "", "", "", ""
		}
		return nil
	}
	for i := range h.Runs {
		if err := pack(h.Runs[i].portal); err != nil {
			return nil, err
		}
	}
	for _, v := range h.reviews {
		for _, r := range v.MatrixRuns {
			if r.Snapshot != nil {
				if err := pack(r.Snapshot); err != nil {
					return nil, err
				}
			}
		}
	}
	var b bytes.Buffer
	h.DailyLink = true
	if err := historyTemplate.Execute(&b, &h); err != nil {
		return nil, err
	}
	site.index = b.Bytes()
	var compressed bytes.Buffer
	z, _ := gzip.NewWriterLevel(&compressed, gzip.BestSpeed)
	if _, err := z.Write(site.index); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	site.gzipIndex = compressed.Bytes()
	site.history, err = json.Marshal(h)
	if err != nil {
		return nil, err
	}
	_, _, body := h.dailyDraft()
	site.daily = []byte(body)
	return site, nil
}

func loopback(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

func (s *reportSite) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !loopback(r.Host) {
		http.Error(w, "invalid host", http.StatusForbidden)
		return
	}
	s.serveArtifacts(w, r)
}

func (s *reportSite) serveArtifacts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "read only", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	send := func(kind string, content []byte) {
		w.Header().Set("Content-Type", kind+"; charset=utf-8")
		http.ServeContent(w, r, path.Base(name), time.Time{}, bytes.NewReader(content))
	}
	if packet, ok := s.packets[name]; ok {
		send("application/json", packet)
		return
	}
	switch name {
	case "", "index.html":
		w.Header().Set("Vary", "Accept-Encoding")
		for _, encoding := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
			if strings.EqualFold(strings.TrimSpace(encoding), "gzip") && r.Header.Get("Range") == "" {
				w.Header().Set("Content-Encoding", "gzip")
				send("text/html", s.gzipIndex)
				return
			}
		}
		send("text/html", s.index)
		return
	case "history.json":
		send("application/json", s.history)
		return
	case "daily/daily.md":
		send("text/plain", s.daily)
		return
	}
	if !fs.ValidPath(name) || strings.ContainsAny(name, "\\\x00") {
		http.NotFound(w, r)
		return
	}
	dir, artifact := path.Dir(name), path.Base(name)
	if at := strings.LastIndex("/"+name, "/configs/"); at >= 0 {
		dir, artifact = path.Clean(strings.TrimPrefix(("/" + name)[:at], "/")), name[at:]
	}
	id, ok := s.runs[dir]
	if !ok && !s.workers[name] {
		http.NotFound(w, r)
		return
	}
	render := artifact == "report.html"
	switch artifact {
	case "report.html":
		name = path.Join(dir, "report.json")
	case "report.json", "manifest.json", "diagnostics.json", "resources.json", "summary.json", "report.md", "junit.xml":
	default:
		if !s.workers[name] && !evidenceFile.MatchString(artifact) && !archivePath.MatchString(artifact) {
			http.NotFound(w, r)
			return
		}
	}
	// Reject links inside the root as well as links leaving it.
	for p := name; p != "."; p = path.Dir(p) {
		fi, err := s.root.Lstat(filepath.FromSlash(p))
		if err != nil || fi.Mode()&os.ModeSymlink != 0 || (p == name && !fi.Mode().IsRegular()) {
			http.NotFound(w, r)
			return
		}
	}
	f, err := s.root.Open(filepath.FromSlash(name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	if render {
		var report Report
		if err := json.NewDecoder(f).Decode(&report); err != nil || !matchesOwner(report, id, s.owner) {
			http.Error(w, "report changed, refresh the index", http.StatusConflict)
			return
		}
		report.NormalizeLegacyType()
		b, err := RenderHTML(report)
		if err != nil {
			http.Error(w, "cannot render report", 500)
			return
		}
		send("text/html", b)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if strings.HasSuffix(name, ".json") {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	}
	http.ServeContent(w, r, artifact, time.Time{}, f)
}

// Poll metadata only. Re-read saved reports on changes and at the UTC day
// boundary, keeping the last valid snapshot available throughout a refresh.
func siteStamp(dir string) (string, error) {
	hash := sha256.New()
	fmt.Fprintln(hash, time.Now().UTC().Format("2006-01-02"))
	err := filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && name != dir && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		switch n := d.Name(); {
		case filepath.Dir(name) == filepath.Join(dir, "report-reviews") && strings.HasSuffix(n, ".json"),
			n == "full-matrix.json", n == "report.json", n == "manifest.json", n == "tasks.csv", n == "case-summary.csv", n == "attempts.csv", workerFile.MatchString(n):
			info, err := d.Info()
			if err != nil {
				return err
			}
			fmt.Fprintf(hash, "%q %d %d\n", name, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return fmt.Sprintf("%x", hash.Sum(nil)), err
}

func ServeHistory(dir, addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || !loopback(host) {
		return fmt.Errorf("--serve requires a loopback address such as 127.0.0.1:8890")
	}
	return serveReports(dir, addr, false, nil)
}

// ServePreview creates an opt-in, process-scoped read-only link on a
// specific private interface. The browser and SSH client can use different
// network routes. No credential is stored in the report or on disk.
func ServePreview(dir, addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || !net.ParseIP(host).IsPrivate() {
		return fmt.Errorf("--preview requires a private interface IP and port")
	}
	return serveReports(dir, addr, true, nil)
}

func previewHandler(addr, prefix string, next http.Handler) http.Handler {
	files := http.StripPrefix(prefix, next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		if err != nil || !(ip.IsPrivate() || ip.IsLoopback()) || (r.Host != addr && r.Host+":80" != addr) {
			http.Error(w, "仅限工作机内网访问", http.StatusForbidden)
			return
		}
		if r.URL.Path == prefix && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			http.Redirect(w, r, prefix+"/", http.StatusTemporaryRedirect)
			return
		}
		if !strings.HasPrefix(r.URL.Path, prefix+"/") {
			http.Error(w, "请使用本次生成的完整报告链接。服务重启后，旧链接会失效。", http.StatusNotFound)
			return
		}
		files.ServeHTTP(w, r)
		if r.Method == http.MethodGet && r.URL.Path == prefix+"/" {
			log.Printf("DingoFS · preview requested from %s", host)
		}
	})
}

// ServeTeam shares the live snapshot cache with local and preview modes.
// The caller supplies network access checks and the execution routes.
func ServeTeam(dir, addr string, wrap func(http.Handler) http.Handler) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || !net.ParseIP(host).IsPrivate() || wrap == nil {
		return fmt.Errorf("private address and access handler required")
	}
	return serveReports(dir, addr, false, wrap)
}

func serveReports(dir, addr string, preview bool, wrap func(http.Handler) http.Handler) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	stamp, err := siteStamp(dir)
	if err != nil {
		return err
	}
	initial, err := loadSite(dir, root)
	if err != nil {
		return err
	}
	var live atomic.Pointer[reportSite]
	live.Store(initial)
	done := make(chan struct{})
	defer close(done)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				next, err := siteStamp(dir)
				if err == nil && next != stamp {
					var site *reportSite
					if site, err = loadSite(dir, root); err == nil {
						live.Store(site)
						stamp = next
					}
				}
				if err != nil {
					log.Printf("report refresh failed: %v", err)
				}
			}
		}
	}()
	var handler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { live.Load().ServeHTTP(w, r) })
	if wrap != nil {
		handler = wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { live.Load().serveArtifacts(w, r) }))
	} else if preview {
		prefix := "/view/" + rand.Text()
		handler = previewHandler(listener.Addr().String(), prefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { live.Load().serveArtifacts(w, r) }))
		fmt.Printf("DingoFS · private preview · keep this link private · http://%s%s/\n", listener.Addr(), prefix)
	} else {
		log.Printf("DingoFS · http://%s/ · %d runs · read-only", listener.Addr(), len(initial.runs))
	}
	server := http.Server{ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 60 * time.Second, Handler: handler}
	return server.Serve(listener)
}

// WorkerSnapshot matches a controller-owned worker report filename.
func WorkerSnapshot(name string) bool { return workerFile.MatchString(name) }

// ServeIndexedArtifact reuses the allowlist for runs imported from results/.
func ServeIndexedArtifact(w http.ResponseWriter, r *http.Request, source, id, artifact string) {
	ServeExecutionArtifact(w, r, source, id, artifact, "")
}

func matchesOwner(raw Report, id, owner string) bool {
	return raw.RunID == id && (owner == "" || raw.ExecutionID == "" || raw.ExecutionID == owner)
}

// ServeExecutionArtifact also verifies the controller for non-imported batches.
func ServeExecutionArtifact(w http.ResponseWriter, r *http.Request, source, id, artifact, owner string) {
	base, name, _ := strings.Cut(source, "/")
	worker := WorkerSnapshot(path.Base(name))
	if (base != "output" && base != "results") || !fs.ValidPath(name) || (path.Base(name) != "report.json" && !(worker && artifact == "report.html")) || !fs.ValidPath(artifact) {
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	dir := path.Dir(name)
	for p := name; p != "."; p = path.Dir(p) {
		st, e := root.Lstat(p)
		if e != nil || st.Mode()&os.ModeSymlink != 0 || (p == name && !st.Mode().IsRegular()) {
			http.NotFound(w, r)
			return
		}
	}
	if worker {
		// A saved worker snapshot has no local attachments or trusted HTML.
		f, e := root.Open(name)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		var raw Report
		if json.NewDecoder(f).Decode(&raw) != nil || !matchesOwner(raw, id, owner) {
			http.NotFound(w, r)
			return
		}
		raw.NormalizeLegacyType()
		data, e := RenderHTML(raw)
		if e != nil {
			http.Error(w, "cannot render report", 500)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, artifact, time.Time{}, bytes.NewReader(data))
		return
	}
	if artifact != "report.html" {
		f, e := root.Open(name)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		var meta Report
		if json.NewDecoder(f).Decode(&meta) != nil || !matchesOwner(meta, id, owner) {
			http.NotFound(w, r)
			return
		}
	}
	site := reportSite{owner: owner, root: root, runs: map[string]string{dir: id}}
	req := r.Clone(r.Context())
	req.URL.Path = "/" + path.Join(dir, artifact)
	site.serveArtifacts(w, req)
}
