package executor

import (
	"bytes"
	"context"
	"dingofs-test/internal/configfile"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"sort"
	"syscall"
	"time"
)

const configFileFrameLimit = 2 << 20

type configFileRequest struct {
	SHA256  string `json:"sha256,omitempty"`
	Version int    `json:"version"`
	Action  string `json:"action"`
	Path    string `json:"path"`
}
type configFileResponse struct {
	Version  int                  `json:"version"`
	Action   string               `json:"action"`
	Error    *string              `json:"error"`
	Data     *[]byte              `json:"data,omitempty"`
	Snapshot *configfile.Snapshot `json:"snapshot,omitempty"`
}

// RemoteConsoleTail requests only the console of the generated configuration
// from the live session. No report-supplied log path crosses the wire.
func RemoteConsoleTail(ctx context.Context, endpoint RemoteEndpoint, s configfile.Snapshot) (string, string) {
	const unavailable = "远端控制台不可用，仅记录日志目录"
	if endpoint.Host == "" || s.Kind != "generated_config" || len(s.SHA256) != 64 || filepath.Base(s.Path) != "client.conf" || s.Flags["log_dir"] != filepath.Join(filepath.Dir(s.Path), "log") {
		return "", unavailable
	}
	cmd, err := RemoteCommand(ctx, endpoint, "--internal-config-file")
	if err != nil {
		return "", unavailable
	}
	r, err := configFileCommand(ctx, cmd, configFileRequest{Version: 1, Action: "console", Path: s.Path, SHA256: s.SHA256})
	if err != nil {
		return "", unavailable
	}
	text, note := configfile.RedactConsole(*r.Data)
	return text, "远端 " + note
}

// ReadConfigFile retrieves bounded configuration bytes without logging contents.
func ReadConfigFile(ctx context.Context, localHelper string, endpoint RemoteEndpoint, path string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if endpoint.Host == "" {
		return configfile.Read(path)
	}
	r, err := requestConfigFile(ctx, endpoint, "read", path)
	if err != nil {
		return nil, err
	}
	return *r.Data, nil
}

// InspectConfigFile returns only the redacted configuration evidence.
func InspectConfigFile(ctx context.Context, localHelper string, endpoint RemoteEndpoint, path string) (configfile.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return configfile.Snapshot{}, err
	}
	if endpoint.Host == "" {
		return configfile.Inspect(path)
	}
	r, err := requestConfigFile(ctx, endpoint, "inspect", path)
	if err != nil {
		return configfile.Snapshot{}, err
	}
	return *r.Snapshot, nil
}
func requestConfigFile(ctx context.Context, endpoint RemoteEndpoint, action, path string) (configFileResponse, error) {
	cmd, err := RemoteCommand(ctx, endpoint, "--internal-config-file")
	if err != nil {
		return configFileResponse{}, err
	}
	return configFileCommand(ctx, cmd, configFileRequest{Version: 1, Action: action, Path: path})
}
func decodeConfigFile(in io.Reader, v any) error {
	b, err := io.ReadAll(io.LimitReader(in, configFileFrameLimit+1))
	if err != nil || len(b) > configFileFrameLimit {
		return fmt.Errorf("invalid config file frame")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return fmt.Errorf("invalid config file JSON")
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("trailing config file JSON")
	}
	return nil
}

