package skill

import (
	"archive/zip"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const skillMD = "---\nname: release-notes\ndescription: Drafts release notes.\n---\n# Release notes\n"

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		mode := fs.FileMode(0o644)
		if strings.HasSuffix(name, ".sh") {
			mode = 0o755
		}
		if err := os.WriteFile(p, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
}

func mustLoad(t *testing.T, source string) *bundle {
	t.Helper()
	b, err := loadBundle(source)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func paths(b *bundle) []string {
	var out []string
	for _, f := range b.files {
		out = append(out, f.path)
	}
	return out
}

func TestFolderZipIsDeterministic(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"SKILL.md":          skillMD,
		"scripts/run.sh":    "#!/bin/sh\necho hi\n",
		"reference/b.md":    "b",
		"reference/a.md":    "a",
		".git/HEAD":         "ref: refs/heads/main\n",
		"__pycache__/x.pyc": "junk",
		".DS_Store":         "junk",
		"reference/._a.md":  "junk",
		"Thumbs.db":         "junk",
	})
	first, err := mustLoad(t, root).zip()
	if err != nil {
		t.Fatal(err)
	}
	// Timestamps are not part of the archive.
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(root, "SKILL.md"), later, later); err != nil {
		t.Fatal(err)
	}
	second, err := mustLoad(t, root).zip()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("zipping the same folder twice gave different bytes")
	}

	archive, err := zip.NewReader(bytes.NewReader(first), int64(len(first)))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range archive.File {
		names = append(names, f.Name)
		if !f.Modified.Equal(zipEpoch) {
			t.Errorf("%s: modified %v, want %v", f.Name, f.Modified, zipEpoch)
		}
		executable := f.CreatorVersion>>8 == creatorUnix && (f.ExternalAttrs>>16)&0o111 != 0
		if executable != (f.Name == "scripts/run.sh") {
			t.Errorf("%s: executable %v", f.Name, executable)
		}
	}
	want := "SKILL.md reference/a.md reference/b.md scripts/run.sh"
	if got := strings.Join(names, " "); got != want {
		t.Errorf("entries %q, want %q", got, want)
	}
}

func TestHashFollowsContent(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"SKILL.md": skillMD, "notes.md": "one"})
	base := mustLoad(t, root).hash()

	writeTree(t, root, map[string]string{".DS_Store": "junk"})
	if got := mustLoad(t, root).hash(); got != base {
		t.Error("a junk file changed the hash")
	}

	writeTree(t, root, map[string]string{"notes.md": "two"})
	edited := mustLoad(t, root).hash()
	if edited == base {
		t.Error("editing a file left the hash as it was")
	}

	if err := os.Chmod(filepath.Join(root, "notes.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	if mustLoad(t, root).hash() == edited {
		t.Error("the executable bit is not part of the hash")
	}
}

// A zip of the folder, nested under its name as zipping tools do, holds the
// same skill as the folder.
func TestZipSourceMatchesFolder(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "release-notes")
	writeTree(t, folder, map[string]string{"SKILL.md": skillMD, "scripts/run.sh": "#!/bin/sh\n"})

	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, mode := range map[string]fs.FileMode{
		"release-notes/":                    fs.ModeDir | 0o755,
		"release-notes/SKILL.md":            0o644,
		"release-notes/scripts/run.sh":      0o755,
		"release-notes/.DS_Store":           0o644,
		"__MACOSX/release-notes/._SKILL.md": 0o644,
	} {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Now()}
		header.SetMode(mode)
		out, err := w.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if mode.IsDir() {
			continue
		}
		content := map[string]string{
			"release-notes/SKILL.md":       skillMD,
			"release-notes/scripts/run.sh": "#!/bin/sh\n",
		}[name]
		if _, err := out.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "release-notes.zip")
	if err := os.WriteFile(archive, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	fromZip, fromFolder := mustLoad(t, archive), mustLoad(t, folder)
	if fromZip.hash() != fromFolder.hash() {
		t.Errorf("zip holds %v, folder %v", paths(fromZip), paths(fromFolder))
	}
}

// heimdall drops these from an upload, so they must not change the hash.
func TestDroppedFiles(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"SKILL.md": skillMD, "notes.md": "n"})
	base := mustLoad(t, root).hash()
	writeTree(t, root, map[string]string{
		".git":                "gitdir: ../.git/modules/skill\n",
		"sub/.git":            "gitdir: x\n",
		"__pycache__":         "junk",
		"sub/__pycache__":     "junk",
		"__MACOSX/._SKILL.md": "junk",
		"desktop.ini":         "junk",
		"sub/Thumbs.db":       "junk",
	})
	b := mustLoad(t, root)
	if got := b.hash(); got != base {
		t.Errorf("dropped files changed the hash: %v", paths(b))
	}
	// Only a top-level __MACOSX folder is dropped, and only exact junk names.
	writeTree(t, root, map[string]string{".gitignore": "x", "sub/__MACOSX/a.md": "kept"})
	if got := strings.Join(paths(mustLoad(t, root)), " "); got != ".gitignore SKILL.md notes.md sub/__MACOSX/a.md" {
		t.Errorf("paths %q", got)
	}
}

func TestSymlinkedSource(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "real")
	writeTree(t, folder, map[string]string{"SKILL.md": skillMD})
	link := filepath.Join(root, "link")
	if err := os.Symlink(folder, link); err != nil {
		t.Fatal(err)
	}
	if mustLoad(t, link).hash() != mustLoad(t, folder).hash() {
		t.Error("a symlink to the folder holds a different skill")
	}
}

func TestHashMatchesAPIFiles(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"SKILL.md": skillMD, "scripts/run.sh": "#!/bin/sh\n"})
	b := mustLoad(t, root)
	files := b.skillFiles()
	// The API lists files in its own order.
	files[0], files[1] = files[1], files[0]
	if contentHash(files) != b.hash() {
		t.Error("the hash depends on the order the files are listed in")
	}
}

func TestBundleRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
	}{
		"no SKILL.md":       {map[string]string{"README.md": "x"}, "SKILL.md not found"},
		"nested SKILL.md":   {map[string]string{"a/SKILL.md": skillMD, "b/x.md": "x"}, "SKILL.md not found"},
		"space in a name":   {map[string]string{"SKILL.md": skillMD, "my notes.md": "x"}, "invalid path"},
		"non-ascii in name": {map[string]string{"SKILL.md": skillMD, "café.md": "x"}, "invalid path"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, tc.files)
			_, err := loadBundle(root)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want one containing %q", err, tc.want)
			}
		})
	}
}

func TestBundleRefusesCaseDuplicates(t *testing.T) {
	_, err := newBundle([]bundleFile{
		{path: "SKILL.md", data: []byte(skillMD)},
		{path: "Notes.md"},
		{path: "notes.md"},
	})
	if err == nil || !strings.Contains(err.Error(), "differ in more than case") {
		t.Fatalf("error %v", err)
	}
}

func TestBundleRefusesTooManyFiles(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{"SKILL.md": skillMD}
	for i := range maxFiles {
		files[filepath.ToSlash(filepath.Join("refs", strings.Repeat("a", 1+i/26)+string(rune('a'+i%26))+".md"))] = "x"
	}
	writeTree(t, root, files)
	if _, err := loadBundle(root); !errors.Is(err, errTooLarge) {
		t.Fatalf("error %v, want %v", err, errTooLarge)
	}
}

func TestMissingSource(t *testing.T) {
	if _, err := loadBundle(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("a missing source loaded")
	}
}
