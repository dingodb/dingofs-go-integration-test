package external

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"time"

	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/filesystem"
)

func (e environment) endpoint(host string) executor.RemoteEndpoint {
	return executor.RemoteEndpoint{Host: e.SSHUser + "@" + host, IdentityFile: e.identity, KnownHostsFile: e.knownHosts}
}

var errStorage = errors.New("object storage endpoint unreachable or unhealthy")

// SSHCommand validates each path against the executor's remote path grammar.
// Use shell tests only, without deploying a helper or reading the config.
func (e environment) probeClient(ctx context.Context, n node) error {
	ep := e.endpoint(n.Host)
	for _, path := range []string{e.Dingo, e.ClientBinary, e.ClientConfig} {
		ep.Helper = path
		if _, err := executor.SSHCommand(ep, "--internal-helper"); err != nil {
			return err
		}
	}
	ssh, err := executor.SSHCommand(ep, "--internal-helper")
	if err != nil {
		return err
	}
	probe := fmt.Sprintf("test -x %s && test -x %s && test -r %s && test -c /dev/fuse && test -r /dev/fuse && test -w /dev/fuse", e.Dingo, e.ClientBinary, e.ClientConfig)
	// The URL is pinned by load. No credentials, redirects, proxy environment
	// or response bodies. A private bucket may legitimately return 403.
	probe += fmt.Sprintf(` || exit 1
code=$(curl -q --noproxy '*' --head --silent --max-time 6 --connect-timeout 4 -o /dev/null -w '%%{http_code}' '%s/%s/') || exit 20
case "$code" in 2??|401|403) exit 0;; *) exit 20;; esac`, e.Minio.S3.Endpoint, e.Minio.S3.Bucket)
	args := append(ssh.Args[1:len(ssh.Args)-2], probe)
	cmd := exec.CommandContext(ctx, ssh.Path, args...)
	cmd.Env = ssh.Env
	cmd.WaitDelay = time.Second
	if err = cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("SSH probe on %s: %w", n.Host, ctx.Err())
		}
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 20 {
			return fmt.Errorf("%s from %s: %w (check curl, DNS and HTTP)", e.Minio.S3.Endpoint, n.Host, errStorage)
		}
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 255 {
			return fmt.Errorf("SSH failed on %s, check host key and SSH identity", n.Host)
		}
		return fmt.Errorf("check dingo, client executable, configuration and FUSE access on %s: %w", n.Host, err)
	}
	return nil
}

type Inspection struct {
	Environment          string
	Clients, MDS         []string
	Filesystem           string
	FilesystemID         uint32
	StorageReachable     []string
	S3Endpoint, S3Bucket string
	Cache                *cachegroup.Snapshot
	ChaosReady           []string
	Deferred             []string `json:",omitempty"`
}

func (e environment) inspect(ctx context.Context, cache bool) (Inspection, error) {
	result := Inspection{Environment: e.ID, Filesystem: e.Filesystem, S3Endpoint: e.Minio.S3.Endpoint, S3Bucket: e.Minio.S3.Bucket}
	// The third node is outside the injected network link and cache target.
	// Keep short MDS RPC budgets independent of slow SSH logins to client 2.
	observer := e.endpoint(e.Nodes[2].Host)
	var failures []error
	for _, n := range e.Nodes {
		bounded, cancel := context.WithTimeout(ctx, 45*time.Second)
		err := e.probeClient(bounded, n)
		cancel()
		if err != nil {
			failures = append(failures, err)
			if !errors.Is(err, errStorage) {
				continue
			}
		} else {
			result.StorageReachable = append(result.StorageReachable, n.Host)
		}
		result.Clients = append(result.Clients, n.Host)
		online, err := filesystem.QueryOnlineMDS(ctx, observer, e.Dingo, n.MDS)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		for _, peer := range e.Nodes {
			if !slices.Contains(online, peer.MDS) {
				failures = append(failures, fmt.Errorf("MDS %s not online from %s", peer.MDS, observer.Host))
			}
		}
		id, err := filesystem.QueryFilesystemID(ctx, observer, e.Dingo, n.MDS, e.Filesystem, e.Minio.S3.Endpoint, e.Minio.S3.Bucket)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if result.FilesystemID != 0 && result.FilesystemID != id {
			failures = append(failures, fmt.Errorf("different filesystem ID on %s", n.Host))
			continue
		}
		result.FilesystemID = id
		result.MDS = append(result.MDS, n.MDS)
	}
	if cache {
		spec := cachegroup.Spec{Name: e.CacheGroup, DingoBinary: e.Dingo, QueryEndpoint: observer}
		snap, err := cachegroup.Query(ctx, spec, e.Nodes[1].MDS, false)
		if err != nil {
			failures = append(failures, err)
		} else {
			result.Cache = &snap
			if !e.membersReady(snap.Members, false) {
				failures = append(failures, fmt.Errorf("expected original three online members of %s", e.CacheGroup))
			}
		}
	}
	return result, errors.Join(failures...)
}

func Precheck(ctx context.Context, plans []Plan) (Inspection, error) {
	if len(plans) == 0 {
		return Inspection{}, fmt.Errorf("missing selected fault plans")
	}
	c := plans[0].client("")
	lock, err := c.lock()
	if err != nil {
		return Inspection{}, err
	}
	defer lock.Close()
	stop, err := openControl(ctx, plans, false)
	if err != nil {
		return Inspection{}, err
	}
	defer stop()
	return c.inspectPlans(ctx, plans)
}

func (c *client) inspectPlans(ctx context.Context, plans []Plan) (Inspection, error) {
	for _, p := range plans {
		if err := p.checkReference(); err != nil {
			return Inspection{}, err
		}
	}
	if err := c.idle(ctx); err != nil {
		return Inspection{}, err
	}
	result, err := c.env.inspect(ctx, slices.ContainsFunc(plans, func(p Plan) bool { return p.Plan != metadataPlan && !p.integrity() }))
	if len(result.Clients) != len(c.env.Nodes) {
		return result, err
	}
	failures := []error{err}
	for _, p := range plans {
		c.scenario = p.Case
		if err = c.precheckPlan(ctx, p); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", p.ID, err))
			continue
		}
		if p.runtimeTarget() {
			result.Deferred = append(result.Deferred, p.ID)
		} else {
			result.ChaosReady = append(result.ChaosReady, p.ID)
		}
	}
	return result, errors.Join(failures...)
}
