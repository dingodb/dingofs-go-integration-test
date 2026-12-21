package cli

import (
	"bytes"
	"io/fs"
	"net/http"
	"strings"

	"dingofs-test/internal/report"
)

func serveTeamPage(w http.ResponseWriter, r *http.Request, next http.Handler) {
	p := strings.TrimPrefix(r.URL.Path, "/view/")
	if p == "latest.json" {
		serveLatestSummary(w)
		return
	}
	if p == "catalog.json" {
		serveCatalog(w)
		return
	}
	if p == "history" || p == "executions" || p == "executions/" || p == "executions/index.html" {
		http.Redirect(w, r, "/view/#executions", 302)
		return
	}
	kind, id, _ := strings.Cut(p, "/")
	artifact, owner := "", ""
	if kind == "evidence" {
		kind = "runs"
		id, artifact, _ = strings.Cut(id, "/")
		if batch, file, ok := strings.Cut(artifact, "/"); ok && clientRunID.MatchString(batch) {
			owner, id, artifact = id, batch, file
		}
		if !fs.ValidPath(artifact) || strings.Contains(artifact, "\\") {
			http.NotFound(w, r)
			return
		}
	}
	if kind != "latest" && kind != "executions" && kind != "runs" || kind == "runs" && strings.Contains(id, "/") {
		http.StripPrefix("/view", next).ServeHTTP(w, r)
		return
	}
	var buf bytes.Buffer
	page := strings.Replace(executionPage, "../../index.html", "/view/executions", 1)
	page = strings.Replace(page, "</style><main>", `</style>{{portalRail}}<main>`, 1)
	var execID, run, target string
	switch kind {
	case "latest":
		target = id
	case "runs":
		run = id
	case "executions":
		execID = id
	}
	if kind == "runs" && run == "" {
		http.NotFound(w, r)
		return
	}
	x, err := webExecution(execID, run, target, owner)
	if err != nil {
		if strings.Contains(err.Error(), "不唯一") {
			http.Error(w, "编号前缀不唯一，请使用完整编号", 409)
			return
		}
		http.NotFound(w, r)
		return
	}
	if kind == "latest" {
		http.Redirect(w, r, "/view/executions/"+x.ID, 302)
		return
	}
	links := map[string]string{}
	for _, b := range x.Batches {
		if run != "" && !strings.HasPrefix(b.ID, run) {
			continue
		}
		evidence := resolveBatch(x.ID, b)
		if run != "" {
			if evidence.url == "" {
				http.NotFound(w, r)
				return
			}
			if artifact == "" {
				http.Redirect(w, r, evidence.url, 302)
				return
			}
			// Imported plans may aggregate runs from different controllers.
			ownerID := x.ID
			if x.Imported {
				ownerID = ""
			}
			report.ServeExecutionArtifact(w, r, evidence.source, b.ID, artifact, ownerID)
			return
		}
		links[b.Source] = evidence.url
	}
	if run != "" {
		http.NotFound(w, r)
		return
	}
	t := makeExecutionTemplate(func(_, path string) string { return links[path] }, page, true)
	if err = t.ExecuteTemplate(&buf, "report", x); err != nil {
		http.Error(w, "页面生成失败", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}
