// Package filesystem manages explicitly requested test filesystems.
package filesystem

import (
	"context"
	"dingofs-test/internal/executor"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

type S3 struct {
	Endpoint  string `yaml:"endpoint" json:"endpoint"`
	Bucket    string `yaml:"bucket" json:"bucket"`
	AccessKey string `yaml:"access_key" json:"-"`
	SecretKey string `yaml:"secret_key" json:"-"`
}

func (s S3) MarshalJSON() ([]byte, error) {
	type safeS3 struct {
		Endpoint  string `json:"endpoint"`
		Bucket    string `json:"bucket"`
		AccessKey string `json:"access_key"`
		SecretKey string `json:"secret_key"`
	}
	return json.Marshal(safeS3{Endpoint: s.Endpoint, Bucket: s.Bucket, AccessKey: "<redacted>", SecretKey: "<redacted>"})
}

type Spec struct {
	QueryEndpoint executor.RemoteEndpoint `json:"-" yaml:"-"`
	// Nil preserves the installed dingo CLI default. Existing volumes are never modified.
	EnableUIDGIDMap *bool  `yaml:"enable_uid_gid_map" json:"enable_uid_gid_map,omitempty"`
	WaitForMDS      bool   `yaml:"-" json:"-"`
	Mode            string `yaml:"mode" json:"mode"`
	Name            string `yaml:"name" json:"name,omitempty"`
	NamePrefix      string `yaml:"name_prefix" json:"name_prefix,omitempty"`
	DingoBinary     string `yaml:"-" json:"dingo_binary"`
	Timeout         string `yaml:"timeout" json:"timeout,omitempty"`
	S3              *S3    `yaml:"s3" json:"s3,omitempty"`
}

var safeName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,127}$`)

func (s Spec) duration() time.Duration {
	if s.Timeout == "" {
		return time.Minute
	}
	d, _ := time.ParseDuration(s.Timeout)
	return d
}
func (s Spec) Validate(name string) error {
	if s.Mode != "existing" && s.Mode != "create" {
		return fmt.Errorf("filesystem lifecycle mode must be existing or create")
	}
	if !filepath.IsAbs(s.DingoBinary) {
		return fmt.Errorf("filesystem lifecycle requires absolute environment.dingo_binary")
	}
	if s.duration() <= 0 || s.duration() > 10*time.Minute {
		return fmt.Errorf("filesystem timeout must be positive and at most 10m")
	}
	if s.Mode == "create" {
		if name != "" || s.Name != "" {
			return fmt.Errorf("create uses filesystem.name_prefix and forbids filesystem.name")
		}
		if len(s.NamePrefix) > 80 || !safeName.MatchString(s.NamePrefix) || s.S3 == nil || s.S3.Endpoint == "" || s.S3.Bucket == "" || s.S3.AccessKey == "" || s.S3.SecretKey == "" {
			return fmt.Errorf("create requires safe name_prefix (at most 80 characters), S3 endpoint, bucket, access_key and secret_key")
		}
	} else {
		if name != s.Name || !safeName.MatchString(s.Name) {
			return fmt.Errorf("existing filesystem requires filesystem.name")
		}
		if s.NamePrefix != "" || s.S3 != nil || s.EnableUIDGIDMap != nil {
			return fmt.Errorf("existing filesystem must not include name_prefix or creation settings")
		}
	}
	return nil
}

type Evidence struct {
	RequestedUIDGIDMap *bool         `json:"requested_uid_gid_map,omitempty"`
	Readiness          *MDSReadiness `json:"mds_readiness,omitempty"`
	Name               string        `json:"name"`
	MDS                string        `json:"mds"`
	Mode               string        `json:"mode"`
	SessionID          string        `json:"session_id"`
	Owned              bool          `json:"owned"`
	Status             string        `json:"status"`
	Error              string        `json:"error,omitempty"`
}
type commandFunc func(context.Context, string, []string, string) (string, error)
type Session struct {
	Evidence Evidence
	spec     Spec
	journal  string
	command  commandFunc
}

func (s *Session) save() error {
	b, err := json.MarshalIndent(s.Evidence, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.journal + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(b)
	syncErr := f.Sync()
	closeErr := f.Close()
	if err = errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	if err = os.Rename(tmp, s.journal); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(s.journal))
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

// No raw command errors/output are persisted: creation output can contain S3 credentials.
func (s *Session) call(ctx context.Context, action string, extra ...string) (string, error) {
	bounded, cancel := context.WithTimeout(ctx, s.spec.duration())
	defer cancel()
	args := append([]string{"fs", action}, extra...)
	args = append(args, "--mdsaddr", s.Evidence.MDS, "--format", "json")
	var raw string
	var err error
	if action == "list" {
		raw, err = s.query(bounded, args)
	} else {
		raw, err = s.command(bounded, s.spec.DingoBinary, args, "")
	}
	if err != nil {
		if bounded.Err() != nil {
			return "", fmt.Errorf("filesystem %s %s: %w", s.Evidence.Name, action, bounded.Err())
		}
		return "", fmt.Errorf("filesystem %s %s command failed", s.Evidence.Name, action)
	}
	return raw, nil
}

// names accepts JSON arrays or recognized list envelopes, never treats unknown JSON as empty.
func names(raw string) (map[string]bool, error) {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("invalid filesystem list JSON")
	}
	found := map[string]bool{}
	var visit func(any) error
	visit = func(v any) error {
		switch x := v.(type) {
		case []any:
			for _, item := range x {
				if err := visit(item); err != nil {
					return err
				}
			}
			return nil
		case map[string]any:
			for _, key := range []string{"errcode", "code"} {
				if value, ok := x[key]; ok && value != float64(0) {
					return fmt.Errorf("filesystem list reported an error")
				}
			}
			if value, ok := x["error"]; ok && value != nil && value != "" {
				status, structured := value.(map[string]any)
				if !structured || status["code"] != float64(0) {
					return fmt.Errorf("filesystem list reported an error")
				}
			}
			for _, key := range []string{"fs_name", "fsname", "fsName"} {
				if value, ok := x[key].(string); ok && value != "" {
					found[value] = true
					return nil
				}
			}
			for _, key := range []string{"data", "fs_info", "fs_infos", "fsInfos", "filesystems", "result"} {
				if value, ok := x[key]; ok {
					return visit(value)
				}
			}
		}
		return fmt.Errorf("unsupported filesystem list JSON shape")
	}
	return found, visit(v)
}
func (s *Session) exists(ctx context.Context) (bool, error) {
	raw, err := s.call(ctx, "list")
	if err != nil {
		return false, err
	}
	n, err := names(raw)
	return n[s.Evidence.Name], err
}
func (s Spec) credentials() (string, string, error) {
	if s.Mode != "create" {
		return "", "", nil
	}
	return s.S3.AccessKey, s.S3.SecretKey, nil
}

// Plan performs no mutation. Create mode checks query access and credential availability.
func Plan(ctx context.Context, s Spec, name, mds string) error {
	if err := s.Validate(name); err != nil {
		return err
	}
	if _, _, err := s.credentials(); err != nil {
		return err
	}
	target := name
	if s.Mode == "create" {
		target = s.NamePrefix
	}
	session := &Session{spec: s, Evidence: Evidence{Name: target, MDS: mds}, command: executor.Command}
	exists, err := session.exists(ctx)
	if err != nil {
		return err
	}
	if s.Mode == "existing" && !exists {
		return fmt.Errorf("filesystem %q not found on %s", name, mds)
	}
	if s.WaitForMDS {
		_, err = session.onlineMDS(ctx)
		return err
	}
	return nil
}
func Prepare(ctx context.Context, s Spec, name, mds, sessionID, output string) (*Session, error) {
	return prepare(ctx, s, name, mds, sessionID, output, executor.Command)
}
func prepare(ctx context.Context, s Spec, name, mds, sessionID, output string, command commandFunc) (*Session, error) {
	if err := s.Validate(name); err != nil {
		return nil, err
	}
	if !safeName.MatchString(sessionID) {
		return nil, fmt.Errorf("invalid filesystem session ID")
	}
	ak, sk, err := s.credentials()
	if err != nil {
		return nil, err
	}
	if s.Mode == "create" {
		name = s.NamePrefix + "-" + sessionID
	}
	if !safeName.MatchString(name) {
		return nil, fmt.Errorf("generated filesystem name too long")
	}
	fs := &Session{spec: s, command: command, journal: filepath.Join(output, "filesystem-"+sessionID+".json"), Evidence: Evidence{RequestedUIDGIDMap: s.EnableUIDGIDMap, Name: name, MDS: mds, Mode: s.Mode, SessionID: sessionID, Status: "checking"}}
	fail := func(err error) (*Session, error) {
		fs.Evidence.Error = err.Error()
		fs.Evidence.Status = "retained-uncertain"
		return fs, errors.Join(err, fs.save())
	}
	if err = fs.save(); err != nil {
		return nil, err
	}
	exists, err := fs.exists(ctx)
	if err != nil {
		return fail(err)
	}
	if s.Mode == "existing" {
		if !exists {
			return fail(fmt.Errorf("filesystem %q not found on %s", name, mds))
		}
		fs.Evidence.Status = "existing-verified"
		return fs, fs.save()
	}
	if exists {
		return fail(fmt.Errorf("generated filesystem %q already exists; refusing adoption", name))
	}
	fs.Evidence.Status = "create-intent"
	if err = fs.save(); err != nil {
		return fs, err
	}
	args := []string{name, "--storagetype", "s3", "--s3.ak", ak, "--s3.sk", sk, "--s3.endpoint", s.S3.Endpoint, "--s3.bucketname", s.S3.Bucket}
	if s.EnableUIDGIDMap != nil {
		args = append(args, fmt.Sprintf("--enable-uidgid-map=%t", *s.EnableUIDGIDMap))
	}
	created, createErr := fs.call(ctx, "create", args...)
	if createErr != nil {
		return fail(createErr)
	}
	createdNames, parseErr := names(created)
	if parseErr != nil || !createdNames[name] {
		return fail(fmt.Errorf("filesystem creation response did not confirm requested name; retain for inspection"))
	}
	// Creation visibility can lag. Bound all polling by the policy timeout.
	wait, cancel := context.WithTimeout(ctx, s.duration())
	defer cancel()
	for {
		exists, err = fs.exists(wait)
		if err != nil {
			return fail(err)
		}
		if exists {
			break
		}
		select {
		case <-wait.Done():
			return fail(fmt.Errorf("created filesystem did not become visible: %w", wait.Err()))
		case <-time.After(200 * time.Millisecond):
		}
	}
	if s.WaitForMDS {
		if err := fs.waitForMDS(wait); err != nil {
			return fail(err)
		}
	}
	fs.Evidence.Owned = true
	fs.Evidence.Status = "created"
	return fs, fs.save()
}

// Close may delete only after the runner establishes success AND client cleanup.
func (s *Session) Close(ctx context.Context, success bool) error {
	if !s.Evidence.Owned || s.Evidence.Status == "deleted" {
		return nil
	}
	if !success {
		s.Evidence.Status = "retained"
		return s.save()
	}
	exists, err := s.exists(ctx)
	if err == nil && exists && s.Evidence.Readiness != nil {
		id, checkErr := s.queryID(ctx, s.Evidence.MDS, 0)
		if checkErr != nil || id != s.Evidence.Readiness.FSID {
			err = fmt.Errorf("cannot confirm original filesystem ID before delete")
		}
	}
	if err != nil {
		s.Evidence.Status = "retained-uncertain"
		s.Evidence.Error = err.Error()
		return errors.Join(err, s.save())
	}
	if !exists {
		s.Evidence.Status = "deleted"
		return s.save()
	}
	s.Evidence.Status = "delete-intent"
	if err = s.save(); err != nil {
		return err
	}
	raw, deleteErr := s.call(ctx, "delete", s.Evidence.Name, "--noconfirm")
	err = deleteErr
	if err == nil {
		err = deleteResponse(raw)
	}
	if err != nil {
		s.Evidence.Error = err.Error()
		s.Evidence.Status = "retained"
		return errors.Join(err, s.save())
	}
	exists, err = s.exists(ctx)
	if err == nil && exists {
		err = fmt.Errorf("filesystem %s still present after delete", s.Evidence.Name)
	}
	if err != nil {
		s.Evidence.Status = "retained"
		s.Evidence.Error = err.Error()
	} else {
		s.Evidence.Status = "deleted"
	}
	return errors.Join(err, s.save())
}

func deleteResponse(raw string) error {
	var response struct {
		Error *struct {
			Code *int `json:"code"`
		} `json:"error"`
	}
	if json.Unmarshal([]byte(raw), &response) != nil || response.Error == nil || response.Error.Code == nil {
		return fmt.Errorf("unrecognized filesystem delete response")
	}
	if *response.Error.Code != 0 {
		return fmt.Errorf("filesystem delete rejected by server (code %d)", *response.Error.Code)
	}
	return nil
}

func (s *Session) query(ctx context.Context, args []string) (string, error) {
	if s.spec.QueryEndpoint.Host != "" {
		return executor.DingoQuery(ctx, s.spec.QueryEndpoint, s.spec.DingoBinary, args)
	}
	return s.command(ctx, s.spec.DingoBinary, args, "")
}
