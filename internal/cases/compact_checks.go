package cases

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// OperationCheck names the call that must succeed before this reusable step
// can proceed. Its return code is checked by operation(), outside the ledger.
func (s StepDefinition) OperationCheck() string {
	switch s.Operation {
	case "写入文件", "覆盖写入", "写入并观察基线", "写入并读回截断前文件", "准备定位写文件":
		return "写入成功"
	case "删除文件", "删除并确认", "删除并确认读端不可见":
		return "删除成功"
	case "追加并观察结果":
		return "追加成功"
	default:
		return ""
	}
}

// Each short name is tied to an existing check key. Per-version labels take
// precedence, since establishing v1 and observing v2 have different clocks.
var checkNames = map[string]string{
	"write-complete":            "写入长度正确",
	"length":                    "读取长度正确",
	"content":                   "完整内容一致",
	"deleted":                   "原路径不存在",
	"reader-converged/v1":       "观察窗口内可见",
	"reader-converged/v2":       "覆盖写观察窗口结束后读取",
	"reader-length":             "读取长度正确",
	"reader-content/v1":         "完整内容一致",
	"reader-content/v2":         "完整内容与v2一致",
	"reader-delete-converged":   "删除观察窗口结束后检查",
	"reader-deleted":            "原路径不存在",
	"baseline/write-complete":   "写入长度正确",
	"baseline/converged":        "观察窗口内可见",
	"baseline/size":             "文件大小正确",
	"baseline/length":           "读取长度正确",
	"baseline/content":          "完整内容一致",
	"append/write-complete":     "追加长度正确",
	"append/converged":          "追加观察窗口结束后检查",
	"append/size":               "文件大小等于追加前后两段长度之和",
	"append/length":             "读取长度正确",
	"append/prefix":             "原有内容不变",
	"append/suffix":             "追加内容正确",
	"append/content":            "完整内容一致",
	"cleanup/remove-complete":   "删除成功",
	"cleanup/converged":         "删除观察窗口结束后检查",
	"cleanup/absent":            "查询属性和读取文件均返回ENOENT",
	"reader-baseline-converged": "观察窗口内可见",
	"reader-baseline-length":    "读取长度正确",
	"reader-baseline-content":   "完整内容一致",
	"truncate-complete":         "截断成功",
	"reader-truncate-converged": "截断观察窗口结束后检查",
	"reader-truncated-size":     "文件大小等于截断目标长度",
	"reader-truncated-length":   "读取长度正确",
	"reader-truncated-content":  "完整内容等于原文件保留的前缀",
	"initial-size":              "初始写入长度为32KiB",
	"write-count":               "两端共8次定位写均写满4KiB",
	"final-digest":              "整文件长度与SHA-256正确",
	"reader-converged":          "所有写入返回后立即检查",
	"block-content":             "8个区段内容逐字节一致",
	"source-inode":              "源文件inode非零",
	"mutation-complete":         "变更成功",
	"inode-preserved":           "inode保持不变",
	"xattr-preserved":           "指定扩展属性值不变",
	"size-truncated":            "文件大小为3字节",
	"publish-bytes":             "操作返回字节数正确",
	"writer-size":               "写端文件大小正确",
	"first-open":                "按判定契约首次打开",
	"metadata":                  "读端文件大小和修改时间与写端一致",
	"eof":                       "文件末尾再读1字节返回0字节",
	"read":                      "摘要读取成功",
	"stable":                    "同一轮检查全部通过",
}

func (s StepDefinition) checkName(key string) string {
	if name, ok := checkNames[key]; ok {
		return name
	}
	base, ok := strings.CutSuffix(key, "/v"+strconv.Itoa(s.Generation))
	if !ok {
		return ""
	}
	// Close-to-open publication checks a digest. Simple reads compare bytes.
	if base == "content" && s.Operation != "读回校验" {
		return checkNames["final-digest"]
	}
	return checkNames[base]
}

// Resolve the source declarations against the full action contract before
// adding per-invocation suffixes. A draft cannot drop, invent or rename a
// required check by changing the YAML.
func validateCompactChecks(index int, raw, action StepDefinition) error {
	expected := make([]string, 0, len(action.Checks)+1)
	if call := action.OperationCheck(); call != "" {
		expected = append(expected, call)
	}
	for _, key := range action.Checks {
		name := action.checkName(key)
		if name == "" {
			return fmt.Errorf("step %d (%s): no compact check for %q", index, action.ID, key)
		}
		expected = append(expected, name)
	}
	if len(raw.Expectations) > 0 {
		return fmt.Errorf("step %d (%s): 简写 checks 只能使用检查名称，不支持 id/expect 对象", index, action.ID)
	}
	if len(expected) == 0 || !slices.EqualFunc(raw.Checks, expected, func(got, want string) bool {
		return got == want || legacyWindowLabels[got] == want
	}) {
		return fmt.Errorf("step %d (%s) %s: 请按顺序声明 checks: [%s]，实际为 [%s]", index, action.ID, action.Operation, strings.Join(expected, ", "), strings.Join(raw.Checks, ", "))
	}
	return nil
}

// Older compact YAML used the default duration in the label. It has
// never been an independent source for the execution window.
var legacyWindowLabels = map[string]string{
	"关闭成功后立即首次打开":  "按判定契约首次打开",
	"10秒内可见":       "观察窗口内可见",
	"覆盖写完成满10秒后读取": "覆盖写观察窗口结束后读取",
	"删除完成满10秒后检查":  "删除观察窗口结束后检查",
	"追加完成满10秒后检查":  "追加观察窗口结束后检查",
	"截断完成满10秒后检查":  "截断观察窗口结束后检查",
}
