package tests

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"testing"
	"time"
)

// Keep the same file through all checks. Mounts of the same filesystem may
// have different st_dev values, so compare inode numbers across mounts.
type ioFixture struct {
	writer, reader *os.Root
	name           string
	ino            uint64
}

func newIOFixture(t *testing.T, a, b string, initial []byte) ioFixture {
	t.Helper()
	root := func(path string) *os.Root {
		r, err := os.OpenRoot(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := r.Close(); err != nil {
				t.Error(err)
			}
		})
		return r
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	x := ioFixture{writer: root(a), reader: root(b), name: fmt.Sprintf(".dingofs-io-%x", nonce)}
	f, err := x.writer.OpenFile(x.name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		t.Fatal(err)
	}
	x.ino = info.Sys().(*syscall.Stat_t).Ino
	t.Cleanup(func() {
		now, err := x.writer.Lstat(x.name)
		if err != nil || !os.SameFile(info, now) {
			t.Errorf("cannot confirm ownership of %s: %v", x.name, err)
			return
		}
		if err := x.writer.Remove(x.name); err != nil {
			t.Error(err)
		}
	})
	_, err = f.Write(initial)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		t.Fatal(err)
	}
	return x
}

func (x ioFixture) openWriter(t *testing.T, flags int) *os.File {
	t.Helper()
	f, err := x.writer.OpenFile(x.name, flags|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Ino != x.ino {
		f.Close()
		t.Fatalf("writer identity changed: %v", err)
	}
	return f
}

// No lookup/stat before the first read, and no polling past a stale result.
func (x ioFixture) check(t *testing.T, root *os.Root, want []byte) {
	t.Helper()
	f, err := root.OpenFile(x.name, syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	got, readErr := io.ReadAll(io.LimitReader(f, int64(len(want)+1)))
	info, statErr := f.Stat()
	if err := errors.Join(readErr, statErr, f.Close()); err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Ino != x.ino || info.Size() != int64(len(want)) {
		t.Fatalf("want regular inode=%d size=%d, got inode=%d mode=%v size=%d", x.ino, len(want), info.Sys().(*syscall.Stat_t).Ino, info.Mode(), info.Size())
	}
	if err := checkIOBytes(got, want); err != nil {
		t.Fatal(err)
	}
}

func checkIOBytes(got, want []byte) error {
	if bytes.Equal(got, want) {
		return nil
	}
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	return fmt.Errorf("first difference at %d, read %d bytes, want %d", i, len(got), len(want))
}

// Observe a single Linux write. Retrying or using os.File.Write here could
// conceal a short result or replace the original errno with io.ErrShortWrite.
func writeOnce(t *testing.T, f *os.File, data []byte, offset int64, count int, errno error, end int64) int {
	t.Helper()
	before, err := f.Seek(offset, io.SeekStart)
	if err != nil || before != offset {
		t.Fatalf("seek: %d, %v", before, err)
	}
	n, writeErr := syscall.Write(int(f.Fd()), data)
	after, seekErr := f.Seek(0, io.SeekCurrent)
	t.Logf("write requested=%d returned=%d error=%v offset=%d->%d", len(data), n, writeErr, before, after)
	if n != count || writeErr != errno || seekErr != nil || after != end {
		t.Errorf("want n=%d error=%v offset=%d, seek error=%v", count, errno, end, seekErr)
	}
	return n
}

func finishIO(t *testing.T, f *os.File) {
	t.Helper()
	syncErr := f.Sync()
	closeErr := f.Close()
	t.Logf("fsync=%v close=%v", syncErr, closeErr)
	if syncErr != nil || closeErr != nil {
		t.Fatalf("fsync=%v close=%v", syncErr, closeErr)
	}
}

func runIOAppendBoundaries(t *testing.T, mount string) {
	x := newIOFixture(t, mount, mount, nil)
	f := x.openWriter(t, os.O_WRONLY|os.O_APPEND)
	defer f.Close()
	var want []byte
	for _, record := range []string{"", "first", "", "second record", "third"} {
		end := len(want) + len(record)
		if record == "" {
			end = 0 // A zero-length write must not seek to EOF.
		}
		writeOnce(t, f, []byte(record), 0, len(record), nil, int64(end))
		want = append(want, record...)
		x.check(t, x.writer, want)
	}
	finishIO(t, f)
	x.check(t, x.writer, want)
	ro := x.openWriter(t, os.O_RDONLY|os.O_APPEND)
	defer ro.Close()
	writeOnce(t, ro, []byte("forbidden"), 2, -1, syscall.EBADF, 2)
	if err := ro.Close(); err != nil {
		t.Fatal(err)
	}
	x.check(t, x.writer, want)
}

const (
	writeOffset  = 3072
	writeLimit   = 4096
	requestBytes = 2048
)

func ioData(n int, base byte) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = base + byte(i%127)
	}
	return b
}

