package acc_tests

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

// The skill routes of the fake. An upload is read as heimdall's skill_bundle
// reads it, so a zip the provider builds differently than heimdall stores it
// shows up as a perpetual diff.

type fakeSkill struct {
	skill    map[string]any   // as returned
	versions []map[string]any // version number - 1 -> version, as returned
}

type fakeSkills struct {
	mu     sync.Mutex
	skills map[string]*fakeSkill
	nextID int
}

var skills = &fakeSkills{skills: map[string]*fakeSkill{}}

var (
	skillChangeKeys = map[string]bool{
		"deployment_ids": true, "assignments": true, "assign_all": true, "enabled": true,
	}
	frontmatterRE = regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`)
	skillJunkRE   = regexp.MustCompile(`(?i)(^|/)(\.git|__pycache__)(/|$)|(^|/)(\.DS_Store|Thumbs\.db|desktop\.ini|\._[^/]*)$`)
)

func init() {
	registerMockSetup(func(ms *testutil.MockServer) {
		ms.Handle("POST /v1/skills", skills.create)
		ms.Handle("GET /v1/skills/{id}", skills.get)
		ms.Handle("PATCH /v1/skills/{id}", skills.patch)
		ms.Handle("DELETE /v1/skills/{id}", skills.delete)
		ms.Handle("PUT /v1/skills/{id}/content", skills.putContent)
		ms.Handle("POST /v1/skills/{id}/publish", skills.publish)
		ms.Handle("GET /v1/skills/{id}/versions", skills.listVersions)
	})
}

// readSkillZip is the version a zip upload makes: name, description and files.
func readSkillZip(r *http.Request) (map[string]any, string) {
	if r.ContentLength <= 0 {
		return nil, "Content-Length header is required"
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		return nil, "multipart field 'file' is required"
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err.Error()
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, "file must be a valid zip archive"
	}
	contents := map[string][]byte{}
	executable := map[string]bool{}
	for _, entry := range archive.File {
		if strings.HasSuffix(entry.Name, "/") || strings.HasPrefix(entry.Name, "__MACOSX/") ||
			skillJunkRE.MatchString(entry.Name) {
			continue
		}
		f, err := entry.Open()
		if err != nil {
			return nil, err.Error()
		}
		content, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			return nil, err.Error()
		}
		contents[entry.Name] = content
		executable[entry.Name] = entry.CreatorVersion>>8 == 3 && (entry.ExternalAttrs>>16)&0o111 != 0
	}
	paths := slices.Sorted(maps.Keys(contents))
	if _, ok := contents["SKILL.md"]; !ok && len(paths) > 0 {
		top, _, _ := strings.Cut(paths[0], "/")
		prefix := top + "/"
		if _, nested := contents[prefix+"SKILL.md"]; nested && !slices.ContainsFunc(paths, func(p string) bool {
			return !strings.HasPrefix(p, prefix)
		}) {
			for i, p := range paths {
				contents[p[len(prefix):]], executable[p[len(prefix):]] = contents[p], executable[p]
				paths[i] = p[len(prefix):]
			}
		}
	}
	md, ok := contents["SKILL.md"]
	if !ok {
		return nil, "SKILL.md not found at the archive root"
	}
	meta := map[string]string{}
	if m := frontmatterRE.FindSubmatch(md); m != nil {
		for _, line := range strings.Split(string(m[1]), "\n") {
			if key, value, ok := strings.Cut(line, ":"); ok {
				meta[strings.TrimSpace(key)] = strings.TrimSpace(value)
			}
		}
	}
	if meta["name"] == "" || meta["description"] == "" {
		return nil, "invalid SKILL.md frontmatter"
	}
	files := make([]any, 0, len(paths))
	for _, p := range paths {
		sum := sha256.Sum256(contents[p])
		files = append(files, map[string]any{
			"path": p, "digest": hex.EncodeToString(sum[:]), "size": len(contents[p]),
			"executable": executable[p],
		})
	}
	sum := sha256.Sum256([]byte(strconv.Quote(strings.Join(paths, ","))))
	return map[string]any{
		"name": meta["name"], "description": meta["description"], "files": files,
		"fingerprint": "skill:" + hex.EncodeToString(sum[:]),
		"scan":        map[string]any{"state": "scanning", "risk": nil},
		"status":      "pending_review",
	}, ""
}

func (s *fakeSkills) find(w http.ResponseWriter, r *http.Request) *fakeSkill {
	skill, ok := s.skills[r.PathValue("id")]
	if !ok {
		testutil.WriteError(w, http.StatusNotFound, r.PathValue("id"))
	}
	return skill
}

// summarize takes on the content of the published version, or of the latest
// while none is published, and the scan summary heimdall derives.
func (fs *fakeSkill) summarize() {
	latest := fs.versions[len(fs.versions)-1]
	shown := latest
	if published, ok := fs.skill["published_version"].(int); ok {
		shown = fs.versions[published-1]
	}
	for _, key := range []string{"name", "description", "files", "fingerprint", "status"} {
		fs.skill[key] = shown[key]
	}
	fs.skill["version"] = len(fs.versions)
	fs.skill["risk"] = shown["scan"].(map[string]any)["risk"]
	fs.skill["scan_state"] = latest["scan"].(map[string]any)["state"]
}

func (s *fakeSkills) create(w http.ResponseWriter, r *http.Request) {
	version, problem := readSkillZip(r)
	if problem != "" {
		testutil.WriteError(w, http.StatusBadRequest, problem)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, other := range s.skills {
		if other.skill["name"] == version["name"] {
			testutil.WriteError(w, http.StatusConflict, "a skill named "+version["name"].(string)+" exists")
			return
		}
	}
	s.nextID++
	id := "skl-acc" + strconv.Itoa(s.nextID)
	version["version"] = 1
	fs := &fakeSkill{
		skill: map[string]any{
			"id": id, "published_version": nil, "enabled": true,
			"deployment_ids": []any{}, "assignments": []any{}, "assign_all": false,
		},
		versions: []map[string]any{version},
	}
	fs.summarize()
	s.skills[id] = fs
	testutil.WriteJSON(w, http.StatusCreated, fs.skill)
}

func (s *fakeSkills) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.find(w, r); fs != nil {
		testutil.WriteJSON(w, http.StatusOK, fs.skill)
	}
}

func (s *fakeSkills) patch(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	if !decodeBody(w, r, &body) {
		return
	}
	if key := unknownKey(body, skillChangeKeys); key != "" {
		testutil.WriteError(w, http.StatusUnprocessableEntity, "unknown field "+key)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.find(w, r); fs != nil {
		maps.Copy(fs.skill, body)
		testutil.WriteJSON(w, http.StatusOK, fs.skill)
	}
}

func (s *fakeSkills) delete(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.find(w, r); fs != nil {
		delete(s.skills, r.PathValue("id"))
		testutil.WriteJSON(w, http.StatusOK, fs.skill)
	}
}

// addVersion adds a version unless it holds the latest version's files.
func (fs *fakeSkill) addVersion(version map[string]any) {
	latest := fs.versions[len(fs.versions)-1]
	if slices.EqualFunc(latest["files"].([]any), version["files"].([]any), func(a, b any) bool {
		return maps.Equal(a.(map[string]any), b.(map[string]any))
	}) {
		return
	}
	version["version"] = len(fs.versions) + 1
	fs.versions = append(fs.versions, version)
	fs.summarize()
}

func (s *fakeSkills) putContent(w http.ResponseWriter, r *http.Request) {
	version, problem := readSkillZip(r)
	if problem != "" {
		testutil.WriteError(w, http.StatusBadRequest, problem)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if fs := s.find(w, r); fs != nil {
		fs.addVersion(version)
		testutil.WriteJSON(w, http.StatusOK, fs.skill)
	}
}

func (s *fakeSkills) publish(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Version int `json:"version"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	fs := s.find(w, r)
	if fs == nil {
		return
	}
	if body.Version < 1 || body.Version > len(fs.versions) {
		testutil.WriteError(w, http.StatusNotFound, "no version "+strconv.Itoa(body.Version))
		return
	}
	fs.skill["published_version"] = body.Version
	fs.summarize()
	testutil.WriteJSON(w, http.StatusOK, fs.skill)
}

