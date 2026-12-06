// Package resourcetags holds the tags attribute shared by access credentials
// and access policies.
package resourcetags

import (
	"maps"
	"regexp"
	"slices"
	"unicode/utf8"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

// Midgard's limits, checked so a plan fails before the request.
const (
	maxTags        = 20
	maxValueLength = 63
)

const description = "Tags such as `owner = \"payments\"`, at most 20. A key is 1-63 characters of " +
	"letters, digits and `_ . -`, starting with a letter; a value is up to 63 characters, and an " +
	"empty value makes a key-only tag. hush-exporter can turn them into metric labels."

var keyPattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_.-]{0,62}$`)

func ResourceSchema() *schema.Schema {
	return &schema.Schema{
		Description:      description,
		Type:             schema.TypeMap,
		Optional:         true,
		Elem:             &schema.Schema{Type: schema.TypeString},
		ValidateDiagFunc: validate,
	}
}

func DataSourceSchema() *schema.Schema {
	return &schema.Schema{
		Description: description,
		Type:        schema.TypeMap,
		Computed:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
	}
}

func validate(v any, path cty.Path) diag.Diagnostics {
	tags, _ := v.(map[string]any)
	var diags diag.Diagnostics
	if len(tags) > maxTags {
		diags = append(diags, diag.Errorf("at most %d tags are allowed, got %d", maxTags, len(tags))...)
	}
	for k, val := range tags {
		if !keyPattern.MatchString(k) {
			diags = append(diags, diag.Errorf(
				"tag key %q must be 1-63 characters of letters, digits and _ . -, starting with a letter", k)...)
		}
		s, _ := val.(string)
		if n := utf8.RuneCountInString(s); n > maxValueLength {
			diags = append(diags, diag.Errorf(
				"tag %q: the value must be at most %d characters, got %d", k, maxValueLength, n)...)
		}
	}
	for i := range diags {
		diags[i].AttributePath = path
	}
	return diags
}

// Get returns the configured tags as the API's list, sorted by key.
func Get(d *schema.ResourceData) []client.Tag {
	m, _ := d.Get("tags").(map[string]any)
	tags := []client.Tag{}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		tags = append(tags, client.Tag{Key: k, Value: m[k].(string)})
	}
	return tags
}

// Update returns nil when the tags did not change, and an empty list to clear them.
func Update(d *schema.ResourceData) *[]client.Tag {
	if !d.HasChange("tags") {
		return nil
	}
	tags := Get(d)
	return &tags
}

func Flatten(tags []client.Tag) map[string]string {
	m := make(map[string]string, len(tags))
	for _, t := range tags {
		m[t.Key] = t.Value
	}
	return m
}
