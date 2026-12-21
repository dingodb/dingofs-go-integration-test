package executor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRemoteHelperUsesConfiguredSSHHostAndProtocol(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "destination")
	ssh := filepath.Join(dir, "ssh")
	script := "#!/bin/sh\nprintf '%s' \"$6\" > \"$SSH_TEST_LOG\"\nshift 6\nexec \"$@\"\n"
	if err := os.WriteFile(ssh, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("SSH_TEST_LOG", log)
	s, err := StartOn(context.Background(), bin, bin, "tester@node17", StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "client2", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second, ProbeOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(log)
	if err != nil || string(b) != "tester@node17" {
		t.Fatalf("SSH destination=%q, err=%v", b, err)
	}
}

func TestSSHCommandUsesPasswordFileWithoutPuttingSecretInArguments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ssh-password")
	if err := os.WriteFile(path, []byte("secret-value\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd, err := SSHCommand(RemoteEndpoint{Host: "tester@node17", Helper: "/opt/dingofs-test", PasswordFile: path}, "--internal-helper")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(cmd.Args, " ")
	if !strings.Contains(joined, "sshpass -f "+path+" ssh ") || strings.Contains(joined, "secret-value") || strings.Contains(joined, "BatchMode=yes") {
		t.Fatalf("unsafe or incorrect password SSH command: %q", joined)
	}
}

func TestSSHCommandUsesConfiguredPasswordWithoutPuttingSecretInArguments(t *testing.T) {
	cmd, err := SSHCommand(RemoteEndpoint{Host: "tester@node17", Helper: "/opt/dingofs-test", Password: "secret-value"}, "--internal-helper")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(cmd.Args, " ")
	if !strings.Contains(joined, "sshpass -e ssh ") || strings.Contains(joined, "secret-value") || strings.Contains(joined, "BatchMode=yes") {
		t.Fatalf("unsafe or incorrect password SSH command: %q", joined)
	}
	if !strings.Contains(strings.Join(cmd.Env, "\n"), "SSHPASS=secret-value") {
		t.Fatal("password not supplied to sshpass")
	}
}

func TestSSHCommandRejectsTwoPasswordSources(t *testing.T) {
	_, err := SSHCommand(RemoteEndpoint{Host: "tester@node17", Helper: "/opt/dingofs-test", Password: "secret-value", PasswordFile: "/tmp/other"}, "--internal-helper")
	if err == nil || !strings.Contains(err.Error(), "only one of ssh_password and ssh_password_file") {
		t.Fatalf("conflicting authentication settings accepted: %v", err)
	}
}

func TestSSHCommandRejectsInsecurePasswordFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ssh-password")
	if err := os.WriteFile(path, []byte("secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// A restrictive umask can silently turn a requested 0644 into 0600.
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	_, err := SSHCommand(RemoteEndpoint{Host: "tester@node17", Helper: "/opt/dingofs-test", PasswordFile: path}, "--internal-helper")
	if err == nil || !strings.Contains(err.Error(), "readable only by its owner") {
		t.Fatalf("insecure password file accepted: %v", err)
	}
}

func TestRemoteAuthenticationFailureSuggestsConfiguration(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\necho 'Permission denied (publickey).' >&2\nexit 255\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	_, err := StartOnEndpoint(context.Background(), "", RemoteEndpoint{Host: "tester@node17", Helper: "/opt/dingofs-test"}, StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "client2", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second, ProbeOnly: true})
	if err == nil || !strings.Contains(err.Error(), "configure passwordless SSH, ssh_password, or ssh_password_file") {
		t.Fatalf("missing authentication guidance: %v", err)
	}
}

func TestHelperProtocolMismatchIsReported(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	s := &Supervisor{in: w, responses: make(chan received, 1), spec: StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "client2", RequestTimeout: time.Second}}
	s.responses <- received{f: frame{header: header{Version: Protocol - 1, Build: "old-build", RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "client2", Seq: 1, Op: "hello"}}}
	_, err = s.exchange(context.Background(), frame{header: header{Op: "hello"}})
	if err == nil || !strings.Contains(err.Error(), "helper protocol mismatch") {
		t.Fatalf("protocol mismatch was not identified: %v", err)
	}
}

func TestRemoteHelperSSHFailureIsNotAProbeSuccess(t *testing.T) {
	dir := t.TempDir()
	ssh := filepath.Join(dir, "ssh")
	if err := os.WriteFile(ssh, []byte("#!/bin/sh\necho remote-unreachable >&2\nexit 255\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	_, err := StartOn(context.Background(), "/unused/local", "/opt/dingofs-test", "tester@node17", StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "client2", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second, ProbeOnly: true})
	if err == nil || !strings.Contains(err.Error(), "remote-unreachable") {
		t.Fatalf("SSH failure was hidden: %v", err)
	}
	var residual *ResidualError
	if !errors.As(err, &residual) || residual.Host != "tester@node17" {
		t.Fatalf("SSH loss did not retain remote-exit uncertainty: %v", err)
	}
}

func TestRemoteHelperMissingBinaryIsReported(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\necho 'bash: line 1: /opt/dingofs-test: No such file or directory' >&2\nexit 127\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	_, err := StartOn(context.Background(), "/unused/local", "/opt/dingofs-test", "tester@node17", StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "client2", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second, ProbeOnly: true})
	if err == nil || !strings.Contains(err.Error(), "remote helper missing or not executable") {
		t.Fatalf("missing helper was not identified: %v", err)
	}
}

func TestRemoteEndpointUsesConfiguredPortTimeoutAndHelper(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "args")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$SSH_TEST_LOG\"\nwhile [ \"$#\" -gt 2 ]; do shift; done\nexec \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("SSH_TEST_LOG", log)
	s, err := StartOnEndpoint(context.Background(), bin, RemoteEndpoint{Host: "tester@node17", Helper: bin, Port: 2222, ConnectTimeout: 12 * time.Second}, StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "client2", Mount: t.TempDir(), OutputDir: t.TempDir(), RequestTimeout: time.Second, ProbeOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, required := range []string{"ConnectTimeout=12\n", "-p\n2222\n", "tester@node17\n", bin + "\n--internal-helper\n"} {
		if !strings.Contains(got, required) {
			t.Fatalf("SSH arguments missing %q: %q", required, got)
		}
	}
}

func TestResidualNamespaceUsesConfiguredCrossHostPermissions(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte("#!/bin/sh\nexit 255\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	mount := t.TempDir()
	_, err := StartOnEndpoint(context.Background(), "/unused/local", RemoteEndpoint{Host: "tester@node17", Helper: "/opt/dingofs-test"}, StartSpec{RunID: "run", SessionID: "session", InstanceID: "instance", ActorID: "client2", Mount: mount, OutputDir: t.TempDir(), RequestTimeout: time.Second, CrossHost: true, CrossHostDirectoryMode: 0750, CrossHostFileMode: 0640})
	var residual *ResidualError
	if !errors.As(err, &residual) {
		t.Fatalf("remote loss did not report residual: %v", err)
	}
	want := filepath.Join(mount, ".dingofs-test-cross-host-0750-0640", "run", "instance")
	if residual.Namespace != want {
		t.Fatalf("residual namespace=%q, want %q", residual.Namespace, want)
	}
}

func TestDingoQuerySSHReadOnly(t *testing.T) {
	dir := t.TempDir()
	for file, body := range map[string]string{
		"sshpass": "#!/bin/sh\n[ \"$1\" = -f ] && [ \"$2\" = \"$WANT_FILE\" ] || exit 9\nshift 2\nexec \"$@\"\n",
		"ssh":     "#!/bin/sh\nprintf '%s' \"$*\"\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	ep := RemoteEndpoint{Host: "sunjj@10.220.32.40", PasswordFile: filepath.Join(dir, "key"), Port: 2200}
	if err := os.WriteFile(ep.PasswordFile, []byte("private-marker"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WANT_FILE", ep.PasswordFile)
	for _, args := range [][]string{{"cache", "member", "list", "--group", "shared"}, {"mds", "status"}, {"fs", "list"}, {"fs", "query", "--fsid", "9"}} {
		raw, err := DingoQuery(t.Context(), ep, "/opt/dingo", args)
		if err != nil || !strings.HasSuffix(raw, "-p 2200 sunjj@10.220.32.40 /opt/dingo "+strings.Join(args, " ")) || strings.Contains(raw, "private-marker") {
			t.Fatalf("query route: %v", err)
		}
	}
	for _, args := range [][]string{{"fs", "delete"}, {"fs", "create"}, {"cache", "member", "leave"}, {"cache", "member", "list", "bad;command"}, {"mds", "status", "$(bad)"}} {
		if _, err := DingoQuery(t.Context(), ep, "/opt/dingo", args); err == nil {
			t.Fatal("accepted invalid query")
		}
	}
}
