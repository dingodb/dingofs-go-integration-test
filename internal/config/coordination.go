package config

import (
	"dingofs-test/internal/envlock"
	"dingofs-test/internal/executor"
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
	Name, Host string
	Port       int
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
	pin, pinned := routes[e.ID]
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
		e.Lock.Remote.Migration = e.Lock.Location()
		if ep.Password == "" && ep.PasswordFile == "" {
			e.Lock.Remote.Endpoint.PasswordFile = hostCredential(ep)
		}
	}
}

// Resolve optional credentials by exact SSH login and port. Never use an
// inventory alias alone to choose which server receives a password.
func hostCredential(ep executor.RemoteEndpoint) string {
	if ep.Host == "" || ep.Password != "" || ep.PasswordFile != "" {
		return ""
	}
	port := ep.Port
	if port == 0 {
		port = 22
	}
	path, err := credentialPath(fmt.Sprintf("%s-%d.password", ep.Host, port))
	if err != nil {
		return ""
	}
	if st, err := os.Lstat(path); err == nil && st.Mode().IsRegular() {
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
		if _, ok := routes[s.ID]; ok {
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
