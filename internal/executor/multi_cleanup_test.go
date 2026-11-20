package executor

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMultipleCrossHostJoinersDoNotRemoveOwnerNamespace(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	mount, output := t.TempDir(), t.TempDir()
	spec := StartSpec{RunID: "multi-cross", SessionID: "session", InstanceID: "shared", ActorID: "client1", Mount: mount, OutputDir: output, RequestTimeout: time.Second, CrossHost: true}
	writer, err := Start(context.Background(), bin, spec)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close(context.Background())
	if _, err = writer.WriteFile(context.Background(), "payload", []byte("shared")); err != nil {
		t.Fatal(err)
	}
	var readers []*Supervisor
	for _, role := range []string{"client2", "client3"} {
		spec.ActorID = role
		spec.JoinExisting = true
		reader, err := Start(context.Background(), bin, spec)
		if err != nil {
			t.Fatal(err)
		}
		readers = append(readers, reader)
		defer reader.Close(context.Background())
	}
	for _, reader := range readers {
		if err := reader.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
		data, _, err := writer.ReadFile(context.Background(), "payload")
		if err != nil || string(data) != "shared" {
			t.Fatalf("reader cleanup removed owner data: %q %v", data, err)
		}
	}
	if err := writer.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(mount, ".dingofs-test-cross-host", "multi-cross", "shared")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("owner namespace remains: %v", err)
	}
}
