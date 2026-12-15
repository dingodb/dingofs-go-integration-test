package configfile

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

const MaxConsoleTail = 8 << 10

var privateLine = regexp.MustCompile(`(?i)password|passwd|secret|token|credential|cookie|authorization|api[_-]?key|access[_-]?key|private[_-]?key|bearer|://|-----BEGIN|signature=|ssh[_-]?key`)

func ConsoleTail(config, logDir string) (string, string) {
	base := filepath.Dir(config)
	if !filepath.IsAbs(base) || filepath.Base(config) != "client.conf" || logDir != filepath.Join(base, "log") {
		return "", "未确认本地日志目录"
	}
	// Resolve each component relative to a pinned directory. os.Root can
	// resolve an in-tree symlink even with O_NOFOLLOW on its OpenFile call.
	const flags = syscall.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_CLOEXEC | syscall.O_NONBLOCK
	dir, err := syscall.Open("/", flags|syscall.O_DIRECTORY, 0)
	if err != nil {
		return "", "工作目录不可用"
	}
	for _, part := range strings.Split(strings.TrimPrefix(logDir, "/"), "/") {
		next, e := syscall.Openat(dir, part, flags|syscall.O_DIRECTORY, 0)
		syscall.Close(dir)
		if e != nil {
			return "", "未确认本地日志目录"
		}
		dir = next
	}
	fd, err := syscall.Openat(dir, "console.log", flags, 0)
	syscall.Close(dir)
	if err != nil {
		return "", "控制台日志不可用"
	}
	f := os.NewFile(uintptr(fd), "console.log")
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Sys().(*syscall.Stat_t).Nlink != 1 || int(st.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return "", "未确认普通日志文件"
	}
	start := max(int64(0), st.Size()-MaxConsoleTail)
	data := make([]byte, st.Size()-start)
	n, err := f.ReadAt(data, start)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", "日志读取失败"
	}
	data = data[:n]
	if start > 0 {
		_, tail, found := bytes.Cut(data, []byte("\n"))
		if !found {
			return "", "末行超过采集上限"
		}
		data = tail
	}
	return RedactConsole(data)
}

// RedactConsole is applied at both ends of a remote collection.
func RedactConsole(data []byte) (string, string) {
	if len(data) > MaxConsoleTail {
		return "", "日志片段超过上限"
	}
	if bytes.Contains(data, []byte("-----BEGIN")) || bytes.Contains(data, []byte("-----END")) {
		return "", "检测到密钥或证书边界，略过日志"
	}
	lines := strings.Split(strings.ToValidUTF8(string(data), "�"), "\n")
	lines = lines[max(0, len(lines)-40):]
	for i, line := range lines {
		if privateLine.MatchString(line) {
			lines[i] = "[已隐藏敏感行]"
		}
	}
	return strings.Join(lines, "\n"), "console.log 末尾，最多 8 KiB / 40 行"
}
