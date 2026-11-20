package posix

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// FileMutation is a bounded in-place change of an existing owned file.
// Sync requests fsync on the same descriptor before closing it.
type FileMutation struct {
	Kind   string
	Offset int64
	Size   int64
	Data   []byte
	Sync   bool
}

func (r *Root) PublishMutation(name string, m FileMutation) (n int64, err error) {
	if err = ValidateFileMutation(m); err != nil {
		return 0, err
	}
	f, err := r.openPublicationFile(name, true, m.Kind == "append")
	if err != nil {
		return 0, err
	}
	return applyPublication(f, m)
}

type publicationFile interface {
	io.Writer
	WriteAt([]byte, int64) (int, error)
	Truncate(int64) error
	Stat() (os.FileInfo, error)
	Sync() error
	Close() error
}

func applyPublication(f publicationFile, m FileMutation) (n int64, err error) {
	defer func() { err = errors.Join(err, f.Close()) }()
	if m.Kind == "append" {
		info, e := f.Stat()
		if e != nil {
			return 0, e
		}
		if info.Size() > maxBoundaryFile-int64(len(m.Data)) {
			return 0, fmt.Errorf("publication append exceeds limit")
		}
	}
	switch m.Kind {
	case "truncate":
		err = f.Truncate(m.Size)
	case "append":
		n, err = FullWrite(f, m.Data)
	case "pwrite":
		for n < int64(len(m.Data)) {
			written, e := f.WriteAt(m.Data[n:], m.Offset+n)
			n += int64(written)
			if e != nil {
				err = e
				break
			}
			if written == 0 {
				err = io.ErrShortWrite
				break
			}
		}
	}
	if err == nil && m.Sync {
		err = f.Sync()
	}
	return n, err
}

func ValidateFileMutation(m FileMutation) error {
	switch m.Kind {
	case "truncate":
		if m.Size < 0 || m.Size > maxBoundaryFile || m.Offset != 0 || len(m.Data) != 0 {
			return fmt.Errorf("invalid publication truncate")
		}
	case "pwrite":
		if m.Offset < 0 || m.Offset > maxBoundaryFile || len(m.Data) == 0 || len(m.Data) > 4096 || m.Offset+int64(len(m.Data)) > maxBoundaryFile || m.Size != 0 {
			return fmt.Errorf("invalid publication pwrite")
		}
	case "append":
		if len(m.Data) == 0 || len(m.Data) > 64<<10 || m.Offset != 0 || m.Size != 0 {
			return fmt.Errorf("invalid publication append")
		}
	default:
		return fmt.Errorf("unknown publication mutation %q", m.Kind)
	}
	return nil
}
