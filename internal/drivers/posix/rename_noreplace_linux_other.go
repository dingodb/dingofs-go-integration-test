//go:build linux && !amd64

package posix

import "syscall"

// 未实现原子 no-replace 的架构安全拒绝改名。
func renameNoReplace(int, string, int, string) error { return syscall.ENOTSUP }
