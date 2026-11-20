package environment

import (
	"context"
	"dingofs-test/internal/configfile"
	"dingofs-test/internal/executor"
	"errors"
	"fmt"
	"time"
)

type Attached struct {
	Helper  string
	Timeout time.Duration
}

func (a Attached) Start(ctx context.Context, g GroupSpec, c ClientSpec) (Resource, error) {
	var configSnapshot *configfile.Snapshot
	if c.ConfigFile != "" {
		helper := c.RemoteHelper
		if helper == "" {
			helper = g.RemoteHelper
		}
		snapshot, err := executor.InspectConfigFile(ctx, a.Helper, executor.RemoteEndpoint{Host: c.Host, Helper: helper, Port: c.SSHPort, ConnectTimeout: c.SSHConnectTimeout, PasswordFile: c.SSHPasswordFile, Password: c.SSHPassword}, c.ConfigFile)
		if err != nil {
			return Resource{}, fmt.Errorf("%s configuration snapshot: %w", c.Role, err)
		}
		configSnapshot = &snapshot
	}
	helper := c.RemoteHelper
	if helper == "" {
		helper = g.RemoteHelper
	}
	s, err := executor.StartOnEndpoint(ctx, a.Helper, executor.RemoteEndpoint{Host: c.Host, Helper: helper, Port: c.SSHPort, ConnectTimeout: c.SSHConnectTimeout, PasswordFile: c.SSHPasswordFile, Password: c.SSHPassword}, executor.StartSpec{RunID: g.RunID, SessionID: g.SessionID, InstanceID: "prepare-" + c.Role, ActorID: c.Role, Mount: c.Mount, OutputDir: g.OutputDir, TestSubdir: g.TestSubdir, RequestTimeout: a.Timeout, ProbeOnly: true})
	if err != nil {
		return Resource{}, err
	}
	identity := s.Identity()
	r := Resource{ConfigFile: configSnapshot, Kind: "client", ID: g.SessionID + "-" + c.Role, Role: c.Role, Path: c.Mount, Host: c.Host, HostID: identity.HostID, MountID: identity.MountID, Identity: identity, Owned: false}
	cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	closeErr := s.Close(cleanup)
	if err := g.ValidateAttachedMount(identity); err != nil {
		return Resource{}, errors.Join(err, closeErr)
	}
	return r, closeErr
}
func (a Attached) Ready(ctx context.Context, r Resource) (Resource, error) { return r, ctx.Err() }
func (a Attached) Stop(ctx context.Context, r Resource) error {
	return fmt.Errorf("cannot stop borrowed attached client")
}