func runIOFullWrite(t *testing.T, mount string) {
	old := ioData(8192, 0)
	data := ioData(requestBytes, 128)
	x := newIOFixture(t, mount, mount, old)
	f := x.openWriter(t, os.O_WRONLY)
	defer f.Close()
	writeOnce(t, f, data, writeOffset, len(data), nil, writeOffset+requestBytes)
	finishIO(t, f)
	copy(old[writeOffset:], data)
	x.check(t, x.writer, old)
}

// Only the subprocess may change SIGXFSZ handling and RLIMIT_FSIZE. FD 3
// comes from the parent's checked file, never from a path supplied by a user.
func TestIOWriteLimitChild(t *testing.T) {
	id := os.Getenv("DINGOFS_TEST_LIMIT_FD3")
	if id == "" {
		t.Skip("subprocess only")
	}
	f := os.NewFile(3, "limited")
	if f == nil {
		t.Fatal("missing fd 3")
	}
	defer f.Close()
	if fileID(t, f) != id {
		t.Fatal("unexpected fd 3")
	}
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	limit.Cur = writeLimit
	signal.Ignore(syscall.SIGXFSZ)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	data := ioData(requestBytes, 128)
	n := writeOnce(t, f, data, writeOffset, writeLimit-writeOffset, nil, writeLimit)
	// A separate request at the limit must fail without moving the offset.
	writeOnce(t, f, []byte("rejected"), writeLimit, -1, syscall.EFBIG, writeLimit)
	finishIO(t, f)
	fmt.Printf("confirmed=%d\n", n)
}

func fileID(t *testing.T, f *os.File) string {
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		t.Fatalf("invalid test file: %v", err)
	}
	s := info.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d/%d", s.Dev, s.Ino)
}

func limitedWrite(t *testing.T, f *os.File) int {
	t.Helper()
	defer f.Close()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestIOWriteLimitChild$", "-test.v")
	cmd.Env = append(os.Environ(), "DINGOFS_TEST_LIMIT_FD3="+fileID(t, f))
	var log bytes.Buffer
	cmd.Stdout, cmd.Stderr = &log, &log
	cmd.ExtraFiles = []*os.File{f}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	closeErr := f.Close()
	err = cmd.Wait()
	t.Log(log.String())
	if err != nil || closeErr != nil {
		t.Fatalf("limited write: %v, parent close: %v", err, closeErr)
	}
	var n int
	for _, line := range bytes.Split(log.Bytes(), []byte("\n")) {
		if _, err := fmt.Sscanf(string(line), "confirmed=%d", &n); err == nil && n == writeLimit-writeOffset {
			return n
		}
	}
	t.Fatal("missing short write evidence")
	return 0
}

func shortWriteImage(old []byte, n int) []byte {
	want := make([]byte, max(len(old), writeOffset+n))
	copy(want, old)
	copy(want[writeOffset:], ioData(requestBytes, 128)[:n])
	return want
}

func TestIOShortWriteOracle(t *testing.T) {
	old := ioData(8192, 0)
	want := shortWriteImage(old, writeLimit-writeOffset)
	// Construct the expected file independently, including the old suffix.
	exact := bytes.Join([][]byte{old[:writeOffset], ioData(1024, 128), old[writeLimit:]}, nil)
	if err := checkIOBytes(exact, want); err != nil {
		t.Fatal(err)
	}
	full := bytes.Clone(old)
	copy(full[writeOffset:], ioData(requestBytes, 128))
	for name, got := range map[string][]byte{
		"stale": old, "too_much": full, "lost_tail": exact[:writeLimit],
		"extra_byte": append(bytes.Clone(exact), 0),
	} {
		if err := checkIOBytes(got, want); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func runIOShortWrite(t *testing.T, a, b string, window time.Duration) {
	for _, tc := range []struct {
		name string
		size int
	}{{"extend", writeOffset}, {"overwrite", 8192}} {
		t.Run(tc.name, func(t *testing.T) {
			old := ioData(tc.size, 0)
			x := newIOFixture(t, a, b, old)
			time.Sleep(window)
			x.check(t, x.reader, old)
			n := limitedWrite(t, x.openWriter(t, os.O_WRONLY))
			want := shortWriteImage(old, n)
			time.Sleep(window)
			x.check(t, x.reader, want)
			x.check(t, x.writer, want)
		})
	}
}

func TestIOBoundariesLocal(t *testing.T) {
	dir := t.TempDir()
	t.Run("full", func(t *testing.T) { runIOFullWrite(t, dir) })
	t.Run("append", func(t *testing.T) { runIOAppendBoundaries(t, dir) })
	t.Run("short", func(t *testing.T) { runIOShortWrite(t, dir, dir, 0) })
}
