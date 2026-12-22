package filesystem

import (
	"context"
	"dingofs-test/internal/executor"
	"encoding/json"
	"fmt"
	"net"
	"slices"
	"strconv"
	"time"
)

// MDSReadiness records only the observed identity and the propagation delay.
// Never journal dingo responses: even a read-only query may return S3 keys.
type MDSReadiness struct {
	FSID      uint32   `json:"fs_id"`
	Online    []string `json:"online"`
	Pending   []string `json:"pending,omitempty"`
	Rounds    int      `json:"rounds"`
	ElapsedMS int64    `json:"elapsed_ms"`
}

// Read-only probes are bounded by both the caller's overall deadline and
// a short per-RPC budget. Do not expose command output or diagnostic text.
func (s *Session) probe(ctx context.Context, endpoint string, result any, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, min(s.spec.duration(), 4*time.Second))
	defer cancel()
	args = append(args, "--mdsaddr", endpoint, "--format", "json", "--rpctimeout", "2s", "--rpcretrytimes", "1")
	raw, err := s.query(ctx, args)
	var response struct {
		Error struct {
			Code *int `json:"code"`
		} `json:"error"`
		Result json.RawMessage `json:"result"`
	}
	if err != nil || json.Unmarshal([]byte(raw), &response) != nil || response.Error.Code == nil || *response.Error.Code != 0 || json.Unmarshal(response.Result, result) != nil {
		return fmt.Errorf("MDS %s %s %s probe failed", endpoint, args[0], args[1])
	}
	return nil
}

func (s *Session) onlineMDS(ctx context.Context) ([]string, error) {
	var status struct {
		Nodes []struct {
			Online   bool `json:"is_online"`
			Location struct {
				Host string `json:"host"`
				Port uint16 `json:"port"`
			} `json:"location"`
		} `json:"mdses"`
	}
	if err := s.probe(ctx, s.Evidence.MDS, &status, "mds", "status"); err != nil {
		return nil, err
	}
	var online []string
	for _, node := range status.Nodes {
		if !node.Online {
			continue
		}
		loc := node.Location
		if loc.Host == "" || loc.Port == 0 {
			return nil, fmt.Errorf("invalid online MDS address")
		}
		online = append(online, net.JoinHostPort(loc.Host, strconv.Itoa(int(loc.Port))))
	}
	if len(online) == 0 {
		return nil, fmt.Errorf("no online MDS returned by %s", s.Evidence.MDS)
	}
	slices.Sort(online)
	return slices.Compact(online), nil
}

func (s *Session) queryID(ctx context.Context, endpoint string, id uint32) (uint32, error) {
	return s.queryIdentity(ctx, endpoint, id, "", "")
}

func (s *Session) queryIdentity(ctx context.Context, endpoint string, id uint32, expectedS3, expectedBucket string) (uint32, error) {
	var result struct {
		FS struct {
			ID      uint32 `json:"fs_id"`
			Name    string `json:"fs_name"`
			Deleted bool   `json:"is_deleted"`
			Extra   struct {
				S3 struct {
					Endpoint string `json:"endpoint"`
					Bucket   string `json:"bucketname"`
				} `json:"s3_info"`
			} `json:"extra"`
		} `json:"fs_info"`
	}
	flag, value := "--fsname", s.Evidence.Name
	if id != 0 {
		flag, value = "--fsid", strconv.FormatUint(uint64(id), 10)
	}
	if err := s.probe(ctx, endpoint, &result, "fs", "query", flag, value); err != nil {
		return 0, err
	}
	if result.FS.ID == 0 || result.FS.Deleted || result.FS.Name != s.Evidence.Name || (id != 0 && result.FS.ID != id) {
		return 0, fmt.Errorf("unexpected filesystem identity at MDS %s", endpoint)
	}
	if expectedS3 != "" && (result.FS.Extra.S3.Endpoint != expectedS3 || result.FS.Extra.S3.Bucket != expectedBucket) {
		return 0, fmt.Errorf("unexpected filesystem object storage endpoint or bucket at MDS %s", endpoint)
	}
	return result.FS.ID, nil
}

// Listing or querying by name reads shared metadata. Querying by ID also
// requires the receiving MDS to have loaded the new filesystem locally.
// Only retry read-only readiness checks, never a test step or a create.
func (s *Session) waitForMDS(ctx context.Context) error {
	start := time.Now()
	r := &MDSReadiness{}
	s.Evidence.Readiness = r
	defer func() { r.ElapsedMS = time.Since(start).Milliseconds() }()
	var err error
	if r.FSID, err = s.queryID(ctx, s.Evidence.MDS, 0); err != nil {
		return err
	}
	if r.Online, err = s.onlineMDS(ctx); err != nil {
		return err
	}
	r.Pending = slices.Clone(r.Online)
	for len(r.Pending) > 0 {
		r.Rounds++
		r.Pending = slices.DeleteFunc(r.Pending, func(endpoint string) bool {
			if ctx.Err() != nil {
				return false
			}
			_, err := s.queryID(ctx, endpoint, r.FSID)
			return err == nil
		})
		if len(r.Pending) == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("filesystem %d not ready on MDS %v: %w", r.FSID, r.Pending, ctx.Err())
		case <-time.After(300 * time.Millisecond):
		}
	}
	return nil
}

// QueryOnlineMDS returns the addresses only. Never expose the dingo response in inspection output.
func QueryOnlineMDS(ctx context.Context, ep executor.RemoteEndpoint, binary, mds string) ([]string, error) {
	s := Session{spec: Spec{DingoBinary: binary, QueryEndpoint: ep}, Evidence: Evidence{MDS: mds}, command: executor.Command}
	return s.onlineMDS(ctx)
}

// QueryFilesystemID verifies a live named filesystem without exposing credentials.
func QueryFilesystemID(ctx context.Context, ep executor.RemoteEndpoint, binary, mds, name, expectedS3, expectedBucket string) (uint32, error) {
	s := Session{spec: Spec{DingoBinary: binary, QueryEndpoint: ep}, Evidence: Evidence{Name: name}, command: executor.Command}
	return s.queryIdentity(ctx, mds, 0, expectedS3, expectedBucket)
}
