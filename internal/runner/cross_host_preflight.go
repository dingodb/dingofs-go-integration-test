package runner

import (
	"bytes"
	"context"
	"dingofs-test/internal/cases"
	"dingofs-test/internal/environment"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"errors"
	"fmt"
	"time"
)

type AccessRequirement string

const (
	AccessRead  AccessRequirement = "read"
	AccessWrite AccessRequirement = "write"
)

func crossHostAccessRequirement(requirements cases.ExecutionRequirements) AccessRequirement {
	if requirements.CrossClientAccess == cases.CrossClientWrite {
		return AccessWrite
	}
	return AccessRead
}

func accessOperationError(operation string, result executor.OpResult, transport error, detail string) error {
	message := fmt.Sprintf("cross-host access preflight %s: errno=%d%s", operation, result.Errno, detail)
	if transport != nil {
		return fmt.Errorf("%s: %w", message, transport)
	}
	return errors.New(message)
}

func groupCrossHostAccessRequirement(g environment.GroupSpec) AccessRequirement {
	requirement := AccessRead
	for _, id := range g.Cases {
		if testCase, ok := cases.Lookup(id); ok && crossHostAccessRequirement(testCase.Execution) == AccessWrite {
			return AccessWrite
		}
	}
	return requirement
}

func preflightCrossHostGroup(ctx context.Context, helper string, g environment.GroupSpec, identities map[string]executor.Identity, paths map[string]string, output string, timeout time.Duration) (evidence report.CrossHostAccessEvidence, err error) {
	client1, ok1 := identities["client1"]
	client2, ok2 := identities["client2"]
	if !ok1 || !ok2 || client1.HostID == client2.HostID {
		return evidence, nil
	}
	evidence = report.CrossHostAccessEvidence{GroupID: g.ID, Requirement: string(groupCrossHostAccessRequirement(g)), Status: "blocked", DirectoryMode: uint32(g.CrossHostDirectoryMode), FileMode: uint32(g.CrossHostFileMode)}
	configured := map[string]environment.ClientSpec{}
	for _, client := range g.Clients {
		configured[client.Role] = client
	}
	first, second := configured["client1"], configured["client2"]
	runID, sessionID, instanceID := ID(), ID(), ID()
	firstSpec := executor.StartSpec{RunID: runID, SessionID: sessionID, InstanceID: instanceID, ActorID: "client1", Mount: paths["client1"], OutputDir: output, TestSubdir: g.TestSubdir, RequestTimeout: timeout, ExpectedIdentity: &client1, ExpectedMountID: client1.MountID, CrossHost: true, CrossHostDirectoryMode: g.CrossHostDirectoryMode, CrossHostFileMode: g.CrossHostFileMode}
	secondSpec := executor.StartSpec{RunID: runID, SessionID: sessionID, InstanceID: instanceID, ActorID: "client2", Mount: paths["client2"], OutputDir: output, TestSubdir: g.TestSubdir, RequestTimeout: timeout, ExpectedIdentity: &client2, ExpectedMountID: client2.MountID, JoinExisting: true, CrossHost: true, CrossHostDirectoryMode: g.CrossHostDirectoryMode, CrossHostFileMode: g.CrossHostFileMode}
	secondSpec.AllowSharedMutation = evidence.Requirement == string(AccessWrite)
	writer, err := executor.StartOnEndpoint(ctx, helper, remoteEndpoint(g, first), firstSpec)
	if err != nil {
		evidence.Operation = "client1-start"
		return evidence, fmt.Errorf("cross-host access preflight: %w", err)
	}
	writerIdentity := writer.ProcessIdentity()
	evidence.Client1 = &writerIdentity
	reader, startErr := executor.StartOnEndpoint(ctx, helper, remoteEndpoint(g, second), secondSpec)
	if startErr != nil {
		evidence.Operation = "client2-start"
		clean, cancel := context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
		closeErr := writer.Close(clean)
		cancel()
		return evidence, errors.Join(fmt.Errorf("cross-host access preflight: %w", startErr), closeErr)
	}
	readerIdentity := reader.ProcessIdentity()
	evidence.Client2 = &readerIdentity
	probeEvidence, probeErr := probeCrossHostAccess(ctx, writer, reader, AccessRequirement(evidence.Requirement))
	evidence.Status, evidence.Operation, evidence.Errno = probeEvidence.Status, probeEvidence.Operation, probeEvidence.Errno
	clean, cancel := context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
	readerClose := reader.Close(clean)
	cancel()
	clean, cancel = context.WithTimeout(context.Background(), g.Lifecycle.WithDefaults().CleanupTimeout)
	writerClose := writer.Close(clean)
	cancel()
	return evidence, errors.Join(probeErr, readerClose, writerClose)
}

func probeCrossHostAccess(ctx context.Context, writer, reader cases.Client, requirement AccessRequirement) (evidence report.CrossHostAccessEvidence, err error) {
	evidence.Requirement = string(requirement)
	evidence.Status = "blocked"
	const writerPath = "access-probe-writer"
	const readerPath = "access-probe-reader"
	payload := []byte("dingofs-cross-host-access-probe")
	defer func() {
		var cleanupErrs []error
		if requirement == AccessWrite {
			result, removeErr := reader.Remove(context.Background(), readerPath)
			if removeErr != nil || result.Errno != 0 {
				cleanupErrs = append(cleanupErrs, accessOperationError("client2 cleanup", result, removeErr, ""))
			}
		}
		result, removeErr := writer.Remove(context.Background(), writerPath)
		if removeErr != nil || result.Errno != 0 {
			cleanupErrs = append(cleanupErrs, accessOperationError("client1 cleanup", result, removeErr, ""))
		}
		err = errors.Join(err, errors.Join(cleanupErrs...))
	}()
	result, transport := writer.WriteFile(ctx, writerPath, payload)
	if transport != nil || result.Errno != 0 {
		evidence.Operation, evidence.Errno = "client1-write", result.Errno
		return evidence, accessOperationError("client1 write", result, transport, "")
	}
	actual, result, transport := reader.ReadFile(ctx, writerPath)
	if transport != nil || result.Errno != 0 || !bytes.Equal(actual, payload) {
		evidence.Operation, evidence.Errno = "client2-read", result.Errno
		return evidence, accessOperationError("client2 read", result, transport, fmt.Sprintf(" content_match=%t", bytes.Equal(actual, payload)))
	}
	if requirement == AccessWrite {
		result, transport = reader.WriteFile(ctx, readerPath, payload)
		if transport != nil || result.Errno != 0 {
			evidence.Operation, evidence.Errno = "client2-write", result.Errno
			return evidence, accessOperationError("client2 write", result, transport, "")
		}
	}
	evidence.Status = "ready"
	return evidence, nil
}
