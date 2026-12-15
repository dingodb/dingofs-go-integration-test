package cases

import (
	"fmt"
	"slices"
)

var publicationActions = map[string][3]string{
	"shrink": {"写入基线并核验", "缩小文件后关闭并核验", "缩小文件后同步关闭并核验"},
	"extend": {"写入基线并核验", "扩展文件后关闭并核验", "扩展文件后同步关闭并核验"},
	"append": {"写入基线并核验", "追加数据后关闭并核验", "追加数据后同步关闭并核验"},
	"chunk":  {"写入基线并核验", "跨块定位写后关闭并核验", "跨块定位写后同步关闭并核验"},
}

func publicationKind(d CaseDefinition) string {
	if len(d.Steps) < 2 {
		return ""
	}
	for kind, actions := range publicationActions {
		if d.Steps[1].Operation == actions[1] {
			return kind
		}
	}
	return ""
}
func validatePublication(d CaseDefinition, kind string) error {
	if len(d.Steps) != 3 {
		return fmt.Errorf("publication requires three generations")
	}
	for i, op := range publicationActions[kind] {
		step := d.Steps[i]
		boundary := "close-returned"
		if i == 2 {
			boundary = "fsync-and-close-returned"
		}
		if step.Operation != op || step.Generation != i+1 || step.Actor != "" || step.Boundary != boundary {
			return fmt.Errorf("invalid publication step %q: expected %s at %s", step.ID, op, boundary)
		}
		var checks []string
		for _, key := range []string{"publish-bytes", "writer-size", "first-open", "content", "metadata", "eof", "read", "stable"} {
			checks = append(checks, fmt.Sprintf("%s/v%d", key, i+1))
		}
		if !slices.Equal(step.Checks, checks) {
			return fmt.Errorf("invalid publication checks at %q", step.ID)
		}
	}
	d.ID = "data.close_to_open_" + kind + "_visibility" // Apply the size constraints of the selected mutation.
	_, err := validateDataParameters(d)
	return err
}