// listVersions serves one version per page, so a reader has to follow the
// cursor.
func (s *fakeSkills) listVersions(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fs := s.find(w, r)
	if fs == nil {
		return
	}
	i, _ := strconv.Atoi(r.URL.Query().Get("cursor"))
	var next any
	if i+1 < len(fs.versions) {
		next = strconv.Itoa(i + 1)
	}
	testutil.WriteJSON(w, http.StatusOK, map[string]any{"items": fs.versions[i : i+1], "next_page": next})
}

// finishScan stands in for a scan result arriving after the apply.
func (s *fakeSkills) finishScan(name, risk string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, fs := range s.skills {
		if fs.skill["name"] == name {
			for _, v := range fs.versions {
				v["scan"] = map[string]any{"state": "completed", "risk": risk}
			}
			fs.summarize()
		}
	}
}

// uploadElsewhere adds a version the way the UI would, and publishes it if
// asked.
func (s *fakeSkills) uploadElsewhere(name string, files []any, publish bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, fs := range s.skills {
		if fs.skill["name"] == name {
			version := maps.Clone(fs.versions[len(fs.versions)-1])
			version["files"] = files
			version["scan"] = map[string]any{"state": "scanning", "risk": nil}
			fs.addVersion(version)
			if publish {
				fs.skill["published_version"] = len(fs.versions)
				fs.summarize()
			}
		}
	}
}

// seed creates a skill the way the UI would, from files by path, and returns
// its id.
func (s *fakeSkills) seed(name string, contents map[string]string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	files := make([]any, 0, len(contents))
	for _, p := range slices.Sorted(maps.Keys(contents)) {
		sum := sha256.Sum256([]byte(contents[p]))
		files = append(files, map[string]any{
			"path": p, "digest": hex.EncodeToString(sum[:]), "size": len(contents[p]), "executable": false,
		})
	}
	s.nextID++
	id := "skl-acc" + strconv.Itoa(s.nextID)
	fs := &fakeSkill{
		skill: map[string]any{
			"id": id, "published_version": nil, "enabled": true,
			"deployment_ids": []any{}, "assignments": []any{}, "assign_all": false,
		},
		versions: []map[string]any{{
			"version": 1, "name": name, "description": "Seeded.", "files": files,
			"fingerprint": "skill:seeded", "status": "pending_review",
			"scan": map[string]any{"state": "completed", "risk": "NONE"},
		}},
	}
	fs.summarize()
	s.skills[id] = fs
	return id
}

// publishElsewhere publishes version n the way the UI would.
func (s *fakeSkills) publishElsewhere(name string, n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, fs := range s.skills {
		if fs.skill["name"] == name {
			fs.skill["published_version"] = n
			fs.summarize()
		}
	}
}
