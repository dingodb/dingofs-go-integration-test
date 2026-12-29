package posix

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

const CloseHistory = "data.writeback_close_history"

// The joined writer may only touch the original payload at the offsets
// assigned to it in the serial history. It never takes ownership.
type HistoryMutation struct {
	Phase int
	Inode uint64
}

type HistoryCommit struct {
	Bytes          int64
	Synced, Closed bool
}

func (r *Root) CommitHistory(role string, m HistoryMutation, data []byte) (v HistoryCommit, err error) {
	const block = 4096
	var at int
	var shrink bool
	switch m.Phase {
	case 1, 10, 11, 16:
		at = block
	case 5:
		at = 2 * block
	case 7, 18:
		at = 0
	case 3, 13:
		at, shrink = 2*block, true
	case 8, 15:
		at, shrink = block, true
	default:
		return v, fmt.Errorf("invalid mutation phase %d", m.Phase)
	}
	peer := m.Phase == 8 || m.Phase == 11 || m.Phase == 16
	if m.Inode == 0 || r.unsafeMutation || r.readOnly != peer || r.ownInstance == peer ||
		peer && role != "client2" || !peer && role != "client1" || shrink && len(data) != 0 || !shrink && len(data) != block {
		return v, errors.New("invalid history mutation")
	}
	var f *os.File
	if peer {
		f, err = r.openSharedWrite("payload")
	} else {
		f, err = r.openBoundaryFile("payload", true)
	}
	if err != nil {
		return v, err
	}
	defer func() {
		closeErr := f.Close()
		v.Closed = closeErr == nil
		err = errors.Join(err, closeErr)
	}()
	info, err := f.Stat()
	if err != nil {
		return v, err
	}
	if !matchesPublication(info, m.Inode, false) {
		return v, errors.New("history inode changed")
	}
	if shrink {
		err = f.Truncate(int64(at))
	} else {
		var n int
		n, err = syscall.Pwrite(int(f.Fd()), data, int64(at))
		v.Bytes = int64(n)
		if err == nil && n != block {
			err = io.ErrShortWrite
		}
	}
	if err == nil {
		err = f.Sync()
		v.Synced = err == nil
	}
	return v, err
}