// ServeConfigFile serves exactly one bounded, read-only request.
func ServeConfigFile(in io.Reader, out io.Writer) error {
	var q configFileRequest
	if err := decodeConfigFile(in, &q); err != nil {
		return err
	}
	if q.Version != 1 || q.Path == "" || (q.Action != "read" && q.Action != "inspect" && q.Action != "console") || (q.Action != "console" && q.SHA256 != "") {
		return fmt.Errorf("invalid config file request")
	}
	message := ""
	r := configFileResponse{Version: 1, Action: q.Action, Error: &message}
	var err error
	if q.Action == "console" {
		if len(q.SHA256) != 64 || !filepath.IsAbs(q.Path) || filepath.Clean(q.Path) != q.Path || filepath.Base(q.Path) != "client.conf" {
			return fmt.Errorf("invalid console request")
		}
		s, e := configfile.Inspect(q.Path)
		if e != nil || s.SHA256 != q.SHA256 {
			return fmt.Errorf("unverified launch configuration")
		}
		text, _ := configfile.ConsoleTail(q.Path, s.Flags["log_dir"])
		if text == "" {
			return fmt.Errorf("console unavailable")
		}
		data := []byte(text)
		r.Data = &data
	} else if q.Action == "read" {
		var b []byte
		b, err = configfile.Read(q.Path)
		if b == nil {
			b = []byte{}
		}
		if err == nil {
			r.Data = &b
		}
	} else {
		var s configfile.Snapshot
		s, err = configfile.Inspect(q.Path)
		if err == nil {
			r.Snapshot = &s
		}
	}
	if err != nil {
		message = "configuration read or inspection failed"
	}
	b, err := json.Marshal(r)
	if err != nil || len(b) > configFileFrameLimit {
		return fmt.Errorf("config file response exceeds limit")
	}
	_, err = out.Write(append(b, '\n'))
	return err
}

type configFileCapture struct {
	b     []byte
	over  bool
	limit int
}

func (w *configFileCapture) Write(b []byte) (int, error) {
	n := len(b)
	room := w.limit - len(w.b)
	if len(b) > room {
		w.over = true
		b = b[:room]
	}
	w.b = append(w.b, b...)
	return n, nil
}
func configFileCommand(ctx context.Context, cmd *exec.Cmd, q configFileRequest) (configFileResponse, error) {
	var r configFileResponse
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return r, err
	}
	b, _ := json.Marshal(q)
	cmd.Stdin = bytes.NewReader(b)
	stdout := &configFileCapture{limit: configFileFrameLimit}
	stderr := &configFileCapture{limit: 65536}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second
	if err := cmd.Start(); err != nil {
		return r, fmt.Errorf("config file transport start failed")
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
		return r, ctx.Err()
	}
	// Also retire descendants that inherited transport descriptors.
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if err != nil {
		return r, fmt.Errorf("config file transport failed")
	}
	if stdout.over || stderr.over {
		return r, fmt.Errorf("config file transport output exceeds limit")
	}
	if err := decodeConfigFile(bytes.NewReader(stdout.b), &r); err != nil {
		return configFileResponse{}, err
	}
	if r.Version != 1 || r.Action != q.Action || r.Error == nil {
		return configFileResponse{}, fmt.Errorf("invalid config file response")
	}
	if *r.Error != "" {
		return configFileResponse{}, errors.New("remote configuration read or inspection failed")
	}
	if q.Action == "console" {
		if r.Data == nil || r.Snapshot != nil || len(*r.Data) > configfile.MaxConsoleTail {
			return configFileResponse{}, fmt.Errorf("invalid console response")
		}
	} else if q.Action == "read" {
		if r.Data == nil || r.Snapshot != nil || len(*r.Data) > configfile.MaxSize {
			return configFileResponse{}, fmt.Errorf("invalid config file data")
		}
	} else if q.Action == "inspect" {
		if r.Snapshot == nil || r.Data != nil {
			return configFileResponse{}, fmt.Errorf("missing config file snapshot")
		}
		s := r.Snapshot
		digest, e := hex.DecodeString(s.SHA256)
		if e != nil || len(digest) != 32 || s.Path != q.Path || s.Size < 0 || s.Size > configfile.MaxSize || s.CapturedAt.IsZero() || s.Kind != "file_snapshot" || s.Flags == nil {
			return configFileResponse{}, fmt.Errorf("invalid config file snapshot")
		}
		// Reapply the local allowlist: remote helper versions are not trusted
		// to know which configuration values may safely enter evidence.
		s.Flags = configfile.Redact(s.Flags)
		keys := make(map[string]string, len(s.Flags))
		for key := range s.Flags {
			keys[key] = ""
		}
		s.RedactedKeys = nil
		for key, value := range configfile.Redact(keys) {
			if value == "[REDACTED]" {
				s.RedactedKeys = append(s.RedactedKeys, key)
			}
		}
		sort.Strings(s.RedactedKeys)
	} else {
		return configFileResponse{}, fmt.Errorf("invalid config file action")
	}
	return r, nil
}
