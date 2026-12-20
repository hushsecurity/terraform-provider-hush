package coralogix_access_privilege

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/accessname"
)

const (
	idDesc          = "The unique identifier of the Coralogix access privilege"
	nameDesc        = "The name of the Coralogix access privilege"
	descriptionDesc = "The description of the Coralogix access privilege"
	presetsDesc     = "Coralogix permission presets of the minted key, such as `DataQuerying` or `SendData`. `SendData` makes a Send-Your-Data key, and Coralogix refuses it next to any other preset or permission. A preset that manages API keys, such as `APIKeys`, lets the workload create keys that Hush does not track or revoke. " + namesNote
	permissionsDesc = "Coralogix permissions of the minted key, such as `metrics.data-api#high:ReadData`. One that manages API keys lets the workload create keys that Hush does not track or revoke. " + namesNote
	namesNote       = "Set at least one preset or permission. Coralogix reads names in any case, so list each once. Hush does not check the names: Coralogix refuses an unknown one when the access manager creates the key, and the policy shows its message"
	typeDesc        = "The type of access privilege"
)

// maxNameLen is the Hush API's limit, in characters.
const maxNameLen = 255

const grantRequired = "set at least one preset or permission"

// validateName mirrors the Hush API.
func validateName(v any, k string) ([]string, []error) {
	if _, errs := charLenBetween(1, maxNameLen)(v, k); errs != nil {
		return nil, errs
	}
	if s := v.(string); s != strings.TrimSpace(s) {
		return nil, []error{fmt.Errorf("%s must not have leading or trailing whitespace", k)}
	}
	return nil, nil
}

// charLenBetween counts characters, as the Hush API does;
// validation.StringLenBetween counts bytes.
func charLenBetween(minLen, maxLen int) func(any, string) ([]string, []error) {
	return func(v any, k string) ([]string, []error) {
		if n := utf8.RuneCountInString(v.(string)); n < minLen || n > maxLen {
			return nil, []error{fmt.Errorf("%s must be %d to %d characters, got %d", k, minLen, maxLen, n)}
		}
		return nil, nil
	}
}

func namesSchema(desc string) *schema.Schema {
	// A set, as the Hush API sorts the names: a list would show any other
	// order as a change.
	return &schema.Schema{
		Description: desc,
		Type:        schema.TypeSet,
		Optional:    true,
		Elem: &schema.Schema{
			Type:         schema.TypeString,
			ValidateFunc: validateName,
		},
	}
}

func ResourceSchema() map[string]*schema.Schema {
	s := DataSourceSchema()

	s["id"] = &schema.Schema{
		Description: idDesc,
		Type:        schema.TypeString,
		Computed:    true,
	}
	s["name"] = &schema.Schema{
		Description:  nameDesc,
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: accessname.Validate,
	}
	s["description"] = &schema.Schema{
		Description:  descriptionDesc,
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: charLenBetween(0, 200),
	}
	s["presets"] = namesSchema(presetsDesc)
	s["permissions"] = namesSchema(permissionsDesc)

	return s
}

func DataSourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"id": {
			Description: idDesc,
			Type:        schema.TypeString,
			Required:    true,
		},
		"name": {
			Description: nameDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"description": {
			Description: descriptionDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"presets": {
			Description: presetsDesc,
			Type:        schema.TypeSet,
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"permissions": {
			Description: permissionsDesc,
			Type:        schema.TypeSet,
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"type": {
			Description: typeDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
	}
}

func validateGrant(_ context.Context, d *schema.ResourceDiff, _ any) error {
	c := d.GetRawConfig()
	return checkGrant(c.GetAttr("presets"), c.GetAttr("permissions"))
}

// checkGrant mirrors the Hush API on the raw config: at least one name, and
// each name once per list in any case. Unknown values are left to apply.
func checkGrant(presets, permissions cty.Value) error {
	for _, l := range []struct {
		key   string
		names cty.Value
	}{{"presets", presets}, {"permissions", permissions}} {
		if err := checkOnce(l.key, l.names); err != nil {
			return err
		}
	}
	if !presets.IsKnown() || !permissions.IsKnown() {
		return nil
	}
	if !hasName(presets) && !hasName(permissions) {
		return errors.New(grantRequired)
	}
	return nil
}

// hasName reports whether a known list holds a name, or an unknown one that
// will be.
func hasName(names cty.Value) bool {
	return !names.IsNull() && names.ElementIterator().Next()
}

// checkOnce refuses a name listed twice in any case. Go's lower case folds
// fewer pairs than Python's casefold, so a rare pair is left to the API.
func checkOnce(key string, names cty.Value) error {
	if names.IsNull() || !names.IsKnown() {
		return nil
	}
	seen := map[string]string{}
	for it := names.ElementIterator(); it.Next(); {
		_, v := it.Element()
		if !v.IsKnown() || v.IsNull() {
			continue
		}
		name := v.AsString()
		folded := strings.ToLower(name)
		if prev, ok := seen[folded]; ok {
			return fmt.Errorf("%s: list each name once, in any case: %q and %q", key, prev, name)
		}
		seen[folded] = name
	}
	return nil
}

// sortedSet is the set's strings, sorted, or nil when it is empty.
func sortedSet(d *schema.ResourceData, key string) []string {
	set := d.Get(key).(*schema.Set)
	if set.Len() == 0 {
		return nil
	}
	out := make([]string, 0, set.Len())
	for _, v := range set.List() {
		out = append(out, v.(string))
	}
	sort.Strings(out)
	return out
}
