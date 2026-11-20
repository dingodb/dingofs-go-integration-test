package control

import "fmt"

// CapabilityError describes mismatches with the verified native dingo CLI.
// It is checked before creating clients or changing filesystem state.
func CapabilityError(capability string) error {
	switch capability {
	case "control.dirstat":
		return nil
	case "control.quota":
		return fmt.Errorf("dingo quota: current cases require byte-sized limits (4–8 KiB), but the verified CLI only accepts integer GiB; these cases are unsupported")
	case "control.warmup":
		return fmt.Errorf("dingo warmup: verified CLI does not provide the structured completion counters required by these cases")
	case "control.trash":
		return fmt.Errorf("dingo trash: verified CLI restores hour buckets, not individual entries; single-entry recovery cases are unsupported")
	default:
		return fmt.Errorf("unsupported filesystem management capability %q", capability)
	}
}
