package report

type CacheBindingEvidence struct {
	ExpectedGroup string `json:"expected_group"`
	RenderedGroup string `json:"rendered_group"`
	MountID       uint64 `json:"mount_id"`
	HostID        string `json:"host_id"`
}
