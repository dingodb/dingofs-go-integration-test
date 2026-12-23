// Package sshcredentials resolves private controller-side SSH logins.
// The catalog is never part of a plan, worker inventory or report.
package sshcredentials

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"go.yaml.in/yaml/v3"
)

const FileEnv = "DINGOFS_SSH_CREDENTIALS_FILE"
const DefaultFile = "configs/credentials/ssh.yaml"

type login struct {
	Password string `yaml:"password" json:"-"`
	Identity string `yaml:"identity_file" json:"-"`
}
type host struct {
	Port  *int             `yaml:"port"`
	Users map[string]login `yaml:"users"`
}
type catalog struct {
	Version int             `yaml:"version"`
	Hosts   map[string]host `yaml:"hosts"`
}

var username = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)

func location() (string, bool, error) {
	if path := os.Getenv(FileEnv); path != "" {
		if !filepath.IsAbs(path) || filepath.Clean(path) != path {
			return "", true, fmt.Errorf("%s requires a clean absolute path", FileEnv)
		}
		return path, true, nil
	}
	if dir := os.Getenv("DINGOFS_CREDENTIALS_DIR"); dir != "" {
		if !filepath.IsAbs(dir) {
			return "", false, errors.New("DINGOFS_CREDENTIALS_DIR requires an absolute path")
		}
		return filepath.Join(dir, "ssh.yaml"), false, nil
	}
	return DefaultFile, false, nil
}

// Check permissions on the descriptor being read, without following symlinks
// or blocking on a named pipe. Do not propagate errors containing private paths.
func openPrivate(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, os.ErrNotExist
		}
		return nil, errors.New("cannot open private file")
	}
	info, err := f.Stat()
	if err == nil && info.Mode().IsRegular() && (info.Mode().Perm() == 0600 || info.Mode().Perm() == 0400) {
		if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Uid == uint32(os.Geteuid()) {
			return f, nil
		}
	}
	f.Close()
	return nil, errors.New("expected a regular file owned by the current user, mode 0600 or 0400")
}

func keyPath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", errors.New("cannot resolve SSH home directory")
		}
		path = filepath.Join(home, path[2:])
	}
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.ContainsAny(path, "\n\r\x00") {
		return "", errors.New("identity_file requires an absolute path or ~/")
	}
	return path, nil
}

func load() (catalog, bool, error) {
	var c catalog
	path, required, err := location()
	if err != nil {
		return c, false, err
	}
	f, err := openPrivate(path)
	if err != nil {
		if !required && errors.Is(err, os.ErrNotExist) {
			return c, false, nil
		}
		return c, false, fmt.Errorf("ssh.yaml: %w", err)
	}
	defer f.Close()
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(raw) > limit {
		return c, false, errors.New("ssh.yaml: unreadable or exceeds 1 MiB")
	}
	// YAML decoder messages can include offending values, including passwords.
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if dec.Decode(&c) != nil || dec.Decode(new(any)) != io.EOF || c.Version != 1 || c.Hosts == nil {
		return catalog{}, false, errors.New("ssh.yaml: expected one version 1 document with a hosts mapping and unique, supported keys")
	}
	for address, h := range c.Hosts {
		ip, e := netip.ParseAddr(address)
		if e != nil || ip.Zone() != "" || ip.String() != address || len(h.Users) == 0 || h.Port != nil && (*h.Port < 1 || *h.Port > 65535) {
			return catalog{}, false, errors.New("ssh.yaml: expected a canonical IP, valid SSH port and nonempty users")
		}
		for user, a := range h.Users {
			if !username.MatchString(user) || (a.Password == "") == (a.Identity == "") || strings.ContainsAny(a.Password, "\r\n\x00") || a.Password == "<本机填写>" {
				return catalog{}, false, errors.New("ssh.yaml: each login requires a valid username and exactly one nonempty password or identity_file")
			}
			if a.Identity != "" {
				if _, err = keyPath(a.Identity); err != nil {
					return catalog{}, false, err
				}
			}
		}
	}
	return c, true, nil
}

// Lookup resolves only the exact destination selected by the inventory.
// A credential cannot change the remote host, user, port or host key policy.
func Lookup(target string, port int) (password, identity string, err error) {
	user, addr, ok := strings.Cut(target, "@")
	if !ok || !username.MatchString(user) {
		return "", "", nil
	}
	ip, e := netip.ParseAddr(addr)
	if e != nil || ip.Zone() != "" {
		return "", "", nil
	}
	if port == 0 {
		port = 22
	}
	c, _, err := load()
	if err != nil {
		return "", "", err
	}
	h := c.Hosts[ip.String()]
	if h.Port == nil && port != 22 || h.Port != nil && port != *h.Port {
		return "", "", nil
	}
	a := h.Users[user]
	if a.Identity == "" {
		return a.Password, "", nil
	}
	identity, err = keyPath(a.Identity)
	if err != nil {
		return "", "", err
	}
	f, err := openPrivate(identity)
	if err != nil {
		return "", "", fmt.Errorf("ssh.yaml identity_file: %w", err)
	}
	f.Close()
	return "", identity, nil
}

// Check is offline. Only counts are safe to print.
func Check() (present bool, hosts, users int, err error) {
	c, present, err := load()
	if err != nil {
		return false, 0, 0, err
	}
	for _, h := range c.Hosts {
		for _, a := range h.Users {
			users++
			if a.Identity != "" {
				path, e := keyPath(a.Identity)
				if e != nil {
					return false, 0, 0, e
				}
				f, e := openPrivate(path)
				if e != nil {
					return false, 0, 0, fmt.Errorf("ssh.yaml identity_file: %w", e)
				}
				f.Close()
			}
		}
	}
	return present, len(c.Hosts), users, nil
}
