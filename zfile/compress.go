package zfile

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// GzCompress compresses a directory or file into a tar.gz archive.
// It preserves the directory structure relative to the source path.
func GzCompress(currentPath, dest string) (err error) {
	dest = RealPath(dest)
	var d *os.File
	d, err = os.Create(dest)
	if err != nil {
		return
	}

	defer d.Close()
	gw := gzip.NewWriter(d)
	defer gw.Close()
	tw := tar.NewWriter(gw)
	defer tw.Close()
	currentPath = RealPath(currentPath, true)
	err = walkFile(currentPath, dest, func(path string, info *os.FileInfo) error {
		header, err := tar.FileInfoHeader(*info, "")
		if err != nil {
			return err
		}
		header.Name = strings.Replace(path, currentPath, "", -1)
		err = tw.WriteHeader(header)
		if err != nil {
			return err
		}
		var file *os.File
		file, err = os.Open(path)
		if err != nil {
			return err
		}
		_, err = io.Copy(tw, file)
		file.Close()
		return err
	})
	return
}

// walkFile is an internal helper function that traverses a directory structure
// and applies the provided writer function to each file encountered.
func walkFile(currentPath string, dest string, writer func(path string, info *os.FileInfo) error) error {
	return filepath.Walk(currentPath,
		func(path string, info os.FileInfo, err error) error {
			path = RealPath(path)
			if info == nil || err != nil {
				return err
			}
			if info.IsDir() || path == dest {
				return nil
			}

			return writer(path, &info)
		})
}

// GzDeCompress extracts a tar.gz archive to the specified destination directory.
// It preserves the original directory structure and file permissions.
func GzDeCompress(tarFile, dest string) error {
	dest, err := ExtractRoot(RealPath(dest, true))
	if err != nil {
		return err
	}
	tarFile = RealPath(tarFile)
	srcFile, err := os.Open(tarFile)
	if err != nil {
		return err
	}
	defer srcFile.Close()
	gr, err := gzip.NewReader(srcFile)
	if err != nil {
		return err
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err != nil {
			if err == io.EOF {
				break
			} else {
				return err
			}
		}
		i := hdr.FileInfo()
		filename, err := safeExtractPath(dest, hdr.Name)
		if err != nil {
			return err
		}
		if err := EnsureInsideExtractRoot(dest, filename); err != nil {
			return err
		}
		if i.IsDir() {
			_ = createDir(filename, i.Mode())
		} else {
			file, err := createFile(filename)
			if err != nil {
				return err
			}
			_, err = io.Copy(file, tr)
			_ = file.Close()
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// ZipCompress compresses a directory or file into a zip archive.
// It preserves the directory structure relative to the source path.
func ZipCompress(currentPath, dest string) (err error) {
	dest = RealPath(dest)
	var d *os.File
	d, err = os.Create(dest)
	if err != nil {
		return
	}

	defer d.Close()

	tw := zip.NewWriter(d)
	defer tw.Close()

	currentPath = RealPath(currentPath, true)
	err = walkFile(currentPath, dest, func(path string, info *os.FileInfo) error {
		header, err := zip.FileInfoHeader(*info)
		if err != nil {
			return err
		}
		header.Name = strings.Replace(path, currentPath, "", -1)
		writer, err := tw.CreateHeader(header)
		if err != nil {
			return err
		}
		var file *os.File
		file, err = os.Open(path)
		if err != nil {
			return err
		}
		_, err = io.Copy(writer, file)
		_ = file.Close()
		return err
	})
	return err
}

// ZipDeCompress extracts a zip archive to the specified destination directory.
// It preserves the original directory structure and file permissions.
func ZipDeCompress(zipFile, dest string) error {
	dest, err := ExtractRoot(RealPath(dest, true))
	if err != nil {
		return err
	}
	zipFile = RealPath(zipFile)
	reader, err := zip.OpenReader(zipFile)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, file := range reader.File {
		rc, err := file.Open()
		if err != nil {
			return err
		}
		filename, err := safeExtractPath(dest, file.Name)
		if err != nil {
			_ = rc.Close()
			return err
		}
		if err := EnsureInsideExtractRoot(dest, filename); err != nil {
			_ = rc.Close()
			return err
		}
		if file.FileInfo().IsDir() {
			_ = createDir(filename, file.FileInfo().Mode())
			continue
		}
		w, err := createFile(filename)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, err = io.Copy(w, rc)
		_ = w.Close()
		_ = rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// safeExtractPath validates an archive entry name and returns the path where
// it must be written, guaranteeing the result stays inside dest. Entries using
// ".." components or absolute paths are rejected to prevent Zip Slip attacks.
func safeExtractPath(dest, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("archive entry name is empty")
	}
	if filepath.IsAbs(name) || strings.HasPrefix(name, "/") || strings.HasPrefix(name, "\\") {
		return "", fmt.Errorf("archive entry with absolute path not allowed: %s", name)
	}
	cleanDir := filepath.Clean(dest)
	target := filepath.Join(cleanDir, filepath.Clean(name))
	relative, err := filepath.Rel(cleanDir, target)
	if err != nil {
		return "", fmt.Errorf("invalid archive entry path: %s", name)
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("archive entry escapes destination: %s", name)
	}
	return target, nil
}

// ExtractRoot resolves dest to its real path, so the extraction root cannot be
// redirected by a symbolic link. Components that do not exist yet are resolved
// from their nearest existing ancestor.
func ExtractRoot(dest string) (string, error) {
	cleaned := filepath.Clean(dest)
	real, err := filepath.EvalSymlinks(cleaned)
	if err == nil {
		return real, nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}
	parent := filepath.Dir(cleaned)
	if parent == cleaned {
		return cleaned, nil
	}
	realParent, err := ExtractRoot(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(realParent, filepath.Base(cleaned)), nil
}

// EnsureInsideExtractRoot rejects targets that leave root, either through ".."
// or through a symbolic link already on the way to them. Callers run it for
// every archive entry before writing, so a link left inside root by a previous
// entry or by the application cannot redirect the write outside of it.
func EnsureInsideExtractRoot(root, target string) error {
	cleanRoot := filepath.Clean(root)
	relative, err := filepath.Rel(cleanRoot, filepath.Clean(target))
	if err != nil {
		return fmt.Errorf("invalid extraction path: %s", target)
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return fmt.Errorf("extraction path escapes destination: %s", target)
	}
	if relative == "." {
		return nil
	}
	current := cleanRoot
	for _, part := range strings.Split(relative, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, statErr := os.Lstat(current)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				return nil
			}
			return statErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("extraction path traverses symlink: %s", target)
		}
	}
	return nil
}

// createDir creates a directory with the specified permissions.
// If the permission is 0, it defaults to 0755.
func createDir(dir string, perm os.FileMode) error {
	if perm == 0 {
		perm = 0o755
	}
	return os.MkdirAll(dir, perm)
}

// createFile creates a new file and ensures its parent directory exists.
// If the parent directory doesn't exist, it will be created with default permissions.
func createFile(name string) (*os.File, error) {
	dir := filepath.Dir(name)
	if !DirExist(dir) {
		err := createDir(dir, 0)
		if err != nil {
			return nil, err
		}
	}

	return CreateFileNoFollow(name, 0o666)
}
