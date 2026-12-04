package zfile

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// requireSymlinks skips on platforms where creating symbolic links needs extra
// privileges.
func requireSymlinks(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("creating symlinks on Windows requires extra privileges")
	}
}

func TestEnsureInsideExtractRoot(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "sub", "file.txt")

	if err := EnsureInsideExtractRoot(root, inside); err != nil {
		t.Fatalf("EnsureInsideExtractRoot(%q) error = %v", inside, err)
	}
	if err := EnsureInsideExtractRoot(root, filepath.Join(root, "..", "escape.txt")); err == nil {
		t.Fatal("EnsureInsideExtractRoot() expected traversal error")
	}
	if err := EnsureInsideExtractRoot(root, root); err != nil {
		t.Fatalf("EnsureInsideExtractRoot(root) error = %v", err)
	}
}

func TestEnsureInsideExtractRootRejectsSymlink(t *testing.T) {
	requireSymlinks(t)

	tmp := t.TempDir()
	root := filepath.Join(tmp, "root")
	outside := filepath.Join(tmp, "outside")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}

	err := EnsureInsideExtractRoot(root, filepath.Join(root, "link", "pwned.txt"))
	if err == nil {
		t.Fatal("EnsureInsideExtractRoot() expected symlink error")
	}
}

func TestGzDeCompressRejectsSymlinkEscape(t *testing.T) {
	requireSymlinks(t)

	tmp := t.TempDir()
	dest := filepath.Join(tmp, "dest")
	outside := filepath.Join(tmp, "outside")
	for _, dir := range []string{dest, outside} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// dest 内预先存在的符号链接，指向目标目录之外。
	if err := os.Symlink(outside, filepath.Join(dest, "link")); err != nil {
		t.Fatal(err)
	}

	archive := filepath.Join(tmp, "evil.tar.gz")
	buildEvilTarGz(t, archive, []archiveEntry{{"link/pwned.txt", "poc"}})

	if err := GzDeCompress(archive, dest); err == nil {
		t.Fatal("GzDeCompress() expected symlink escape error")
	}
	if _, err := os.Stat(filepath.Join(outside, "pwned.txt")); !os.IsNotExist(err) {
		t.Fatal("GzDeCompress() wrote outside destination through symlink")
	}
}

func TestZipDeCompressRejectsSymlinkEscape(t *testing.T) {
	requireSymlinks(t)

	tmp := t.TempDir()
	dest := filepath.Join(tmp, "dest")
	outside := filepath.Join(tmp, "outside")
	for _, dir := range []string{dest, outside} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(dest, "link")); err != nil {
		t.Fatal(err)
	}

	archive := filepath.Join(tmp, "evil.zip")
	buildEvilZip(t, archive, []archiveEntry{{"link/pwned.txt", "poc"}})

	if err := ZipDeCompress(archive, dest); err == nil {
		t.Fatal("ZipDeCompress() expected symlink escape error")
	}
	if _, err := os.Stat(filepath.Join(outside, "pwned.txt")); !os.IsNotExist(err) {
		t.Fatal("ZipDeCompress() wrote outside destination through symlink")
	}
}

// dest 本身是符号链接时，内容写入链接指向的真实目录，而不是被拒绝。
func TestZipDeCompressFollowsSymlinkDestination(t *testing.T) {
	requireSymlinks(t)

	tmp := t.TempDir()
	realDest := filepath.Join(tmp, "real")
	if err := os.MkdirAll(realDest, 0o755); err != nil {
		t.Fatal(err)
	}
	linkDest := filepath.Join(tmp, "link-dest")
	if err := os.Symlink(realDest, linkDest); err != nil {
		t.Fatal(err)
	}

	archive := filepath.Join(tmp, "payload.zip")
	buildEvilZip(t, archive, []archiveEntry{{"ok.txt", "ok"}})

	if err := ZipDeCompress(archive, linkDest); err != nil {
		t.Fatalf("ZipDeCompress() error = %v", err)
	}
	if !FileExist(filepath.Join(realDest, "ok.txt")) {
		t.Fatal("ZipDeCompress() did not write into the symlink destination")
	}
}

// 正常压缩解压往返不受影响。
func TestExtractRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "src")
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "sub", "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}

	tarGz := filepath.Join(tmp, "out.tar.gz")
	if err := GzCompress(src, tarGz); err != nil {
		t.Fatal(err)
	}
	tarDest := filepath.Join(tmp, "tar-dest")
	if err := GzDeCompress(tarGz, tarDest); err != nil {
		t.Fatalf("GzDeCompress() error = %v", err)
	}
	if !FileExist(filepath.Join(tarDest, "sub", "b.txt")) {
		t.Fatal("GzDeCompress() lost sub/b.txt")
	}

	zipFile := filepath.Join(tmp, "out.zip")
	if err := ZipCompress(src, zipFile); err != nil {
		t.Fatal(err)
	}
	zipDest := filepath.Join(tmp, "zip-dest")
	if err := ZipDeCompress(zipFile, zipDest); err != nil {
		t.Fatalf("ZipDeCompress() error = %v", err)
	}
	if !FileExist(filepath.Join(zipDest, "sub", "b.txt")) {
		t.Fatal("ZipDeCompress() lost sub/b.txt")
	}
}
