package cachepath

// CacheClearEvidence records the local cache eviction performed between two
// measured reads. The port identifies the dedicated managed client's API.
type CacheClearEvidence struct {
	Port          int    `json:"port"`
	BeforeBytes   uint64 `json:"before_bytes"`
	AfterBytes    uint64 `json:"after_bytes"`
	FlagsRestored bool   `json:"flags_restored"`
}
