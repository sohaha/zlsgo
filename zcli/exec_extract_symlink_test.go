package zcli

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func setupSymlinkEscape(t *testing.T) (dest string, outside string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks on Windows requires extra privileges")
	}

	tmp := t.TempDir()
	dest = filepath.Join(tmp, "dest")
	outside = filepath.Join(tmp, "outside")
	for _, dir := range []string{dest, outside} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q) error = %v", dir, err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(dest, "link")); err != nil {
		t.Fatalf("Symlink() error = %v", err)
	}

	return dest, outside
}

func TestHandleExecDownloadFileRejectsSymlinkEscapeTarGz(t *testing.T) {
	dest, outside := setupSymlinkEscape(t)

	archive := filepath.Join(t.TempDir(), "payload.tgz")
	writeExecTarGzArchive(t, archive, map[string]string{"link/pwned.txt": "poc"})

	err := handleExecDownloadFile(&ExecOptions{}, archive, dest)
	if err == nil {
		t.Fatal("handleExecDownloadFile() expected symlink escape error")
	}
	if _, statErr := os.Stat(filepath.Join(outside, "pwned.txt")); !os.IsNotExist(statErr) {
		t.Fatal("handleExecDownloadFile() wrote outside destination through symlink")
	}
}

func TestHandleExecDownloadFileRejectsSymlinkEscapeZip(t *testing.T) {
	dest, outside := setupSymlinkEscape(t)

	archive := filepath.Join(t.TempDir(), "payload.zip")
	writeExecZipArchive(t, archive, map[string]string{"link/pwned.txt": "poc"})

	err := handleExecDownloadFile(&ExecOptions{}, archive, dest)
	if err == nil {
		t.Fatal("handleExecDownloadFile() expected symlink escape error")
	}
	if _, statErr := os.Stat(filepath.Join(outside, "pwned.txt")); !os.IsNotExist(statErr) {
		t.Fatal("handleExecDownloadFile() wrote outside destination through symlink")
	}
}

func TestHandleExecDownloadFileRejectsSymlinkEscapeGz(t *testing.T) {
	dest, outside := setupSymlinkEscape(t)

	archive := filepath.Join(t.TempDir(), "payload.gz")
	writeExecGzipFile(t, archive, "poc")

	// BinFile 走目录内软链接，写入也必须被拒绝。
	err := handleExecDownloadFile(&ExecOptions{BinFile: "link/pwned.txt"}, archive, dest)
	if err == nil {
		t.Fatal("handleExecDownloadFile() expected symlink escape error")
	}
	if _, statErr := os.Stat(filepath.Join(outside, "pwned.txt")); !os.IsNotExist(statErr) {
		t.Fatal("handleExecDownloadFile() wrote outside destination through symlink")
	}
}
