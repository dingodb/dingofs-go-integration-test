package configfile

import "fmt"

// Retention is opt-in. Durations are measured from verified teardown.
type Retention struct {
	SuccessDays int  `yaml:"success_days" json:"success_days"`
	FailureDays int  `yaml:"failure_days" json:"failure_days"`
	ClearCache  bool `yaml:"clear_success_cache" json:"clear_success_cache"`
	Automatic   bool `yaml:"automatic" json:"automatic"`
}

func (p Retention) Validate() error {
	if p.SuccessDays < 1 || p.FailureDays < p.SuccessDays || p.FailureDays > 3650 {
		return fmt.Errorf("retention requires 1 <= success_days <= failure_days <= 3650")
	}
	return nil
}
