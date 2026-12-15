package report

import (
	"encoding/json"
	"fmt"
	"mime"
	"strings"
)

// Notifications are drafts. Delivery credentials never enter the runner,
// its reports, or the report rendering process.
func (h History) dailyDraft() (title, notice, markdown string) {
	today := h.ByDay[len(h.ByDay)-1]
	title = "DingoFS 回归日报 · " + today.Day + " UTC"
	var body strings.Builder
	fmt.Fprintf(&body, "%s\n\n整套执行 %d 次，通过 %d 次，验证失败 %d 次，其他未通过 %d 次。\n", title, today.Runs, today.Passed, today.Failed, today.Other)
	var added, ongoing, fixed, compared int
	var known, unmatched, unresolved, diagnostics int
	for _, r := range h.Runs {
		if r.series == "" || r.At.After(h.GeneratedAt) || r.At.UTC().Format("2006-01-02") != today.Day {
			continue
		}
		added += len(r.New)
		ongoing += len(r.Persistent)
		fixed += len(r.Recovered)
		compared += r.Compared
		if r.portal != nil {
			q := r.portal.S.Scenarios
			known += q.KnownFailures
			unmatched += q.NewFailures
			unresolved += q.Unresolved
			diagnostics += q.Observations
		}
	}
	fmt.Fprintf(&body, "按相邻运行累计，可比 %d 项，新增失败 %d 项，持续失败 %d 项，恢复 %d 项。\n", compared, added, ongoing, fixed)
	fmt.Fprintf(&body, "按整套执行逐次累计，断言场景失败 %d 次（已知问题 %d 次，未匹配规则 %d 次），未获判定 %d 次，另有诊断场景 %d 次。\n", known+unmatched, known, unmatched, unresolved, diagnostics)
	// Keep the notification independent of paths, logs, addresses and source fields.
	notice = body.String()
	for _, r := range h.Runs {
		if r.series == "" || r.At.After(h.GeneratedAt) || r.At.UTC().Format("2006-01-02") != today.Day {
			continue
		}
		fmt.Fprintf(&body, "\n- %s · %s · %s · %s · %s\n", md(r.Environment), md(r.Suite), md(r.Revision), md(r.Verdict), md(r.RunName+" "+r.ID))
	}
	return title, notice, body.String()
}

func (h History) writeDaily(dir string) error {
	title, notice, markdown := h.dailyDraft()
	if err := AtomicWrite(dir, "daily.md", []byte(markdown)); err != nil {
		return err
	}
	email := "Subject: " + mime.BEncoding.Encode("UTF-8", title) + "\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n" + strings.ReplaceAll(notice, "\n", "\r\n")
	if err := AtomicWrite(dir, "daily.eml", []byte(email)); err != nil {
		return err
	}
	b, err := json.Marshal(map[string]any{"msgtype": "text", "text": map[string]string{"content": notice}})
	if err != nil {
		return err
	}
	return AtomicWrite(dir, "wecom.json", b)
}
