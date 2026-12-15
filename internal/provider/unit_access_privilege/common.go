package unit_access_privilege

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/accessname"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

const (
	idDesc           = "The unique identifier of the Unit access privilege"
	nameDesc         = "The name of the Unit access privilege"
	descriptionDesc  = "The description of the Unit access privilege"
	scopesDesc       = "The Unit Org API token scopes of the minted token, such as `customers` or `accounts-write`; the Hush API checks them against Unit's scope table. Take care with the scopes that move money (`payments-write*`, `ach-payments-write`, `wire-payments-write`, `wire-drawdowns-write`, `check-payments-write`, `rewards-write`, `batch-releases-write`, `chargebacks-write`) and with `customer-token-write`, which mints Customer Tokens Hush never revokes. Whatever the scopes, a workload can mint further Org API tokens of the same Unit user, which Hush never revokes"
	sourceIPsDesc    = "The IPv4 addresses the minted token works from; Unit refuses it from any other. This binds only the minted token: one the workload mints from it, from an allowed address, can work from anywhere. Set exactly one of `source_ips` and `all_source_ips = true`"
	allSourceIPsDesc = "Set to `true` to let the minted token work from any address. Set exactly one of `source_ips` and `all_source_ips = true`: leaving both out is refused, so a removed `source_ips` never widens the token silently"
	typeDesc         = "The type of access privilege"
	resourcesDesc    = "Restricts the minted token to some accounts or cards, one block per type. Unit restricts each type on its own: a `card` block leaves every account open, and an `account` block covers that account's cards, payments and transactions. Leave it out to reach every account and card. This binds only the minted token: one the workload mints from it reaches every account and card"
	resourceTypeDesc = "`account` or `card`"
	resourceIdsDesc  = "The Unit ids of the accounts or cards"
	allResourcesDesc = "Whether the minted token reaches every account and card: `resources` is not set"
)

const (
	notBoth     = "set source_ips or all_source_ips, not both"
	ipsRequired = "source_ips is required; set all_source_ips = true to allow any address"
)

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
		ValidateFunc: validation.StringLenBetween(0, 1000),
	}
	// Sets, as the Hush API sorts both: a list would show any other order as
	// a change.
	s["scopes"] = &schema.Schema{
		Description: scopesDesc,
		Type:        schema.TypeSet,
		Required:    true,
		MinItems:    1,
		Elem: &schema.Schema{
			Type:         schema.TypeString,
			ValidateFunc: validation.StringIsNotEmpty,
		},
	}
	s["source_ips"] = &schema.Schema{
		Description: sourceIPsDesc,
		Type:        schema.TypeSet,
		Optional:    true,
		Elem: &schema.Schema{
			Type:         schema.TypeString,
			ValidateFunc: validation.StringIsNotEmpty,
		},
	}
	s["all_source_ips"] = &schema.Schema{
		Description: allSourceIPsDesc,
		Type:        schema.TypeBool,
		Optional:    true,
	}
	s["resources"] = &schema.Schema{
		Description: resourcesDesc,
		Type:        schema.TypeSet,
		Optional:    true,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"type": {
				Description:  resourceTypeDesc,
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"account", "card"}, false),
			},
			// Unit reads an empty list as no restriction at all.
			"ids": {
				Description: resourceIdsDesc,
				Type:        schema.TypeSet,
				Required:    true,
				MinItems:    1,
				Elem: &schema.Schema{
					Type: schema.TypeString,
					ValidateFunc: validation.StringMatch(
						regexp.MustCompile(`^[1-9][0-9]*$`), "must be a Unit id: digits, no leading zero"),
				},
			},
		}},
	}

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
		"scopes": {
			Description: scopesDesc,
			Type:        schema.TypeSet,
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"source_ips": {
			Description: sourceIPsDesc,
			Type:        schema.TypeSet,
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"all_source_ips": {
			Description: allSourceIPsDesc,
			Type:        schema.TypeBool,
			Computed:    true,
		},
		"resources": {
			Description: resourcesDesc,
			Type:        schema.TypeSet,
			Computed:    true,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"type": {Description: resourceTypeDesc, Type: schema.TypeString, Computed: true},
				"ids": {
					Description: resourceIdsDesc,
					Type:        schema.TypeSet,
					Computed:    true,
					Elem:        &schema.Schema{Type: schema.TypeString},
				},
			}},
		},
		"all_resources": {
			Description: allResourcesDesc,
			Type:        schema.TypeBool,
			Computed:    true,
		},
		"type": {
			Description: typeDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
	}
}

func validateSourceIPs(_ context.Context, d *schema.ResourceDiff, _ any) error {
	c := d.GetRawConfig()
	return checkSourceIPs(c.GetAttr("source_ips"), c.GetAttr("all_source_ips"))
}

// checkSourceIPs mirrors the Hush API on the raw config, which tells an empty
// set from an omitted one. Unknown values are left to apply.
func checkSourceIPs(ips, all cty.Value) error {
	if !ips.IsKnown() || !all.IsKnown() {
		return nil
	}
	if !ips.IsNull() && ips.IsWhollyKnown() && ips.LengthInt() == 0 {
		return errors.New("source_ips cannot be empty; " + ipsRequired)
	}
	allIPs := !all.IsNull() && all.True()
	if allIPs && !ips.IsNull() {
		return errors.New(notBoth)
	}
	if !allIPs && ips.IsNull() {
		return errors.New(ipsRequired)
	}
	return nil
}

func validateResources(_ context.Context, d *schema.ResourceDiff, _ any) error {
	return checkResources(d.GetRawConfig().GetAttr("resources"))
}

// checkResources mirrors the Hush API, which takes one block per type. Unknown
// values are left to apply.
func checkResources(resources cty.Value) error {
	if resources.IsNull() || !resources.IsKnown() {
		return nil
	}
	seen := map[string]bool{}
	for it := resources.ElementIterator(); it.Next(); {
		_, r := it.Element()
		if !r.IsKnown() || r.IsNull() {
			continue
		}
		typ := r.GetAttr("type")
		if !typ.IsKnown() || typ.IsNull() {
			continue
		}
		if seen[typ.AsString()] {
			return fmt.Errorf("list each resource type once: %q is listed twice",
				typ.AsString())
		}
		seen[typ.AsString()] = true
	}
	return nil
}

// expandResources sorts the blocks by type and each one's ids, as the Hush API
// does.
func expandResources(d *schema.ResourceData) []client.UnitResource {
	var out []client.UnitResource
	for _, v := range d.Get("resources").(*schema.Set).List() {
		m := v.(map[string]any)
		var ids []string
		for _, id := range m["ids"].(*schema.Set).List() {
			ids = append(ids, id.(string))
		}
		sort.Strings(ids)
		out = append(out, client.UnitResource{Type: m["type"].(string), Ids: ids})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}

func flattenResources(resources []client.UnitResource) []any {
	out := make([]any, 0, len(resources))
	for _, r := range resources {
		out = append(out, map[string]any{"type": r.Type, "ids": r.Ids})
	}
	return out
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
