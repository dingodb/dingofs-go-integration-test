package control

import "context"

type WarmupResult struct {
	Filesystem, RequestID string
	Files, Bytes          int64
}
type TrashEntry struct {
	Filesystem, Bucket, Name string
	ParentInode, Inode       uint64
}

func (c *Controller) WarmupDirectory(context.Context, string) (WarmupResult, error) {
	return WarmupResult{}, CapabilityError("control.warmup")
}
func (c *Controller) WarmupFileList(context.Context, []string) (WarmupResult, error) {
	return WarmupResult{}, CapabilityError("control.warmup")
}
func (c *Controller) TrashList(context.Context, string) ([]TrashEntry, error) {
	return nil, CapabilityError("control.trash")
}
func (c *Controller) TrashRestore(context.Context, TrashEntry) (TrashEntry, error) {
	return TrashEntry{}, CapabilityError("control.trash")
}
