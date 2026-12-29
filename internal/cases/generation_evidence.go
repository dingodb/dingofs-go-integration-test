package cases

import (
	"crypto/sha256"
	"fmt"
	"strconv"

	"dingofs-test/internal/check"
	"dingofs-test/internal/report"
)

// VerifyGenerationSamples replays the sampled version history from the
// compiled parameters and workload seed. An early deviation is diagnostic,
// but dropping it or replacing it with a later successful read is not.
func VerifyGenerationSamples(tc Case, result report.CaseResult) error {
	p := tc.Definition.Parameters
	count, err := strconv.Atoi(p["iterations"])
	samples := result.Observations
	window := tc.PublicationWindow()
	if err != nil || count < 5 || count > 100 || len(samples) != 2*count+3 || result.PublicationWindow != window || window <= 0 {
		return fmt.Errorf("invalid generation count, samples or publication window")
	}
	size, err := parseParameterSize(p["version_size"])
	if err != nil {
		return err
	}
	shrink, err := parseParameterSize(p["shrink_size"])
	if err != nil || shrink >= size {
		return fmt.Errorf("invalid generation shrink size")
	}
	name := p["filename"]
	var data []byte
	validFinal := func(s report.VisibilityObservation, phase, digest string, size int) bool {
		return s.Phase == phase && s.Attempt == 1 && s.PhaseStartedUnixNano > 0 &&
			s.RoundStartedElapsed >= window && s.Elapsed >= s.RoundStartedElapsed &&
			s.Errno == 0 && s.Digest == digest && s.Length == size && s.MetadataSize == int64(size) &&
			s.ObservedInode != 0 && s.ObservedInode == s.ExpectedInode
	}
	var previous uint64
	for i := 0; i <= count; i++ {
		generation := i
		if i%5 == 3 {
			generation--
		}
		data, err = check.Payload(result.WorkloadSeed, name, uint64(generation), 0, size)
		if err != nil {
			return err
		}
		switch i % 5 {
		case 1:
			// The prefix is from this generation, the suffix from the
			// previous replacement (or from the original publication).
			offset := min(size, 4096)
			tail, err := check.Payload(result.WorkloadSeed, name, uint64(i-1), uint64(offset), size-offset)
			if err != nil {
				return err
			}
			copy(data[offset:], tail)
		case 3:
			data = data[:shrink]
		}
		phase := fmt.Sprintf("g%02d", i)
		digest := fmt.Sprintf("%x", sha256.Sum256(data))
		final := samples[2*i]
		if !validFinal(final, phase, digest, len(data)) {
			return fmt.Errorf("invalid final generation evidence %s", phase)
		}
		if i > 0 {
			first := samples[2*i-1]
			mismatch := first.Errno != 0 || first.Length != len(data) || first.Digest != digest
			marked := len(first.PathMismatches) == 1 && first.PathMismatches[0] == name
			inWindow := first.PhaseStartedUnixNano == final.PhaseStartedUnixNano &&
				first.RoundStartedElapsed >= 0 && first.RoundStartedElapsed < window &&
				first.Elapsed >= first.RoundStartedElapsed && first.Elapsed <= final.RoundStartedElapsed
			if first.Phase != phase+"-first" || first.ActorID != "client2" || first.Attempt != 1 || !inWindow ||
				first.ExpectedDigest != digest || first.ExpectedLength != len(data) ||
				marked != mismatch || !marked && len(first.PathMismatches) > 0 {
				return fmt.Errorf("invalid immediate generation evidence %s", phase)
			}
			if (previous != final.ObservedInode) != (i%5 == 4 || i%5 == 0) {
				return fmt.Errorf("unexpected generation identity %s", phase)
			}
		}
		previous = final.ObservedInode
	}
	last := samples[2*count]
	for i, phase := range []string{"cold-final", "hot-after-remount"} {
		actual := samples[2*count+1+i]
		if !validFinal(actual, phase, last.Digest, last.Length) || actual.ObservedInode != previous {
			return fmt.Errorf("invalid terminal generation evidence %s", phase)
		}
	}
	return nil
}
