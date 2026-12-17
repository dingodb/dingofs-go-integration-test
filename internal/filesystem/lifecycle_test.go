package filesystem

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestNamesRejectErrorsAndUnknownShapes(t *testing.T) {
	for _, raw := range []string{`{"error":"unavailable"}`, `{}`, `null`, `{"errcode":5,"data":[]}`, `{"data":[{"name":"not-a-filesystem"}]}`} {
		if _, err := names(raw); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	for _, raw := range []string{`[]`, `{"data":[]}`, `{"errcode":0,"data":[{"fs_name":"test"}]}`} {
		if _, err := names(raw); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLifecycleCreateAndCleanup(t *testing.T) {
	s := Spec{Mode: "create", NamePrefix: "test", DingoBinary: "/dingo", S3: &S3{Endpoint: "http://store", Bucket: "bucket", AccessKey: "secret-ak", SecretKey: "secret-sk"}}
	live := false
	var actions []string
	cmd := func(_ context.Context, _ string, args []string, _ string) (string, error) {
		actions = append(actions, args[1])
		switch args[1] {
		case "create":
			joined := strings.Join(args, " ")
			if strings.Contains(joined, "uidgid-map") {
				t.Fatal("unexpected mapping override")
			}
			if !strings.Contains(joined, "--s3.ak secret-ak") || !strings.Contains(joined, "--s3.sk secret-sk") {
				t.Fatalf("create command lost inline credentials: %v", args)
			}
			live = true
			return `{"fs_name":"test-session"}`, nil
		case "delete":
			live = false
			return `{"error":{"code":0}}`, nil
		}
		if live {
			return `[{"fs_name":"test-session"}]`, nil
		}
		return `[]`, nil
	}
	session, err := prepare(context.Background(), s, "", "mds:1", "session", t.TempDir(), cmd)
	if err != nil {
		t.Fatal(err)
	}
	if session.Evidence.Name != "test-session" || !session.Evidence.Owned {
		t.Fatal(session.Evidence)
	}
	if err = session.Close(context.Background(), true); err != nil {
		t.Fatal(err)
	}
	if live || session.Evidence.Status != "deleted" {
		t.Fatal(session.Evidence)
	}
	if strings.Join(actions, ",") != "list,create,list,list,delete,list" {
		t.Fatal(actions)
	}
}

func TestS3JSONRedactsInlineCredentials(t *testing.T) {
	raw, err := json.Marshal(S3{Endpoint: "http://store", Bucket: "bucket", AccessKey: "plain-ak", SecretKey: "plain-sk"})
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "plain-ak") || strings.Contains(text, "plain-sk") {
		t.Fatalf("credentials leaked: %s", text)
	}
	var safe map[string]string
	if err := json.Unmarshal(raw, &safe); err != nil {
		t.Fatal(err)
	}
	if safe["access_key"] != "<redacted>" || safe["secret_key"] != "<redacted>" {
		t.Fatalf("credentials not explicitly redacted: %s", text)
	}
}

func TestExistingMissingDoesNotCreate(t *testing.T) {
	cmd := func(_ context.Context, _ string, args []string, _ string) (string, error) {
		if args[1] != "list" {
			t.Fatal(args)
		}
		return `[]`, nil
	}
	_, err := prepare(context.Background(), Spec{Mode: "existing", Name: "missing", DingoBinary: "/dingo"}, "missing", "mds:1", "session", t.TempDir(), cmd)
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatal(err)
	}
}

func TestCreateCollisionAndCommandFailureDoNotLeakOrDelete(t *testing.T) {
	for _, collision := range []bool{true, false} {
		s := Spec{Mode: "create", NamePrefix: "test", DingoBinary: "/dingo", S3: &S3{Endpoint: "store", Bucket: "b", AccessKey: "secret-ak", SecretKey: "secret-sk"}}
		cmd := func(_ context.Context, _ string, args []string, _ string) (string, error) {
			if args[1] == "delete" {
				t.Fatal("deleted uncertain resource")
			}
			if args[1] == "create" {
				return "", errors.New("secret-sk")
			}
			if collision {
				return `[{"fs_name":"test-session"}]`, nil
			}
			return `[]`, nil
		}
		session, err := prepare(context.Background(), s, "", "mds:1", "session", t.TempDir(), cmd)
		if err == nil || strings.Contains(err.Error(), "secret-sk") {
			t.Fatalf("unsafe error: %v", err)
		}
		if session != nil {
			if e := session.Close(context.Background(), true); e != nil {
				t.Fatal(e)
			}
		}
	}
}

func TestFailedRunRetainsOwnedFilesystem(t *testing.T) {
	s := &Session{Evidence: Evidence{Name: "test", Owned: true}, journal: t.TempDir() + "/journal.json", command: func(context.Context, string, []string, string) (string, error) {
		t.Fatal("retained filesystem queried or deleted")
		return "", nil
	}}
	if err := s.Close(context.Background(), false); err != nil {
		t.Fatal(err)
	}
	if s.Evidence.Status != "retained" {
		t.Fatal(s.Evidence)
	}
}

func TestCreationErrorJSONDoesNotAcquireOwnership(t *testing.T) {
	spec := Spec{Mode: "create", NamePrefix: "test", DingoBinary: "/dingo", S3: &S3{Endpoint: "store", Bucket: "b", AccessKey: "secret-ak", SecretKey: "secret-sk"}}
	calls := 0
	cmd := func(_ context.Context, _ string, args []string, _ string) (string, error) {
		calls++
		if args[1] == "list" {
			return `[]`, nil
		}
		return `{"errcode":10004,"fs_name":"test-session"}`, nil
	}
	s, err := prepare(context.Background(), spec, "", "mds:1", "session", t.TempDir(), cmd)
	if err == nil || s.Evidence.Owned || calls != 2 {
		t.Fatalf("%+v %v calls=%d", s, err, calls)
	}
}

func TestPlanNeverCreates(t *testing.T) {
	binary := t.TempDir() + "/dingo"
	if err := os.WriteFile(binary, []byte("#!/bin/sh\n[ \"$2\" = list ] || exit 99\nprintf '[]'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	s := Spec{Mode: "create", NamePrefix: "test", DingoBinary: binary, S3: &S3{Endpoint: "store", Bucket: "b", AccessKey: "secret-ak", SecretKey: "secret-sk"}}
	if err := Plan(context.Background(), s, "", "mds:1"); err != nil {
		t.Fatal(err)
	}
}

func TestCleanupQueryFailureRecordsUncertainty(t *testing.T) {
	s := &Session{spec: Spec{DingoBinary: "/dingo"}, Evidence: Evidence{Name: "test", Owned: true, Status: "created"}, journal: t.TempDir() + "/journal.json", command: func(context.Context, string, []string, string) (string, error) { return "", errors.New("raw secret") }}
	if err := s.Close(context.Background(), true); err == nil {
		t.Fatal("missing query error")
	}
	b, err := os.ReadFile(s.journal)
	if err != nil {
		t.Fatal(err)
	}
	if s.Evidence.Status != "retained-uncertain" || s.Evidence.Error == "" || strings.Contains(string(b), "raw secret") {
		t.Fatalf("unsafe evidence: %s", b)
	}
}

func TestCancelledCreationIsNotOwned(t *testing.T) {
	spec := Spec{Mode: "create", NamePrefix: "test", DingoBinary: "/dingo", S3: &S3{Endpoint: "store", Bucket: "b", AccessKey: "ak", SecretKey: "sk"}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := func(_ context.Context, _ string, args []string, _ string) (string, error) {
		if args[1] == "list" {
			return `[]`, nil
		}
		cancel()
		return "", ctx.Err()
	}
	s, err := prepare(ctx, spec, "", "mds:1", "session", t.TempDir(), cmd)
	if !errors.Is(err, context.Canceled) || s.Evidence.Owned || s.Evidence.Status != "retained-uncertain" {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestDingoCLIErrorEnvelope(t *testing.T) {
	for _, raw := range []string{`{"error":{"code":0,"description":"success"},"result":{"fs_infos":[{"fs_name":"live-fixture"}]}}`, `{"error":{"code":0},"result":{"fs_info":{"fs_name":"live-fixture"}}}`} {
		n, err := names(raw)
		if err != nil || !n["live-fixture"] {
			t.Fatalf("live dialect rejected: %v", err)
		}
	}
	for _, raw := range []string{`{"error":{"code":5},"result":{"fs_infos":[]}}`, `{"error":{"description":"unknown"},"result":{"fs_infos":[]}}`} {
		if _, err := names(raw); err == nil {
			t.Fatal("accepted failed or unknown status")
		}
	}
}

func TestDeleteResponseRejectsExitZeroErrors(t *testing.T) {
	if err := deleteResponse(`{"error":{"code":0},"result":{}}`); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{`{"error":{"code":660000},"result":{"error":{"errcode":10004}}}`, `{}`, `not JSON`} {
		if err := deleteResponse(raw); err == nil {
			t.Fatal("accepted unsuccessful delete")
		}
	}
}

func TestUIDMappingCreationFlag(t *testing.T) {
	for _, value := range []bool{false, true} {
		s := Spec{Mode: "existing", Name: "shared", EnableUIDGIDMap: &value, DingoBinary: "/dingo"}
		if s.Validate("shared") == nil {
			t.Fatal("accepted creation option for shared filesystem")
		}
		s.Mode, s.Name, s.NamePrefix = "create", "", "test"
		s.S3 = &S3{Endpoint: "http://store", Bucket: "bucket", AccessKey: "ak", SecretKey: "sk"}
		called := false
		stop := errors.New("stop before creation")
		_, err := prepare(t.Context(), s, "", "mds:1", "session", t.TempDir(), func(_ context.Context, _ string, args []string, _ string) (string, error) {
			if args[1] == "list" {
				return "[]", nil
			}
			called = true
			if !slices.Contains(args, "--enable-uidgid-map="+strconv.FormatBool(value)) {
				t.Fatal("missing explicit map flag")
			}
			return "", stop
		})
		if !called || err == nil {
			t.Fatal("missing create attempt")
		}
	}
}
