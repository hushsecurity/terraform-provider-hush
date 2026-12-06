package skill

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/assignment"
)

const (
	resourceDescription = "A skill: a `SKILL.md` and the files it references, delivered to the " +
		"users it is assigned to and through the gateways of its deployments once a version of it " +
		"is published, while it is enabled. Each content change uploads a new version; `publish` " +
		"delivers the latest version, and `publish_version` a version you pick.\n\n" +
		"Importing takes the skill's id. `source` can't be read back from the API: write it in the " +
		"configuration, and the first plan after the import shows it as an in-place change that " +
		"uploads nothing while the folder holds the skill's latest version.\n\n" +
		"The content is hashed at plan time, so `source` can't be written during the apply (by a " +
		"`local_file` or a build step, say): the apply refuses content that changed after the " +
		"plan. Applying the same skill from Windows and from Linux can upload a new version on " +
		"each, as executable bits and line endings (git's `autocrlf`) differ.\n\n" +
		"If the creation succeeds but setting `enabled`, `deployment_ids`, `assignment` or " +
		"`assign_all`, or publishing, then fails, the resource is tainted: the next apply " +
		"deletes the skill, with its versions and scan history, and creates it again."

	assignmentDesc = "A rule assigning the skill to the users and agents it matches. A rule " +
		"matches when all of its `condition` blocks do. With neither this nor `assign_all`, the " +
		"skill is assigned to no one."
	matchDesc  = "One comparison of a property of the user or of the agent."
	sourceDesc = "What the property belongs to: 'user' (a claim of the user's identity " +
		"provider profile, or 'groups' for the groups the user is in) or 'agent'."
	propertyDesc = "The property compared: for 'user', a claim such as 'email' or 'groups'; " +
		"for 'agent', 'id' or 'subject_type' ('user' for an agent acting for a user, 'service' " +
		"for a service agent)."
)

// Set by the API from the uploaded content, or by its security scan.
var contentComputed = []string{
	"name", "description", "version", "fingerprint", "risk", "status", "scan_state",
}

func Resource() *schema.Resource {
	return &schema.Resource{
		Description: resourceDescription,

		CreateContext: skillCreate,
		ReadContext:   skillRead,
		UpdateContext: skillUpdate,
		DeleteContext: skillDelete,
		Importer: &schema.ResourceImporter{
			StateContext: func(_ context.Context, d *schema.ResourceData, _ any) ([]*schema.ResourceData, error) {
				if err := d.Set("publish", false); err != nil {
					return nil, err
				}
				return []*schema.ResourceData{d}, nil
			},
		},
		CustomizeDiff: customizeDiff,
		Schema: map[string]*schema.Schema{
			"source": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
				Description: "Path to the skill: a folder or a `.zip` file with `SKILL.md` at its root " +
					"(or inside a single top-level folder). `SKILL.md` starts with YAML frontmatter " +
					"holding the skill's `name` and `description`. A folder is zipped with sorted " +
					"paths and fixed timestamps, keeping each file's executable bit. `.git` and " +
					"`__pycache__` folders and `.DS_Store`, `Thumbs.db`, `desktop.ini` and `._*` " +
					"files are left out. At most 512 files and 16 MiB; names may use only ASCII " +
					"letters, digits, `.`, `_` and `-`. Symlinked files are followed; symlinked " +
					"folders are refused.",
			},
			"source_hash": {
				Type:     schema.TypeString,
				Computed: true,
				Description: "A hash of the skill's latest version: each file's path, sha256 and " +
					"executable bit. A plan compares it with `source`'s, so content uploaded " +
					"elsewhere is replaced by `source`'s too.",
			},
			"publish": {
				Type:          schema.TypeBool,
				Optional:      true,
				Default:       false,
				ConflictsWith: []string{"publish_version"},
				Description: "Publish the latest version, the one `source` holds, whenever it isn't " +
					"the published one: on creation, after each content change, and after another " +
					"version is published elsewhere. Like an alias that follows the latest version. " +
					"Publishing doesn't wait for the security scan or need an approved review. With " +
					"neither this nor `publish_version`, the published version is left as it is; " +
					"the provider never unpublishes.",
			},
			"publish_version": {
				Type:          schema.TypeInt,
				Optional:      true,
				ValidateFunc:  validation.IntAtLeast(1),
				ConflictsWith: []string{"publish"},
				Description: "Publish this version and keep it published: after another version is " +
					"published elsewhere, the next apply publishes it again. Like an alias pinned " +
					"to a version. Content changes still upload new versions without publishing " +
					"them, so a change can be reviewed before it is delivered: apply it with " +
					"`publish_version` still on the old version, check the new version's scan, " +
					"then set `publish_version` to it. A plan refuses a version the skill doesn't " +
					"have; on creation, only 1 exists, so recreating the skill (after `-replace`, " +
					"or after it was deleted elsewhere) needs `publish_version` unset or set to 1.",
			},
			"enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether the skill is delivered. A disabled skill keeps its published version.",
			},
			"deployment_ids": {
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "The deployments whose gateways serve the skill.",
			},
			"assign_all": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Assign the skill to every user of the organization, whatever `assignment` says.",
			},
			"assignment": assignment.Schema(assignmentDesc, matchDesc, sourceDesc, propertyDesc, client.AssignmentSources),
			"name": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The skill's name, from `SKILL.md`: the published version's, or the latest's while none is published. Unique in the organization.",
			},
			"description": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The skill's description, from `SKILL.md`, of the same version as `name`.",
			},
			"version": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "The latest version's number. Uploading content equal to it adds no version.",
			},
			"published_version": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "The delivered version's number; 0 while none is published.",
			},
			"fingerprint": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The content fingerprint endpoint discovery keys the skill by, of the same version as `name`.",
			},
			"risk": {
				Type:     schema.TypeString,
				Computed: true,
				Description: "The security scan's risk, of the published version or else the latest: " +
					"'CRITICAL', 'HIGH', 'MEDIUM', 'LOW' or 'NONE'. Empty until the scan ends.",
			},
			"status": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The review status of the same version as `risk`: 'approved', 'denied' or 'pending_review'.",
			},
			"scan_state": {
				Type:     schema.TypeString,
				Computed: true,
				Description: "The latest version's security scan: 'scanning', 'completed', " +
					"'completed_partial' or 'failed'; a version scanned before these states may still " +
					"hold 'no_issues_found', 'issues_found' or 'incomplete'. Empty for a version uploaded " +
					"before scanning existed.",
			},
		},
	}
}

func customizeDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	if err := assignment.ValidateAgentProperties(d, "assignment", "id", "subject_type"); err != nil {
		return err
	}
	latest, _ := d.GetChange("version")
	published, _ := d.GetChange("published_version")
	newVersion := true
	hash := ""
	if d.NewValueKnown("source") {
		b, err := loadBundle(d.Get("source").(string))
		if err != nil {
			return err
		}
		hash = b.hash()
		newVersion = hash != d.Get("source_hash").(string)
	}
	if newVersion {
		if err := contentChanged(d, hash); err != nil {
			return err
		}
	}
	return planPublish(d, newVersion, latest.(int), published.(int))
}

// planPublish plans published_version from latest and published, the
// versions in state, and newVersion, whether this plan may add one.
func planPublish(d *schema.ResourceDiff, newVersion bool, latest, published int) error {
	if !d.NewValueKnown("publish_version") {
		return d.SetNewComputed("published_version")
	}
	if d.Id() == "" {
		latest = 0
	}
	if newVersion {
		latest++
	}
	if pinned := d.Get("publish_version").(int); pinned > 0 {
		if pinned > latest {
			return fmt.Errorf("publish_version: the skill has no version %d; its latest, after this plan, is %d", pinned, latest)
		}
		if d.Id() == "" || pinned != published {
			return d.SetNew("published_version", pinned)
		}
		return nil
	}
	if d.Get("publish").(bool) && (d.Id() == "" || newVersion || published != latest) {
		return d.SetNewComputed("published_version")
	}
	return nil
}

// contentChanged plans a new version; hash is empty while source is unknown.
func contentChanged(d *schema.ResourceDiff, hash string) error {
	var err error
	if hash == "" {
		err = d.SetNewComputed("source_hash")
	} else {
		err = d.SetNew("source_hash", hash)
	}
	if err != nil {
		return err
	}
	for _, key := range contentComputed {
		if err := d.SetNewComputed(key); err != nil {
			return err
		}
	}
	return nil
}

// sourceZip is source zipped, refused if it changed since the plan.
func sourceZip(d *schema.ResourceData) ([]byte, error) {
	b, err := loadBundle(d.Get("source").(string))
	if err != nil {
		return nil, err
	}
	if planned := d.Get("source_hash").(string); planned != "" && planned != b.hash() {
		return nil, fmt.Errorf("source %s changed after the plan: plan again", d.Get("source"))
	}
	return b.zip()
}

func setStrings(d *schema.ResourceData, key string) []string {
	out := make([]string, 0)
	for _, v := range d.Get(key).(*schema.Set).List() {
		out = append(out, v.(string))
	}
	return out
}

