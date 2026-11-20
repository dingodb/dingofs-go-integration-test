//go:build linux && amd64

package posix

import (
	"runtime"
	"syscall"
	"unsafe"
)

const sysRenameat2AMD64 = 316
const renameNoReplaceFlag = 1

// renameNoReplace 保证目标名在内核执行改名的时刻仍不存在。
func renameNoReplace(oldDirFD int, oldName string, newDirFD int, newName string) error {
	oldPath, err := syscall.BytePtrFromString(oldName)
	if err != nil {
		return err
	}
	newPath, err := syscall.BytePtrFromString(newName)
	if err != nil {
		return err
	}
	_, _, errno := syscall.Syscall6(sysRenameat2AMD64, uintptr(oldDirFD), uintptr(unsafe.Pointer(oldPath)), uintptr(newDirFD), uintptr(unsafe.Pointer(newPath)), renameNoReplaceFlag, 0)
	runtime.KeepAlive(oldPath)
	runtime.KeepAlive(newPath)
	if errno != 0 {
		return errno
	}
	return nil
}
