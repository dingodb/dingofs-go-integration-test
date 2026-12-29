package cachepath

// CacheClearEvidence records the disk cache eviction performed between two
// measured reads. The port identifies the managed client or leased member API.
type CacheClearEvidence struct {
	RestoredExpireS    uint64 `json:"restored_expire_s"`
	RestoredIntervalMS uint64 `json:"restored_interval_ms"`
	OriginalExpireS    uint64 `json:"original_expire_s"`
	OriginalIntervalMS uint64 `json:"original_interval_ms"`
	ExpireS            uint64 `json:"expire_s"`
	IntervalMS         uint64 `json:"interval_ms"`
	Port               int    `json:"port"`
	BeforeBytes        uint64 `json:"before_bytes"`
	AfterBytes         uint64 `json:"after_bytes"`
	FlagsRestored      bool   `json:"flags_restored"`
}

func (e CacheClearEvidence) Expired() bool {
	return e.Port >= 1024 && e.Port <= 65535 && e.BeforeBytes > 0 && e.AfterBytes == 0 && e.ExpireS == 1 && e.IntervalMS == 10 && e.FlagsRestored && e.OriginalExpireS == e.RestoredExpireS && e.OriginalIntervalMS == e.RestoredIntervalMS
}
