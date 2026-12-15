package portlease

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
)

// Proof identifies the file opened by the reserving helper, independently
// of the numeric port. Never reclaim a replacement file at the same path.
type Proof struct {
	Device     uint64 `json:"device"`
	Inode      uint64 `json:"inode"`
	Supervisor int    `json:"supervisor_pid"`
}

func (l *lease) proofs() map[string]Proof {
	ids := make(map[string]Proof)
	for role, port := range l.ports {
		for _, h := range l.held {
			if h.port == port {
				st := h.info.Sys().(*syscall.Stat_t)
				ids[role] = Proof{uint64(st.Dev), st.Ino, os.Getpid()}
			}
		}
	}
	return ids
}

func Reconcile(proof Proof, owner, role string, port int, clientLive, release bool) error {
	return reconcile(DefaultDirectory(), proof, owner, role, port, clientLive, release)
}

func reconcile(dir string, proof Proof, owner, role string, port int, clientLive, release bool) error {
	if owner == "" || role == "" || port < 1024 || port > 65535 || proof.Supervisor <= 0 || proof.Inode == 0 || clientLive && release {
		return fmt.Errorf("invalid port recovery request")
	}
	if err := syscall.Kill(proof.Supervisor, 0); !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("port supervisor exit unconfirmed")
	}
	d, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	defer d.Close()
	info, err := d.Stat()
	if err != nil || info.Mode().Perm() != 0700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return fmt.Errorf("unsafe port lease directory")
	}
	if !clientLive {
		// Hold the sockets until the record is removed. An absent file is
		// idempotent only when the port is also independently available.
		for _, network := range []string{"tcp4", "tcp6"} {
			s, e := net.Listen(network, ":"+itoa(port))
			if network == "tcp6" && (errors.Is(e, syscall.EAFNOSUPPORT) || errors.Is(e, syscall.EPROTONOSUPPORT) || errors.Is(e, syscall.EADDRNOTAVAIL)) {
				continue
			}
			if e != nil {
				return fmt.Errorf("port %d not free: %w", port, e)
			}
			defer s.Close()
		}
	}
	name := itoa(port) + ".json"
	open := func() (*os.File, error) {
		fd, e := syscall.Openat(int(d.Fd()), name, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if e != nil {
			return nil, e
		}
		return os.NewFile(uintptr(fd), name), nil
	}
	f, err := open()
	if !clientLive && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	meta := st.Sys().(*syscall.Stat_t)
	if !st.Mode().IsRegular() || st.Mode().Perm() != 0600 || meta.Uid != uint32(os.Geteuid()) || meta.Nlink != 1 || uint64(meta.Dev) != proof.Device || meta.Ino != proof.Inode {
		return fmt.Errorf("port lease identity changed")
	}
	data, err := io.ReadAll(io.LimitReader(f, 4097))
	want, _ := json.Marshal(map[string]any{"owner": owner, "role": role, "port": port, "supervisor_pid": proof.Supervisor})
	if err != nil || string(data) != string(want)+"\n" {
		return fmt.Errorf("port lease ownership mismatch")
	}
	if !release {
		return nil
	}
	again, err := open()
	if err != nil {
		return err
	}
	defer again.Close()
	live, err := again.Stat()
	if err != nil || !os.SameFile(live, st) {
		return fmt.Errorf("port lease replaced before removal")
	}
	if err = syscall.Unlinkat(int(d.Fd()), name); err != nil {
		return err
	}
	return d.Sync()
}
