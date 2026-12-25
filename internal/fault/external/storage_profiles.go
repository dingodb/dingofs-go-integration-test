package external

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"slices"
	"strings"
	"time"

	"dingofs-test/internal/filesystem"
)

// These are existing, dedicated volumes. Never create a volume by falling
// back to the reference project's default credentials or storage endpoint.
type storageProfile struct {
	Name, Endpoint, Bucket string
	ID                     uint32
}

const minio79 = "http://10.220.32.18:9198"
const proxyControl = "http://127.0.0.1:18085"

var minioProfiles = map[string]storageProfile{
	"s3_fault":               {"dingofs-minio-bj-79-proxy-auto", "http://10.225.10.248:18084", "dingofs", 10058},
	"s3_dns_fault":           {"dingofs-minio-bj-79-dns-auto", "http://minio-bj.dingofs.test:9198", "dingofs", 10060},
	"s3_invalid_credentials": {"dingofs-minio-bj-79-invalid-credentials-auto", minio79, "dingofs", 10062},
	"s3_missing_bucket":      {"dingofs-minio-bj-79-missing-bucket-auto", minio79, "dingofs-external-chaos-missing-bucket", 10064},
}

func (e environment) profiles() map[string]storageProfile {
	if e.Minio.S3.Endpoint == minio79 {
		return minioProfiles
	}
	return nil
}
func (p Plan) storage() (storageProfile, bool) {
	if p.s3Integrity() {
		v, ok := p.env.profiles()["s3_fault"]
		return v, ok
	}
	if p.Reference == nil {
		return storageProfile{}, false
	}
	profile, ok := p.env.profiles()[p.Reference.FilesystemProfile]
	return profile, ok
}
func (p Plan) verifyStorage(ctx context.Context) error {
	s, ok := p.storage()
	if !ok {
		return nil
	}
	for _, n := range p.env.Nodes {
		id, err := filesystem.QueryFilesystemID(ctx, p.env.endpoint(p.env.Nodes[2].Host), p.env.Dingo, n.MDS, s.Name, s.Endpoint, s.Bucket)
		if err != nil {
			return err
		}
		if id != s.ID {
			return fmt.Errorf("unexpected volume ID for %s", s.Name)
		}
	}
	return nil
}

// The proxy admin listener is private to env79. The loopback forwarding
// exists only under the cluster lock. Data goes directly via the test volume.
func openControl(ctx context.Context, plans []Plan, recovering bool) (func(), error) {
	need := slices.ContainsFunc(plans, func(p Plan) bool {
		return (p.s3Integrity() || p.Reference != nil && p.Reference.FilesystemProfile == "s3_fault") && p.Blocked == ""
	})
	if !need {
		return func() {}, nil
	}
	e := plans[0].env
	if e.Minio.S3.Endpoint != minio79 || e.Nodes[0].Host != "10.220.70.79" || e.identity == "" || e.knownHosts == "" {
		return nil, fmt.Errorf("expected pinned SSH identity and known hosts for MinIO fault control")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:18085")
	if err != nil {
		return nil, fmt.Errorf("local MinIO proxy control port busy")
	}
	listener.Close()
	// Keep control available to finalizers even when the workload is cancelled.
	cmd := exec.Command("ssh", "-N", "-F", "/dev/null", "-o", "ExitOnForwardFailure=yes", "-o", "BatchMode=yes", "-o", "IdentitiesOnly=yes", "-o", "StrictHostKeyChecking=yes", "-o", "UserKnownHostsFile="+e.knownHosts, "-o", "ConnectTimeout=8", "-o", "ServerAliveInterval=20", "-i", e.identity, "-L", "127.0.0.1:18085:10.225.10.248:18085", e.SSHUser+"@"+e.Nodes[0].Host)
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	stop := func() { _ = cmd.Process.Kill(); <-done }
	client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	deadline, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	for {
		select {
		case <-done:
			return nil, fmt.Errorf("MinIO proxy SSH control exited")
		case <-deadline.Done():
			stop()
			return nil, fmt.Errorf("MinIO proxy health unavailable")
		case <-time.After(300 * time.Millisecond):
			req, _ := http.NewRequestWithContext(deadline, http.MethodGet, proxyControl+"/health", nil)
			res, err := client.Do(req)
			if err != nil {
				continue
			}
			var health struct {
				IntegrityVersion int `json:"integrity_version"`
				Status           string
				Upstreams        []string
				Rule             any
			}
			err = json.NewDecoder(res.Body).Decode(&health)
			res.Body.Close()
			if err != nil || res.StatusCode != 200 || health.Status != "ok" || !slices.Equal(health.Upstreams, []string{minio79}) || (!recovering && health.Rule != nil) {
				stop()
				return nil, fmt.Errorf("unexpected MinIO upstream, unavailable proxy or existing rule")
			}
			if !recovering && health.IntegrityVersion != 1 && slices.ContainsFunc(plans, func(p Plan) bool {
				return strings.HasPrefix(p.ID, "TC-FAULT-INTEGRITY-") && (p.s3Integrity() || p.Reference != nil && p.Reference.FilesystemProfile == "s3_fault")
			}) {
				stop()
				return nil, fmt.Errorf("env79 S3 proxy requires integrity_version=1")
			}
			return stop, nil
		}
	}
}