func skillCreate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	c := m.(*client.Client)
	data, err := sourceZip(d)
	if err != nil {
		return diag.FromErr(err)
	}
	skill, err := client.CreateSkill(ctx, c, data)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(skill.ID)

	update := &client.SkillUpdate{}
	changed := false
	if enabled := d.Get("enabled").(bool); !enabled {
		update.Enabled = &enabled
		changed = true
	}
	if ids := setStrings(d, "deployment_ids"); len(ids) > 0 {
		update.DeploymentIDs = &ids
		changed = true
	}
	if assignments := assignment.Expand(d, "assignment"); len(assignments) > 0 {
		update.Assignments = &assignments
		changed = true
	}
	if all := d.Get("assign_all").(bool); all {
		update.AssignAll = &all
		changed = true
	}
	if changed {
		if _, err := client.UpdateSkill(ctx, c, skill.ID, update); err != nil {
			return diag.FromErr(err)
		}
	}
	if target := publishTarget(d, skill); target > 0 {
		if _, err := client.PublishSkill(ctx, c, skill.ID, target); err != nil {
			return diag.FromErr(err)
		}
	}
	return skillRead(ctx, d, m)
}

// latestFiles are the latest version's files: the skill's own unless an
// older version is published.
func latestFiles(ctx context.Context, c *client.Client, skill *client.Skill) ([]client.SkillFile, error) {
	if skill.PublishedVersion == nil || *skill.PublishedVersion == skill.Version {
		return skill.Files, nil
	}
	versions, err := client.ListSkillVersions(ctx, c, skill.ID)
	if err != nil {
		return nil, err
	}
	for _, v := range versions {
		if v.Version == skill.Version {
			return v.Files, nil
		}
	}
	return nil, fmt.Errorf("skill %s has no version %d", skill.ID, skill.Version)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func skillRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	c := m.(*client.Client)
	skill, err := client.GetSkill(ctx, c, d.Id())
	if err != nil {
		if client.IsNotFoundError(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	files, err := latestFiles(ctx, c, skill)
	if err != nil {
		return diag.FromErr(err)
	}
	published := 0
	if skill.PublishedVersion != nil {
		published = *skill.PublishedVersion
	}
	for key, value := range map[string]any{
		"source_hash":       contentHash(files),
		"enabled":           skill.Enabled,
		"deployment_ids":    skill.DeploymentIDs,
		"assign_all":        skill.AssignAll,
		"assignment":        assignment.Flatten(skill.Assignments),
		"name":              skill.Name,
		"description":       skill.Description,
		"version":           skill.Version,
		"published_version": published,
		"fingerprint":       deref(skill.Fingerprint),
		"risk":              deref(skill.Risk),
		"status":            skill.Status,
		"scan_state":        deref(skill.ScanState),
	} {
		if err := d.Set(key, value); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func skillUpdate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	c := m.(*client.Client)
	var skill *client.Skill
	if d.HasChange("source_hash") {
		data, err := sourceZip(d)
		if err != nil {
			return diag.FromErr(err)
		}
		if skill, err = client.UploadSkillContent(ctx, c, d.Id(), data); err != nil {
			return diag.FromErr(err)
		}
	}

	update := &client.SkillUpdate{}
	changed := false
	if d.HasChange("enabled") {
		enabled := d.Get("enabled").(bool)
		update.Enabled = &enabled
		changed = true
	}
	if d.HasChange("deployment_ids") {
		ids := setStrings(d, "deployment_ids")
		update.DeploymentIDs = &ids
		changed = true
	}
	if d.HasChange("assignment") {
		assignments := assignment.Expand(d, "assignment")
		update.Assignments = &assignments
		changed = true
	}
	if d.HasChange("assign_all") {
		all := d.Get("assign_all").(bool)
		update.AssignAll = &all
		changed = true
	}
	if changed {
		if _, err := client.UpdateSkill(ctx, c, d.Id(), update); err != nil {
			return diag.FromErr(err)
		}
	}

	if d.Get("publish").(bool) || d.Get("publish_version").(int) > 0 {
		if skill == nil {
			var err error
			if skill, err = client.GetSkill(ctx, c, d.Id()); err != nil {
				return diag.FromErr(err)
			}
		}
		if target := publishTarget(d, skill); target > 0 {
			if _, err := client.PublishSkill(ctx, c, d.Id(), target); err != nil {
				return diag.FromErr(err)
			}
		}
	}
	return skillRead(ctx, d, m)
}

// publishTarget is the version to publish, or 0 when the one to publish
// already is.
func publishTarget(d *schema.ResourceData, skill *client.Skill) int {
	target := d.Get("publish_version").(int)
	if target == 0 && d.Get("publish").(bool) {
		target = skill.Version
	}
	if target == 0 || (skill.PublishedVersion != nil && *skill.PublishedVersion == target) {
		return 0
	}
	return target
}

func skillDelete(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	if err := client.DeleteSkill(ctx, m.(*client.Client), d.Id()); err != nil && !client.IsNotFoundError(err) {
		return diag.FromErr(err)
	}
	return nil
}
