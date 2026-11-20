package control

import "context"

type Quota struct {
	Filesystem                                       string `json:"filesystem"`
	Path                                             string `json:"path"`
	CapacityLimit, InodeLimit, UsedBytes, UsedInodes int64
}

func (c *Controller) GetQuota(context.Context, string) (Quota, error) {
	return Quota{}, CapabilityError("control.quota")
}
func (c *Controller) SetFilesystemQuota(context.Context, int64, int64) (Quota, error) {
	return Quota{}, CapabilityError("control.quota")
}
func (c *Controller) SetDirectoryQuota(context.Context, string, int64, int64) (Quota, error) {
	return Quota{}, CapabilityError("control.quota")
}
func (c *Controller) ClearQuota(context.Context, string) (Quota, error) {
	return Quota{}, CapabilityError("control.quota")
}

// Native directory-stat repair changes derived counters only. No quota or
// filesystem configuration mutation is currently supported by this controller.
func (c *Controller) Restore(context.Context) error { return nil }
