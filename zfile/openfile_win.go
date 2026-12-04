//go:build windows
// +build windows

package zfile

import (
	"os"
)

// CreateFileNoFollow creates or truncates name for writing. Windows has no
// O_NOFOLLOW equivalent, so an existing symbolic link is rejected up front
// instead of being followed.
func CreateFileNoFollow(name string, perm os.FileMode) (*os.File, error) {
	if info, err := os.Lstat(name); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return nil, &os.PathError{Op: "open", Path: name, Err: os.ErrInvalid}
	}
	return os.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
}
