package runner

import (
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/executor"
	"strings"
	"syscall"
	"testing"
)

type accessProbeClient struct {
	files      map[string][]byte
	denyWrites bool
	writes     int
}

func (c *accessProbeClient) WriteFile(_ context.Context, name string, data []byte) (executor.OpResult, error) {
	c.writes++
	if c.denyWrites {
		return executor.OpResult{Errno: int(syscall.EACCES)}, nil
	}
	c.files[name] = append([]byte(nil), data...)
	return executor.OpResult{Bytes: int64(len(data))}, nil
}
func (c *accessProbeClient) ReadFile(_ context.Context, name string) ([]byte, executor.OpResult, error) {
	data, ok := c.files[name]
	if !ok {
		return nil, executor.OpResult{Errno: int(syscall.ENOENT)}, nil
	}
	return append([]byte(nil), data...), executor.OpResult{Bytes: int64(len(data))}, nil
}
func (c *accessProbeClient) Remove(_ context.Context, name string) (executor.OpResult, error) {
	delete(c.files, name)
	return executor.OpResult{}, nil
}
func (c *accessProbeClient) Exists(_ context.Context, name string) (bool, executor.OpResult, error) {
	_, ok := c.files[name]
	return ok, executor.OpResult{}, nil
}

func TestCrossHostAccessRequirementComesFromRegisteredContract(t *testing.T) {
	readCase, ok := cases.Lookup("data.overwrite_visibility")
	if !ok {
		t.Fatal("missing read case")
	}
	writeCase, ok := cases.Lookup("data.disjoint_pwrite")
	if !ok {
		t.Fatal("missing write case")
	}
	if got := crossHostAccessRequirement(readCase.Execution); got != AccessRead {
		t.Fatalf("overwrite access = %q", got)
	}
	if got := crossHostAccessRequirement(writeCase.Execution); got != AccessWrite {
		t.Fatalf("disjoint pwrite access = %q", got)
	}
}

func TestCrossHostReadPreflightDoesNotMutateReader(t *testing.T) {
	files := map[string][]byte{}
	writer := &accessProbeClient{files: files}
	reader := &accessProbeClient{files: files, denyWrites: true}
	evidence, err := probeCrossHostAccess(context.Background(), writer, reader, AccessRead)
	if err != nil || evidence.Status != "ready" || reader.writes != 0 {
		t.Fatalf("read preflight = %+v, %v; reader writes=%d", evidence, err, reader.writes)
	}
	if len(files) != 0 {
		t.Fatalf("read preflight leaked files: %v", files)
	}
}

func TestCrossHostWritePreflightReportsEACCESAndCleans(t *testing.T) {
	files := map[string][]byte{}
	writer := &accessProbeClient{files: files}
	reader := &accessProbeClient{files: files, denyWrites: true}
	evidence, err := probeCrossHostAccess(context.Background(), writer, reader, AccessWrite)
	if err == nil || evidence.Status != "blocked" || evidence.Operation != "client2-write" || evidence.Errno != int(syscall.EACCES) || strings.Contains(err.Error(), "%!w") {
		t.Fatalf("write preflight = %+v, %v", evidence, err)
	}
	if len(files) != 0 {
		t.Fatalf("failed write preflight leaked files: %v", files)
	}
}

func TestCrossHostWritePreflightUsesAccessNotNumericIdentityEquality(t *testing.T) {
	files := map[string][]byte{}
	writer := &accessProbeClient{files: files}
	reader := &accessProbeClient{files: files}
	evidence, err := probeCrossHostAccess(context.Background(), writer, reader, AccessWrite)
	if err != nil || evidence.Status != "ready" || reader.writes != 1 {
		t.Fatalf("effective write access rejected: %+v, %v", evidence, err)
	}
}
