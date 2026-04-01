package fileutils

import (
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FileInfo holds metadata about a file.
type FileInfo struct {
	Path    string
	Name    string
	Ext     string
	Size    int64
	IsDir   bool
}

// Walk recursively walks dir and returns all files matching the given glob pattern.
// If pattern is empty, all files are returned.
func Walk(dir string, pattern string) ([]FileInfo, error) {
	var results []FileInfo

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if pattern != "" {
			matched, merr := filepath.Match(pattern, filepath.Base(path))
			if merr != nil {
				return merr
			}
			if !matched {
				return nil
			}
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		results = append(results, FileInfo{
			Path:  path,
			Name:  d.Name(),
			Ext:   strings.ToLower(filepath.Ext(d.Name())),
			Size:  info.Size(),
			IsDir: false,
		})
		return nil
	})

	return results, err
}

// Glob returns files in dir matching the glob pattern.
func Glob(dir, pattern string) ([]string, error) {
	return filepath.Glob(filepath.Join(dir, pattern))
}

// TotalSize returns the total size in bytes of all given file paths.
func TotalSize(paths []string) (int64, error) {
	var total int64
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return 0, fmt.Errorf("stat %s: %w", p, err)
		}
		total += info.Size()
	}
	return total, nil
}

// MD5Sum computes the MD5 checksum of a file.
func MD5Sum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("hashing %s: %w", path, err)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// SHA256Sum computes the SHA-256 checksum of a file.
func SHA256Sum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("hashing %s: %w", path, err)
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// EnsureDir creates dir and all parents if they do not exist.
func EnsureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

// SortBySize sorts FileInfo entries by size, largest first.
func SortBySize(files []FileInfo) {
	sort.Slice(files, func(i, j int) bool {
		return files[i].Size > files[j].Size
	})
}

// FilterByExtension returns only those files whose extension matches one of the given extensions.
// Extensions should include the leading dot (e.g. ".csv", ".json").
func FilterByExtension(files []FileInfo, exts []string) []FileInfo {
	extSet := make(map[string]struct{}, len(exts))
	for _, e := range exts {
		extSet[strings.ToLower(e)] = struct{}{}
	}
	var out []FileInfo
	for _, f := range files {
		if _, ok := extSet[f.Ext]; ok {
			out = append(out, f)
		}
	}
	return out
}

// HumanSize formats bytes as a human-readable string (e.g. "1.5 MB").
func HumanSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
