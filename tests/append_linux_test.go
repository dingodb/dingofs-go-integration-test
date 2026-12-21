package tests

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"testing"
	"time"
)

const appendRounds = 64
const recordBytes = 64

func appendRecord(writer, seq int) []byte {
	b := make([]byte, recordBytes)
	b[0] = byte(writer)
	binary.BigEndian.PutUint32(b[4:], uint32(seq))
	binary.BigEndian.PutUint32(b[8:], recordBytes)
	digest := sha256.Sum256(b[:32])
	copy(b[32:], digest[:])
	return b
}

func checkAppend(data []byte) error {
	if len(data) != 2*appendRounds*recordBytes {
		return fmt.Errorf("expected %d bytes, got %d", 2*appendRounds*recordBytes, len(data))
	}
	var next [2]int
	for i := 0; i < len(data); i += recordBytes {
		w := int(data[i])
		if w > 1 || next[w] >= appendRounds || !bytes.Equal(data[i:i+recordBytes], appendRecord(w, next[w])) {
			return fmt.Errorf("invalid record at byte %d, expected next sequence %v", i, next)
		}
		next[w]++
	}
	return nil
}

// Each round uses a common start barrier and one write syscall per writer.
// Never retry a short or failed append, which could hide duplicate records.
func runAppendProbe(t *testing.T, mounts [3]string, window time.Duration) {
	t.Helper()
	var roots [3]*os.Root
	for i, p := range mounts {
		root, err := os.OpenRoot(p)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		roots[i] = root
	}
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf(".dingofs-append-%x", token[:16])
	f, e := roots[0].OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	info, e := f.Stat()
	if e != nil {
		f.Close()
		t.Fatal(e)
	}
	defer func() {
		current, err := roots[0].Lstat(name)
		if err != nil || !os.SameFile(current, info) {
			t.Errorf("cannot confirm ownership of %s", name)
			return
		}
		if e := roots[0].Remove(name); e != nil {
			t.Error(e)
		}
	}()
	_, e = f.Write(token)
	if err := errors.Join(e, f.Sync(), f.Close()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(window)
	open := func(i, flags int) *os.File {
		file, err := roots[i].OpenFile(name, flags|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			t.Fatal(err)
		}
		fi, err := file.Stat()
		if err != nil || !fi.Mode().IsRegular() || fi.Sys().(*syscall.Stat_t).Ino != info.Sys().(*syscall.Stat_t).Ino {
			file.Close()
			t.Fatalf("mount %d has different file identity", i)
		}
		return file
	}
	a := open(0, os.O_RDWR|os.O_APPEND)
	writers := []*os.File{a}
	defer func() {
		for _, w := range writers {
			if e := w.Close(); e != nil {
				t.Error(e)
			}
		}
	}()
	writers = append(writers, open(1, os.O_RDWR|os.O_APPEND))
	for i, w := range writers {
		got, err := io.ReadAll(io.LimitReader(w, int64(len(token)+1)))
		if err != nil || !bytes.Equal(got, token) {
			t.Fatalf("writer %d did not see private token: %v", i, err)
		}
	}
	type result struct {
		start, end time.Time
		err        error
	}
	overlaps := 0
	for seq := 0; seq < appendRounds; seq++ {
		start := make(chan struct{})
		ready := make(chan struct{}, 2)
		done := make(chan result, 2)
		for i, w := range writers {
			go func() {
				data := appendRecord(i, seq)
				fd := int(w.Fd())
				ready <- struct{}{}
				<-start
				before := time.Now()
				n, err := syscall.Write(fd, data)
				after := time.Now()
				if err != nil || n != len(data) {
					err = fmt.Errorf("writer=%d seq=%d returned=%d error=%v", i, seq, n, err)
				}
				done <- result{before, after, err}
			}()
		}
		<-ready
		<-ready
		close(start)
		x, y := <-done, <-done
		if x.start.Before(y.end) && y.start.Before(x.end) {
			overlaps++
		}
		if err := errors.Join(x.err, y.err); err != nil {
			t.Fatal(err)
		}
	}
	err := errors.Join(writers[0].Close(), writers[1].Close())
	writers = nil
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(window)
	reader := open(2, os.O_RDONLY)
	data, e := io.ReadAll(io.LimitReader(reader, int64(len(token)+2*appendRounds*recordBytes+1)))
	if err := errors.Join(e, reader.Close()); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, token) {
		t.Fatal("reader did not see private token")
	}
	if err := checkAppend(data[len(token):]); err != nil {
		t.Fatal(err)
	}
	t.Logf("records=%d overlapping write intervals=%d/%d", 2*appendRounds, overlaps, appendRounds)
	if window > 0 && overlaps == 0 {
		t.Skip("no overlapping write intervals observed")
	}
}

func TestAppendProbeLocal(t *testing.T) {
	p := t.TempDir()
	runAppendProbe(t, [3]string{p, p, p}, 0)
	var data []byte
	for w := 1; w >= 0; w-- {
		for seq := 0; seq < appendRounds; seq++ {
			data = append(data, appendRecord(w, seq)...)
		}
	}
	if err := checkAppend(data); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{data[1:], append(bytes.Clone(data), data[:recordBytes]...), append(appendRecord(1, 1), data[recordBytes:]...)} {
		if checkAppend(bad) == nil {
			t.Fatal("accepted missing, extra or duplicated records")
		}
	}
	data[recordBytes+31] ^= 1
	if checkAppend(data) == nil {
		t.Fatal("accepted damaged record")
	}
}
