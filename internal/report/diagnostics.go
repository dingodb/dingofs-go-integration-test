package report

import "time"

// CrashDiagnostic records observations rather than a persistence guarantee.
// Optional metadata/EOF fields remain absent when no successful digest exists.
type CrashDiagnostic struct {
	Boundary        string        `json:"boundary"`
	Completed       bool          `json:"completed"`
	Outcome         string        `json:"outcome,omitempty"`
	ExpectedSize    int64         `json:"expected_size"`
	ExpectedSHA256  string        `json:"expected_sha256,omitempty"`
	ReadSize        int64         `json:"read_size"`
	ReadSHA256      string        `json:"read_sha256,omitempty"`
	ReadErrno       int           `json:"read_errno"`
	ContentMatches  *bool         `json:"content_matches,omitempty"`
	PrefixMatches   *bool         `json:"prefix_matches,omitempty"`
	MetadataSize    *int64        `json:"metadata_size,omitempty"`
	MetadataMtime   *int64        `json:"metadata_mtime,omitempty"`
	MetadataMode    *uint32       `json:"metadata_mode,omitempty"`
	MetadataIsDir   *bool         `json:"metadata_is_dir,omitempty"`
	MetadataErrno   *int          `json:"metadata_errno,omitempty"`
	EOFBytes        *int64        `json:"eof_bytes,omitempty"`
	EOFErrno        *int          `json:"eof_errno,omitempty"`
	Duration        time.Duration `json:"duration"`
	RetainNamespace bool          `json:"retain_namespace"`
}

type DiagnosticSummary struct {
	Total      int            `json:"total"`
	Observed   int            `json:"observed"`
	Errors     int            `json:"errors"`
	Incomplete int            `json:"incomplete"`
	Outcomes   map[string]int `json:"outcomes"`
}

func (r Report) SummarizeDiagnostics() *DiagnosticSummary {
	var summary *DiagnosticSummary
	for _, c := range r.Cases {
		if c.Diagnostic == nil {
			continue
		}
		if summary == nil {
			summary = &DiagnosticSummary{Outcomes: map[string]int{}}
		}
		summary.Total++
		switch c.Status {
		case Observed:
			summary.Observed++
		case Error:
			summary.Errors++
		default:
			summary.Incomplete++
		}
		if c.Status == Observed && c.Diagnostic.Completed {
			summary.Outcomes[c.Diagnostic.Outcome]++
		}
	}
	return summary
}
