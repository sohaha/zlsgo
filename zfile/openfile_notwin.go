//go:build !windows
// +build !windows

package zfile

import (
	"os"
	"syscall"
)

// CreateFileNoFollow creates or truncates name for writing. A symbolic link at
// the final path element is refused instead of followed, so the write cannot be
// redirected outside the directory the caller validated.
func CreateFileNoFollow(name string, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY|syscall.O_NOFOLLOW, perm)
}
