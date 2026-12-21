package filesystem

import (
	"context"
	"dingofs-test/internal/executor"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const twoMDS = `{"error":{"code":0},"result":{"mdses":[
	{"is_online":true,"location":{"host":"a","port":1}},
	{"is_online":true,"location":{"host":"b","port":2}},
	{"is_online":false,"location":{"host":"offline","port":3}}
]}}`
const queryFS = `{"error":{"code":0},"result":{"fs_info":{"fs_id":42,"fs_name":"dev-session","extra":{"secret":"private-key"}}}}`

func TestDevFilesystemReadinessAndReplacement(t *testing.T) {
	spec := Spec{WaitForMDS: true, Mode: "create", NamePrefix: "dev", DingoBinary: "/dingo", S3: &S3{Endpoint: "store", Bucket: "b", AccessKey: "user", SecretKey: "private-key"}}
	var created, replaced bool
	probes := map[string]int{}
	cmd := func(_ context.Context, _ string, args []string, _ string) (string, error) {
		switch args[1] {
		case "list":
			if !created {
				return "[]", nil
			}
			return `[{"fs_name":"dev-session"}]`, nil
		case "create":
			if created {
				t.Fatal("duplicate creation")
			}
			created = true
			return queryFS, nil
		case "status":
			return twoMDS, nil
		case "query":
			if args[2] == "--fsname" && args[3] == "dev-session" {
				if replaced {
					return strings.Replace(queryFS, "42", "43", 1), nil
				}
				return queryFS, nil
			}
			if args[2] != "--fsid" || args[3] != "42" {
				t.Fatal("expected lookup by ID")
			}
			ep := args[slices.Index(args, "--mdsaddr")+1]
			probes[ep]++
			if ep == "b:2" && probes[ep] == 1 {
				return `{"error":{"code":660000},"result":{"error":{"errcode":10003}}}`, nil
			}
			return queryFS, nil
		default:
			t.Fatalf("unexpected %s", args[1])
			return "", nil
		}
	}
	session, err := prepare(context.Background(), spec, "", "a:1", "session", t.TempDir(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	r := session.Evidence.Readiness
	if !session.Evidence.Owned || r == nil || r.FSID != 42 || r.Rounds != 2 || len(r.Pending) != 0 || !slices.Equal(r.Online, []string{"a:1", "b:2"}) || len(probes) != 2 || probes["a:1"] != 1 || probes["b:2"] != 2 {
		t.Fatalf("incorrect readiness %+v probes=%v", r, probes)
	}
	replaced = true
	if err = session.Close(context.Background(), true); err == nil || session.Evidence.Status != "retained-uncertain" {
		t.Fatalf("could have deleted another filesystem: %v", err)
	}
	raw, _ := json.Marshal(session.Evidence)
	if strings.Contains(string(raw), "private-key") {
		t.Fatal("private data in journal")
	}
}

func TestDevMDSReadinessTimeout(t *testing.T) {
	s := Session{Evidence: Evidence{MDS: "a:1", Name: "dev-session"}}
	s.command = func(_ context.Context, _ string, args []string, _ string) (string, error) {
		if args[1] == "status" {
			return twoMDS, nil
		}
		if slices.Contains(args, "b:2") {
			return "", errors.New("private-key")
		}
		return queryFS, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	err := s.waitForMDS(ctx)
	if !errors.Is(err, context.DeadlineExceeded) || !slices.Equal(s.Evidence.Readiness.Pending, []string{"b:2"}) || strings.Contains(err.Error(), "private-key") {
		t.Fatalf("expected bounded, redacted error: %v", err)
	}
}

func TestDevMDSInvalidResponses(t *testing.T) {
	s := Session{Evidence: Evidence{MDS: "a:1", Name: "dev-session"}}
	for _, raw := range []string{"invalid", "{}", `{"error":{"code":0},"result":{"mdses":[]}}`, `{"error":{"code":0},"result":{"mdses":[{"is_online":true}]}}`, strings.Replace(queryFS, "42", "41", 1), strings.Replace(queryFS, "dev-session", "other", 1), strings.Replace(queryFS, `"fs_id"`, `"is_deleted":true,"fs_id"`, 1)} {
		s.command = func(context.Context, string, []string, string) (string, error) { return raw, nil }
		if _, err := s.onlineMDS(context.Background()); err == nil {
			t.Error("invalid discovery accepted")
		}
		if _, err := s.queryID(context.Background(), "b:2", 42); err == nil {
			t.Error("invalid filesystem identity accepted")
		}
	}
}

func TestRemoteDingoReadiness(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
case "$*" in
 *"sunjj@10.220.32.40 /opt/dingo mds status --mdsaddr entry:6900 --format json --rpctimeout 2s --rpcretrytimes 1") printf '%s' "$RESULT" ;;
 *) exit 1;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("RESULT", twoMDS)
	got, err := QueryOnlineMDS(t.Context(), executor.RemoteEndpoint{Host: "sunjj@10.220.32.40"}, "/opt/dingo", "entry:6900")
	if err != nil || len(got) != 2 {
		t.Fatalf("remote MDS status: %v %v", got, err)
	}
}
