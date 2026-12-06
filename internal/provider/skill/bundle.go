package skill

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

// The limits and path rules heimdall's skill_bundle applies to an upload.
const (
	skillFile = "SKILL.md"
	maxFiles  = 512
	maxBytes  = 16 * 1024 * 1024
)

var (
	segmentRE = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	// hush.skills._JUNK_RE, which heimdall drops uploaded files by.
	junkRE = regexp.MustCompile(`(?i)(^|[/\\])(\.git|__pycache__)([/\\]|$)` +
		`|(^|[/\\])(\.DS_Store|Thumbs\.db|desktop\.ini|\._[^/\\]*)$`)
	// The earliest time a zip header can hold.
	zipEpoch = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
)

type bundleFile struct {
	path       string
	data       []byte
	executable bool
}

// bundle is a skill's files as heimdall stores them: junk dropped, paths
// relative to the folder holding SKILL.md, sorted.
type bundle struct {
	files []bundleFile
}

// dropped is whether heimdall leaves a file out of an upload.
func dropped(p string) bool {
	return strings.HasPrefix(p, "__MACOSX/") || junkRE.MatchString(p)
}

// loadBundle reads a skill from a folder or a .zip file.
func loadBundle(source string) (*bundle, error) {
	resolved, err := filepath.EvalSymlinks(source)
	if err != nil {
		return nil, fmt.Errorf("source: %w", err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, fmt.Errorf("source: %w", err)
	}
	var files []bundleFile
	if info.IsDir() {
		files, err = readFolder(resolved)
	} else {
		files, err = readZip(resolved)
	}
	if err != nil {
		return nil, fmt.Errorf("source %s: %w", source, err)
	}
	b, err := newBundle(files)
	if err != nil {
		return nil, fmt.Errorf("source %s: %w", source, err)
	}
	return b, nil
}

func readFolder(root string) ([]bundleFile, error) {
	var files []bundleFile
	var total int64
	err := filepath.WalkDir(root, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			if dropped(rel + "/") {
				return filepath.SkipDir
			}
			return nil
		}
		if dropped(rel) {
			return nil
		}
		info, err := os.Stat(p)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: only regular files can be uploaded", rel)
		}
		total += info.Size()
		if len(files) >= maxFiles || total > maxBytes {
			return errTooLarge
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files = append(files, bundleFile{path: rel, data: data, executable: info.Mode()&0o111 != 0})
		return nil
	})
	return files, err
}

var errTooLarge = fmt.Errorf("a skill is at most %d files and %d MiB", maxFiles, maxBytes/1024/1024)

// creatorUnix is the zip "version made by" host heimdall reads modes from.
const creatorUnix = 3

func readZip(name string) ([]bundleFile, error) {
	archive, err := zip.OpenReader(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = archive.Close() }()
	var files []bundleFile
	var total uint64
	for _, entry := range archive.File {
		if strings.HasSuffix(entry.Name, "/") || dropped(entry.Name) {
			continue
		}
		total += entry.UncompressedSize64
		if len(files) >= maxFiles || total > maxBytes {
			return nil, errTooLarge
		}
		data, err := readEntry(entry)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name, err)
		}
		executable := entry.CreatorVersion>>8 == creatorUnix && (entry.ExternalAttrs>>16)&0o111 != 0
		files = append(files, bundleFile{path: entry.Name, data: data, executable: executable})
	}
	return files, nil
}

func readEntry(entry *zip.File) ([]byte, error) {
	r, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	data, err := io.ReadAll(io.LimitReader(r, int64(entry.UncompressedSize64)+1))
	if err != nil {
		return nil, err
	}
	if uint64(len(data)) != entry.UncompressedSize64 {
		return nil, errors.New("size does not match the zip header")
	}
	return data, nil
}

func newBundle(files []bundleFile) (*bundle, error) {
	for i, f := range files {
		if !validPath(f.path) {
			return nil, fmt.Errorf("invalid path %q: names may use only ASCII letters, digits, '.', '_' and '-'", f.path)
		}
		files[i].path = path.Clean(f.path)
	}
	files = stripRoot(files)
	slices.SortFunc(files, func(a, b bundleFile) int { return strings.Compare(a.path, b.path) })
	folded := map[string]bool{}
	for _, f := range files {
		lower := strings.ToLower(f.path)
		if folded[lower] {
			return nil, fmt.Errorf("duplicate path %q: paths must differ in more than case", f.path)
		}
		folded[lower] = true
	}
	for _, f := range files {
		for dir := path.Dir(f.path); dir != "."; dir = path.Dir(dir) {
			if folded[strings.ToLower(dir)] {
				return nil, fmt.Errorf("%q is both a file and a folder", dir)
			}
		}
	}
	if !slices.ContainsFunc(files, func(f bundleFile) bool { return f.path == skillFile }) {
		return nil, fmt.Errorf("%s not found at the root", skillFile)
	}
	return &bundle{files: files}, nil
}

func validPath(p string) bool {
	for _, segment := range strings.Split(p, "/") {
		if segment == ".." || !segmentRE.MatchString(segment) {
			return false
		}
	}
	return true
}

// stripRoot serves a skill nested in a single top-level folder from inside
// it, as heimdall does.
func stripRoot(files []bundleFile) []bundleFile {
	tops := map[string]bool{}
	for _, f := range files {
		if f.path == skillFile {
			return files
		}
		top, _, _ := strings.Cut(f.path, "/")
		tops[top] = true
	}
	if len(tops) != 1 {
		return files
	}
	var top string
	for t := range tops {
		top = t
	}
	prefix := top + "/"
	if !slices.ContainsFunc(files, func(f bundleFile) bool { return f.path == prefix+skillFile }) {
		return files
	}
	out := make([]bundleFile, len(files))
	for i, f := range files {
		f.path = strings.TrimPrefix(f.path, prefix)
		out[i] = f
	}
	return out
}

func (b *bundle) skillFiles() []client.SkillFile {
	out := make([]client.SkillFile, len(b.files))
	for i, f := range b.files {
		sum := sha256.Sum256(f.data)
		out[i] = client.SkillFile{
			Path: f.path, Digest: hex.EncodeToString(sum[:]), Size: int64(len(f.data)), Executable: f.executable,
		}
	}
	return out
}

// hash is the bundle's contentHash.
func (b *bundle) hash() string {
	return contentHash(b.skillFiles())
}

// contentHash identifies a skill version's content by what heimdall records
// of each file, so it is computed the same from a local source and from the
// API.
func contentHash(files []client.SkillFile) string {
	sorted := slices.Clone(files)
	slices.SortFunc(sorted, func(a, b client.SkillFile) int { return strings.Compare(a.Path, b.Path) })
	h := sha256.New()
	for _, f := range sorted {
		mode := "-"
		if f.Executable {
			mode = "x"
		}
		_, _ = fmt.Fprintf(h, "%s\x00%s\x00%s\n", f.Path, f.Digest, mode)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// zip archives the bundle. The same files always give the same bytes.
func (b *bundle) zip() ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, f := range b.files {
		header := &zip.FileHeader{Name: f.path, Method: zip.Deflate, Modified: zipEpoch}
		mode := fs.FileMode(0o644)
		if f.executable {
			mode = 0o755
		}
		header.SetMode(mode)
		out, err := w.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err := out.Write(f.data); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
