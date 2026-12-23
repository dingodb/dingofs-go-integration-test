package config

import (
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/sshcredentials"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Site pins travel with the runner, not with a filtered client or worker view.
// Only public SSH identities belong here. Reassignment requires a drained site.
//
//go:embed coordinators.json
var routesJSON []byte

type siteRoute struct {
	Name, Host  string
	Port        int
	ExistingSSH bool // This coordinator was already the SSH lock owner before pinning.
}

var routes = func() map[string]siteRoute {
	var r map[string]siteRoute
	if err := json.Unmarshal(routesJSON, &r); err != nil {
		panic(err)
	}
	return r
}()

func endpoint(h hostDocument) executor.RemoteEndpoint {
	ep := executor.RemoteEndpoint{Host: h.Address, Password: h.SSHPassword, PasswordFile: h.SSHPasswordFile, Port: 22, ConnectTimeout: 8 * time.Second}
	if h.SSHPort != nil {
		ep.Port = *h.SSHPort
	}
	if h.SSHConnectTimeout != "" {
		ep.ConnectTimeout, _ = time.ParseDuration(h.SSHConnectTimeout)
	}
	return ep
}

// Resolve before suite filters and private mount projection. Never send a
// password from a differently addressed host to a pinned coordinator.
func bindCoordinator(e *environmentDocument) {
	pin, pinned := routes[envlock.SiteID(e.ID)]
	if !pinned {
		if e.Lock != nil && e.Lock.Directory != "" || os.Getenv("DINGOFS_ENV_LOCK_DIR") != "" {
			return
		}
		names := slices.Sorted(maps.Keys(e.Hosts))
		if len(names) == 0 {
			if home, err := os.UserHomeDir(); err == nil {
				if e.Lock == nil {
					e.Lock = &envlock.Spec{}
				}
				e.Lock.Directory = filepath.Join(home, ".local", "state", "dingofs-test", "locks")
			}
			return
		}
		pin.Name = names[0]
		ep := endpoint(e.Hosts[pin.Name])
		pin.Host, pin.Port = ep.Host, ep.Port
	}
	ep := executor.RemoteEndpoint{Host: pin.Host, Port: pin.Port}
	for _, name := range slices.Sorted(maps.Keys(e.Hosts)) {
		h := endpoint(e.Hosts[name])
		if h.Host == pin.Host && h.Port == pin.Port {
			ep = h
			break
		}
	}
	if e.Lock == nil {
		e.Lock = &envlock.Spec{}
	}
	e.Lock.Directory = ""
	e.Lock.Remote = &envlock.Coordinator{Name: pin.Name, Endpoint: ep}
	if pinned {
		if !pin.ExistingSSH {
			e.Lock.Remote.Migration = e.Lock.Location()
		}
		if ep.Password == "" && ep.PasswordFile == "" {
			e.Lock.Remote.Endpoint.PasswordFile = hostCredential(ep)
		}
	}
}

// Resolve optional credentials by exact SSH login and port. Never use an
// inventory alias alone to choose which server receives a password.
func credentialName(ep executor.RemoteEndpoint) string {
	if ep.Host == "" || ep.Password != "" || ep.PasswordFile != "" {
		return ""
	}
	port := ep.Port
	if port == 0 {
		port = 22
	}
	name := fmt.Sprintf("%s-%d.password", ep.Host, port)
	if filepath.Base(name) != name {
		return ""
	}
	return name
}

// Resolve each login separately. An explicit controller directory replaces
// cluster defaults, and per-host credentials always take priority.
func bindClusterCredentials(hosts map[string]hostDocument, inventory, dir string) error {
	if dir == "" {
		return nil
	}
	if !filepath.IsLocal(dir) || filepath.Clean(dir) != dir || dir == "." {
		return fmt.Errorf("ssh_credentials_dir must be a clean relative directory under the environment directory")
	}
	if os.Getenv("DINGOFS_CREDENTIALS_DIR") != "" {
		return nil
	}
	root, err := filepath.Abs(filepath.Join(filepath.Dir(inventory), dir))
	if err != nil {
		return err
	}
	for id, h := range hosts {
		name := credentialName(endpoint(h))
		if name == "" {
			continue
		}
		path := filepath.Join(root, name)
		st, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err == nil {
			matched, e := catalogLogin(endpoint(h))
			if e != nil {
				return e
			}
			if matched {
				continue
			}
		}
		if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() == 0 {
			return fmt.Errorf("hosts.%s: expected a nonempty private SSH password file (0600)", id)
		}
		h.SSHPasswordFile = path
		hosts[id] = h
	}
	return nil
}

// A legacy file must never mask a catalog login. Leave matched endpoints
// unbound; only the transport may attach the actual authentication material.
func catalogLogin(ep executor.RemoteEndpoint) (bool, error) {
	password, key, err := sshcredentials.Lookup(ep.Host, ep.Port)
	return password != "" || key != "", err
}

func hostCredential(ep executor.RemoteEndpoint) string {
	name := credentialName(ep)
	if name == "" {
		return ""
	}
	path, err := credentialPath(name)
	if err != nil {
		return ""
	}
	if st, err := os.Lstat(path); err == nil && st.Mode().IsRegular() {
		if matched, e := catalogLogin(ep); matched || e != nil {
			return ""
		}
		return path
	}
	return ""
}

func DirectAccess(id, dir string, mounts []DevMount) envlock.Spec {
	e := &environmentDocument{ID: id, Hosts: map[string]hostDocument{}, Lock: &envlock.Spec{ID: id, Directory: dir}}
	for _, m := range mounts {
		if m.Worker != "" {
			e.Hosts[m.Worker] = hostDocument{Address: m.Worker}
		}
	}
	bindCoordinator(e)
	return *e.Lock
}

// ResolveID covers old --id and controller-only paths without a host inventory.
// A worker already running inside a controller lease uses its local guard.
func ResolveID(s envlock.Spec) envlock.Spec {
	if s.Remote == nil {
		if _, ok := routes[envlock.SiteID(s.ID)]; ok {
			e := &environmentDocument{ID: s.ID, Lock: &s}
			bindCoordinator(e)
		}
	}
	if s.Remote == nil && s.Directory == "" {
		s.Directory = os.Getenv("DINGOFS_ENV_LOCK_DIR")
	}
	return s
}

// Only the secret location is configurable. Keep the environment inventory
// independent of the controller's checkout and private station files.
func credentialPath(name string) (string, error) {
	dir := os.Getenv("DINGOFS_CREDENTIALS_DIR")
	if dir == "" {
		dir = "/run/secrets"
	}
	if !filepath.IsAbs(dir) || filepath.Base(name) != name {
		return "", fmt.Errorf("expected an absolute credentials directory and a plain filename")
	}
	return filepath.Join(dir, name), nil
}
