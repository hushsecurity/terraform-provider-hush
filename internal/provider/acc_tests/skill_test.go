package acc_tests

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func skillFolder(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	writeSkillFiles(t, dir, name, files)
	return dir
}

func writeSkillFiles(t *testing.T, dir, name string, files map[string]string) {
	t.Helper()
	all := map[string]string{
		"SKILL.md": "---\nname: " + name + "\ndescription: Drafts release notes.\n---\n# Notes\n",
	}
	for k, v := range files {
		all[k] = v
	}
	for p, content := range all {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func skillsDestroyed(names ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		skills.mu.Lock()
		defer skills.mu.Unlock()
		for id, fs := range skills.skills {
			for _, name := range names {
				if fs.skill["name"] == name {
					return fmt.Errorf("skill %s (%s) still exists", id, name)
				}
			}
		}
		return nil
	}
}

func skillConfig(source, extra string) string {
	return fmt.Sprintf(`
resource "hush_skill" "test" {
  source = %q
%s}
`, source, extra)
}

func TestAccSkillPublished(t *testing.T) {
	const res = "hush_skill.test"
	dir := skillFolder(t, "acc-release-notes", map[string]string{"reference/style.md": "one"})
	settings := `
  publish        = true
  deployment_ids = ["` + mockDeploymentID + `"]
  assignment {
    condition {
      match {
        source   = "user"
        property = "groups"
        op       = "in"
        values   = ["eng"]
      }
    }
  }
`
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      skillsDestroyed("acc-release-notes"),
		Steps: []resource.TestStep{
			{
				Config: skillConfig(dir, settings),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "name", "acc-release-notes"),
					resource.TestCheckResourceAttr(res, "description", "Drafts release notes."),
					resource.TestCheckResourceAttr(res, "version", "1"),
					resource.TestCheckResourceAttr(res, "published_version", "1"),
					resource.TestCheckResourceAttr(res, "enabled", "true"),
					resource.TestCheckResourceAttr(res, "deployment_ids.#", "1"),
					resource.TestCheckResourceAttr(res, "assignment.0.condition.0.match.0.values.0", "eng"),
					resource.TestCheckResourceAttr(res, "scan_state", "scanning"),
					resource.TestCheckResourceAttr(res, "risk", ""),
					resource.TestCheckResourceAttrSet(res, "source_hash"),
				),
			},
			// A scan result changes computed attributes only.
			{
				PreConfig: func() { skills.finishScan("acc-release-notes", "LOW") },
				Config:    skillConfig(dir, settings),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "risk", "LOW"),
					resource.TestCheckResourceAttr(res, "scan_state", "completed"),
					resource.TestCheckResourceAttr(res, "version", "1"),
				),
			},
			// A content change uploads and publishes a new version.
			{
				PreConfig: func() { writeSkillFiles(t, dir, "acc-release-notes", map[string]string{"reference/style.md": "two"}) },
				Config:    skillConfig(dir, settings),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "version", "2"),
					resource.TestCheckResourceAttr(res, "published_version", "2"),
					resource.TestCheckResourceAttr(res, "scan_state", "scanning"),
				),
			},
			// Content uploaded and published elsewhere is replaced by source's.
			{
				PreConfig: func() {
					skills.uploadElsewhere("acc-release-notes", []any{map[string]any{
						"path": "SKILL.md", "digest": "0000", "size": 1, "executable": false,
					}}, true)
				},
				Config: skillConfig(dir, settings),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "version", "4"),
					resource.TestCheckResourceAttr(res, "published_version", "4"),
				),
			},
			// An older version published elsewhere is replaced by the latest.
			{
				PreConfig: func() { skills.publishElsewhere("acc-release-notes", 1) },
				Config:    skillConfig(dir, settings),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "version", "4"),
					resource.TestCheckResourceAttr(res, "published_version", "4"),
				),
			},
			{
				ResourceName:            res,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"source", "publish"},
			},
		},
	})
}

func TestAccSkillUnpublished(t *testing.T) {
	const res = "hush_skill.test"
	dir := skillFolder(t, "acc-drafts", nil)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      skillsDestroyed("acc-drafts"),
		Steps: []resource.TestStep{
			{
				Config: skillConfig(dir, "  enabled = false\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "version", "1"),
					resource.TestCheckResourceAttr(res, "published_version", "0"),
					resource.TestCheckResourceAttr(res, "enabled", "false"),
				),
			},
			// Publishing a version elsewhere is left alone while publish is false.
			{
				PreConfig: func() {
					skills.publishElsewhere("acc-drafts", 1)
					writeSkillFiles(t, dir, "acc-drafts", map[string]string{"run.md": "x"})
				},
				Config: skillConfig(dir, "  enabled = false\n  assign_all = true\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "version", "2"),
					resource.TestCheckResourceAttr(res, "published_version", "1"),
					resource.TestCheckResourceAttr(res, "assign_all", "true"),
				),
			},
			// Turning publish on publishes the latest version.
			{
				Config: skillConfig(dir, "  enabled = false\n  assign_all = true\n  publish = true\n"),
				Check:  resource.TestCheckResourceAttr(res, "published_version", "2"),
			},
		},
	})
}

