package cases

import (
	"context"
	"crypto/sha256"
	"dingofs-test/internal/check"
	"dingofs-test/internal/executor"
	"encoding/hex"
	"fmt"
	"syscall"
	"time"
)

func CrashBoundary(id string) string {
	switch id {
	case "data.fsync_crash_recovery":
		return "fsync-close"
	case "data.fdatasync_open_crash_recovery":
		return "fdatasync-open"
	case "data.close_only_crash_diagnostic":
		return "close-only"
	case "data.open_unsynced_crash_diagnostic":
		return "open-unsynced"
	}
	return ""
}

func CrashDiagnosticBoundary(id string) string {
	b := CrashBoundary(id)
	if b == "fsync-close" || b == "fdatasync-open" {
		return ""
	}
	return b
}

func closeOnlyCrashDiagnostic(ctx context.Context, c *CaseContext) error {
	return runCrashDiagnostic(ctx, c, "close-only")
}
func openUnsyncedCrashDiagnostic(ctx context.Context, c *CaseContext) error {
	return runCrashDiagnostic(ctx, c, "open-unsynced")
}

func runCrashDiagnostic(ctx context.Context, c *CaseContext, boundary string) error {
	ctx, phaseErr := recoveryPhase(ctx, c, 0)
	if phaseErr != nil {
		return phaseErr
	}
	if c == nil || c.Client == nil || c.Checks == nil || c.Diagnostic == nil || c.PrepareRecovery == nil || c.Remount == nil || boundary == "open-unsynced" && c.WriterUnsynced == nil {
		return fmt.Errorf("managed crash diagnostic dependencies required")
	}
	window, err := visibilityWindow(c.ConsistencyWindow)
	if err != nil {
		return err
	}
	if c.ConsistencyContract != "close-to-open" && c.ConsistencyContract != "final-consistency" {
		return fmt.Errorf("crash diagnostic requires close-to-open contract")
	}
	d := c.Diagnostic
	d.Boundary, d.RetainNamespace = boundary, true
	data, err := check.Payload(c.Seed, c.paramString("filename", "payload"), 1, 0, c.paramSize("version_size", 16<<20))
	if err != nil {
		return err
	}
	d.ExpectedSize, d.ExpectedSHA256 = int64(len(data)), fmt.Sprintf("%x", sha256.Sum256(data))
	if err = c.PrepareRecovery(ctx); err != nil {
		return err
	}
	if err = c.Checks.Bool("ownership-prepared", true, true); err != nil {
		return err
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 1)
	if phaseErr != nil {
		return phaseErr
	}
	var written executor.OpResult
	if boundary == "open-unsynced" {
		written, err = c.WriterUnsynced.WriteFileOpen(ctx, c.paramString("filename", "payload"), data)
	} else {
		written, err = c.Client.WriteFile(ctx, c.paramString("filename", "payload"), data)
	}
	if err = operation("diagnostic write", written, err); err != nil {
		return err
	}
	if err = c.Checks.Length("writes-acknowledged", int64(len(data)), written.Bytes); err != nil {
		return err
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 2)
	if phaseErr != nil {
		return phaseErr
	}
	// No release, stat, read, or payload fsync is allowed before this callback.
	reader, replaced, err := c.Remount(ctx, data)
	if err != nil {
		return fmt.Errorf("diagnostic crash recovery: %w", err)
	}
	if err = c.Checks.Bool("client-restarted", true, replaced); err != nil {
		return err
	}
	ctx, phaseErr = recoveryPhase(ctx, c, 3)
	if phaseErr != nil {
		return phaseErr
	}
	cto, ok := reader.(CTOReader)
	metadata, metaOK := reader.(MetadataClient)
	eof, eofOK := reader.(BoundaryClient)
	if !ok || !metaOK || !eofOK {
		return fmt.Errorf("diagnostic reader capabilities missing")
	}
	started := time.Now()
	defer func() { d.Duration = time.Since(started) }()
	if c.ConsistencyContract == "final-consistency" {
		if err := waitFinalBoundary(ctx, started, window); err != nil {
			return err
		}
	}
	bounded, cancel := context.WithTimeout(ctx, window)
	defer cancel()
	round := executor.WithOperationTrace(bounded, "crash-diagnostic", 1, started)
	sha, n, result, err := cto.DigestFirstOpen(round, c.paramString("filename", "payload"))
	d.ReadSHA256, d.ReadSize, d.ReadErrno = sha, n, result.Errno
	if err != nil {
		return err
	}
	if result.Errno != 0 {
		d.Outcome = "READ_ERROR"
		if result.Errno == int(syscall.ENOENT) {
			d.Outcome = "MISSING"
		}
	} else {
		decoded, e := hex.DecodeString(sha)
		if e != nil || len(decoded) != sha256.Size || n < 0 {
			return fmt.Errorf("invalid successful diagnostic digest")
		}
		matches := n == int64(len(data)) && sha == d.ExpectedSHA256
		prefix := n <= int64(len(data)) && sha == fmt.Sprintf("%x", sha256.Sum256(data[:min(n, int64(len(data)))]))
		d.ContentMatches, d.PrefixMatches = &matches, &prefix
		switch {
		case matches:
			d.Outcome = "FULL"
		case n > int64(len(data)):
			d.Outcome = "OVERLONG"
		case n == 0 && prefix:
			d.Outcome = "EMPTY"
		case prefix:
			d.Outcome = "PARTIAL"
		default:
			d.Outcome = "OTHER_CONTENT"
		}
		meta, stat, e := metadata.Stat(round, c.paramString("filename", "payload"))
		d.MetadataErrno = &stat.Errno
		if e != nil {
			return e
		}
		if stat.Errno == 0 {
			d.MetadataSize, d.MetadataMtime, d.MetadataMode, d.MetadataIsDir = &meta.Size, &meta.ModTimeUnixNano, &meta.Mode, &meta.IsDir
		}
		_, tail, e := eof.ReadAt(round, c.paramString("filename", "payload"), n, 1)
		d.EOFErrno, d.EOFBytes = &tail.Errno, &tail.Bytes
		if e != nil {
			return e
		}
	}
	d.Completed = true
	return c.Checks.Bool("observation-recorded", true, true)
}
