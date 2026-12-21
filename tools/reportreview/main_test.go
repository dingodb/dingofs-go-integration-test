package main

import (
	"maps"
	"strings"
	"testing"
)

func TestTrackingClosureRequiresReviewedPassingTask(t *testing.T) {
	const asOf = "2026-12-21"
	row := map[string]string{"编号": "A01", "复测RunID": strings.Repeat("a", 32), "复测任务序号": "3", "本次判定": "PASS"}
	if a, err := tracking(row, asOf); err != nil || a.Resolution != nil {
		t.Fatalf("unexpected resolution for pass alone: %v %v", a, err)
	}
	maps.Copy(row, map[string]string{"复核人": "QA", "复核日期": asOf, "修复依据": "issue-5", "覆盖凭证": "两种获胜次序"})
	if a, err := tracking(row, asOf); err != nil || a.Resolution == nil || a.Resolution.Run != a.Retest || a.Resolution.Task != 3 {
		t.Fatalf("lost review: %v %v", a, err)
	}
	for k, v := range map[string]string{"覆盖凭证": " ", "修复依据": "", "复核人": "", "复核日期": "2026-12-22", "本次判定": "FAIL", "复测任务序号": "0", "复测RunID": "x"} {
		next := maps.Clone(row)
		next[k] = v
		if _, err := tracking(next, asOf); err == nil {
			t.Errorf("accepted invalid field %s", k)
		}
	}
}
