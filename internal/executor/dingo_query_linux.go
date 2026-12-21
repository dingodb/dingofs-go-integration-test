package executor

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Only tokens that pass unchanged through the remote login shell are accepted.
var queryToken = regexp.MustCompile(`^[A-Za-z0-9_.:@,/-]+$`)

// DingoQuery executes only the read operations used by the inventory probes.
// Neither the remote stderr nor the raw JSON belongs in failure diagnostics.
func DingoQuery(ctx context.Context, ep RemoteEndpoint, binary string, args []string) (string, error) {
	if ep.Host == "" || len(args) < 2 {
		return "", fmt.Errorf("missing remote query endpoint or arguments")
	}
	switch args[0] + " " + args[1] {
	case "fs list", "fs query", "mds status":
	case "cache member":
		if len(args) < 3 || args[2] != "list" {
			return "", fmt.Errorf("expected cache member list")
		}
	default:
		return "", fmt.Errorf("unsupported dingo query")
	}
	for _, arg := range args {
		if !queryToken.MatchString(arg) {
			return "", fmt.Errorf("invalid dingo query argument")
		}
	}
	ep.Helper = binary
	if binary == "" {
		return "", fmt.Errorf("missing remote dingo binary")
	}
	// As in deploymentCommand, reuse SSHCommand's validated authentication and transport.
	ssh, err := SSHCommand(ep, "--internal-helper")
	if err != nil {
		return "", err
	}
	argv := append(ssh.Args[1:len(ssh.Args)-1], args...)
	cmd := exec.CommandContext(ctx, ssh.Path, argv...)
	cmd.Env = ssh.Env
	cmd.WaitDelay = time.Second
	output := &capture{}
	cmd.Stdout = output
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", fmt.Errorf("remote dingo %s on %s failed: %w", strings.Join(args[:2], " "), ep.Host, err)
	}
	raw, over := output.value()
	if over {
		return "", fmt.Errorf("remote dingo response exceeds 1 MiB")
	}
	return raw, nil
}
