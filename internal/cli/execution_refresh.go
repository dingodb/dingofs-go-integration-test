package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"dingofs-test/internal/report"
)

// Called under the catalog lock on an explicit refresh. A missing controller
// lock alone is insufficient: require its own unfinished, single-run snapshot.
func refreshExecutionIndex() error {
	paths, err := filepath.Glob(activityRoot + "/*.json")
	if err != nil {
		return err
	}
	if len(paths) > 0 {
		rows, err := executionList()
		if err != nil {
			return err
		}
		known := map[string]bool{}
		for _, s := range rows {
			known[s.ID] = true
			for _, id := range s.Runs {
				known[id] = true
			}
		}
		for _, path := range paths {
			id := strings.TrimSuffix(filepath.Base(path), ".json")
			if !known[id] && clientRunID.MatchString(id) && archivedPathAllowed(path) {
				if err := recoverInterruptedRun(path, id); err != nil {
					return err
				}
			}
		}
	}
	return writeExecutionIndex()
}

func recoverInterruptedRun(path, id string) error {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return nil
	}
	if err != nil {
		return err
	}
	var marker executionSummary
	if readRecord(path, &marker) != nil || marker.ID != id || marker.Kind != "suite" || marker.UID != os.Geteuid() || marker.Started.IsZero() || !marker.Finished.IsZero() {
		return nil
	}
	raw := filepath.Join("output/runs", id, "report.json")
	var r report.Report
	if !archivedPathAllowed(raw) || readRecord(raw, &r) != nil || r.RunID != id || r.ExecutionID != id || r.StartedAt.IsZero() || !r.FinishedAt.IsZero() || r.Batches > 1 {
		return nil
	}
	x := executionRecord{executionSummary: freshSummary(id, marker.Kind, marker.Started)}
	x.Name, x.Type, x.Scope, x.Imported = marker.Name, marker.Type, marker.Scope, true
	if x.Scope == "" && r.SelectionScope == "run-file" {
		x.Scope = "run"
	}
	x.add(r, raw)
	x.problem("控制进程已退出，原始批次没有结束记录。保留中断时快照，未确认资源回收。")
	x.Resources = "UNCONFIRMED"
	x.conclude(3)
	if err := x.write(); err != nil {
		return err
	}
	locked, err := f.Stat()
	if err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if os.SameFile(locked, current) {
		return os.Remove(path)
	}
	return nil
}

// Retire only old generated redirects once their canonical replacement exists.
func retireLatestAliases(names map[string]string, written map[string]bool) error {
	for _, alias := range []string{"16-tikv", "cluster16", "40-dingostore", "cluster40", "40-dingofs"} {
		key := names[canonicalTargetID(alias)]
		if key == alias || !written[key] || written[alias] {
			continue
		}
		path := filepath.Join("output/latest", alias+".html")
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > 65536 {
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(b), `id="next" href="./../executions/`) && strings.Contains(string(b), `location.replace(document.getElementById("next").href)`) {
			if err = os.Remove(path); err != nil {
				return err
			}
		}
	}
	return nil
}