// After an import, applying with source holding the skill's latest version
// uploads nothing; neither does moving the folder.
func TestAccSkillImportThenApply(t *testing.T) {
	const res = "hush_skill.test"
	const skillMD = "---\nname: acc-imported\ndescription: Seeded.\n---\n"
	dir := filepath.Join(t.TempDir(), "acc-imported")
	moved := filepath.Join(t.TempDir(), "acc-imported")
	for _, d := range []string{dir, moved} {
		writeSkillFiles(t, d, "acc-imported", map[string]string{"SKILL.md": skillMD, "notes.md": "n"})
	}
	id := skills.seed("acc-imported", map[string]string{"SKILL.md": skillMD, "notes.md": "n"})
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      skillsDestroyed("acc-imported"),
		Steps: []resource.TestStep{
			{
				Config:             skillConfig(dir, ""),
				ResourceName:       res,
				ImportState:        true,
				ImportStateId:      id,
				ImportStatePersist: true,
			},
			{
				Config: skillConfig(dir, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "source", dir),
					resource.TestCheckResourceAttr(res, "version", "1"),
					resource.TestCheckResourceAttr(res, "risk", "NONE"),
				),
			},
			{
				Config: skillConfig(moved, ""),
				Check:  resource.TestCheckResourceAttr(res, "version", "1"),
			},
		},
	})
}

func TestAccSkillRefusesInvalidSource(t *testing.T) {
	dir := skillFolder(t, "acc-invalid", map[string]string{"my notes.md": "x"})
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{{
			Config:      skillConfig(dir, ""),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`invalid path "my notes.md"`),
		}},
	})
}

// A skill folder that is a git submodule has a .git file, which heimdall
// drops: it must not show as a diff after the apply.
func TestAccSkillDropsJunkFiles(t *testing.T) {
	const res = "hush_skill.test"
	dir := skillFolder(t, "acc-submodule", map[string]string{
		".git":            "gitdir: ../.git/modules/acc-submodule\n",
		"lib/__pycache__": "junk",
		"lib/tool.py":     "print('hi')\n",
	})
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      skillsDestroyed("acc-submodule"),
		Steps: []resource.TestStep{{
			Config: skillConfig(dir, `
  assignment {
    condition {
      match {
        source   = "agent"
        property = "subject_type"
        op       = "eq"
        value    = "service"
      }
    }
  }
`),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(res, "version", "1"),
				resource.TestCheckResourceAttr(res, "assignment.0.condition.0.match.0.property", "subject_type"),
			),
		}},
	})
}

func TestAccSkillPublishVersion(t *testing.T) {
	const res = "hush_skill.test"
	dir := skillFolder(t, "acc-pinned", map[string]string{"notes.md": "one"})
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      skillsDestroyed("acc-pinned"),
		Steps: []resource.TestStep{
			{
				Config: skillConfig(dir, "  publish_version = 1\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "version", "1"),
					resource.TestCheckResourceAttr(res, "published_version", "1"),
				),
			},
			// A new version is uploaded but not published.
			{
				PreConfig: func() { writeSkillFiles(t, dir, "acc-pinned", map[string]string{"notes.md": "two"}) },
				Config:    skillConfig(dir, "  publish_version = 1\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "version", "2"),
					resource.TestCheckResourceAttr(res, "published_version", "1"),
				),
			},
			{
				Config: skillConfig(dir, "  publish_version = 2\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "version", "2"),
					resource.TestCheckResourceAttr(res, "published_version", "2"),
				),
			},
			// Another version published elsewhere is replaced by the pinned one.
			{
				PreConfig: func() { skills.publishElsewhere("acc-pinned", 1) },
				Config:    skillConfig(dir, "  publish_version = 2\n"),
				Check:     resource.TestCheckResourceAttr(res, "published_version", "2"),
			},
			{
				Config:      skillConfig(dir, "  publish_version = 3\n"),
				ExpectError: regexp.MustCompile(`the skill has no version 3; its latest, after this plan, is 2`),
			},
			// With a content change, the version it uploads may be pinned.
			{
				PreConfig: func() { writeSkillFiles(t, dir, "acc-pinned", map[string]string{"notes.md": "three"}) },
				Config:    skillConfig(dir, "  publish_version = 3\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(res, "version", "3"),
					resource.TestCheckResourceAttr(res, "published_version", "3"),
				),
			},
		},
	})
}

func TestAccSkillPublishVersionRefusals(t *testing.T) {
	dir := skillFolder(t, "acc-pin-refused", nil)
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config:      skillConfig(dir, "  publish_version = 2\n"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`the skill has no version 2; its latest, after this plan, is 1`),
			},
			{
				Config:      skillConfig(dir, "  publish = true\n  publish_version = 1\n"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`"publish_version": conflicts with publish`),
			},
		},
	})
}
