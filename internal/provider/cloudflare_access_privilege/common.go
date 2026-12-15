package cloudflare_access_privilege

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"sort"
	"unicode/utf8"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/accessname"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

const (
	idDesc               = "The unique identifier of the Cloudflare access privilege"
	nameDesc             = "The name of the Cloudflare access privilege"
	descriptionDesc      = "The description of the Cloudflare access privilege"
	grantsDesc           = "What each token may do: 1 to 10 grants, in order, with at least one `allow`. Each grant is one policy of the token. Reordering the grants issues new tokens"
	effectDesc           = "`allow` or `deny`. Cloudflare denies what no grant allows, so a `deny` only narrows an `allow`"
	permissionGroupsDesc = "1 to 50 Cloudflare permission groups, by their exact API names, such as `DNS Write` or `Zone Read` (`Write` where the dashboard says `Edit`). The access manager looks each one up when it issues a token, so an unknown name, or one that does not apply to `resources.type`, fails the policy, not the plan"
	resourcesDesc        = "What the grant reaches. Set only the fields of `type`"
	resourceTypeDesc     = "`account` (the whole account), `zones`, `r2_buckets` or `worker_scripts`"
	zonesDesc            = "For `zones`: 1 to 300 zone IDs, 32 lowercase hex characters each"
	allZonesDesc         = "For `zones`: every zone of the account, including zones added later. A `zones` grant sets `zones` or `all_zones = true`, so the widest grant never comes from leaving `zones` out"
	bucketsDesc          = "For `r2_buckets`: 1 to 300 R2 bucket names. Names are not checked against the account"
	allBucketsDesc       = "For `r2_buckets`: every bucket of the account, including buckets created later. An `r2_buckets` grant sets `buckets` or `all_buckets = true`"
	jurisdictionDesc     = "For `r2_buckets`: `default`, `eu`, `fedramp` or `us`. All `r2_buckets` grants of a privilege share one jurisdiction, as the delivered `endpoint` names one. Defaults to `default`"
	scriptsDesc          = "For `worker_scripts`: 1 to 800 Worker tags, 32 lowercase hex characters each. A tag survives a rename of the Worker, but not a delete and recreate. Not the Worker's name: Cloudflare takes a name, but the token then has no access to the Worker"
	allScriptsDesc       = "For `worker_scripts`: every Worker of the account. A `worker_scripts` grant sets `scripts` or `all_scripts = true`"
	clientIPDesc         = "The addresses the tokens work from. Set `in`, or `all_ips = true` for any address"
	inDesc               = "1 to 50 CIDRs the tokens work from, such as `192.0.2.0/24`, or `192.0.2.1/32` for one address"
	notInDesc            = "Up to 50 CIDRs the tokens do not work from, inside `in` or, with `all_ips`, anywhere. An `in` CIDR inside a `not_in` one is refused, as the token would work from no address in it"
	allIPsDesc           = "Let the tokens work from any address, except `not_in`"
	typeDesc             = "The type of access privilege"
)

// Cloudflare's limits, as the Hush API applies them: 10 policies per token
// and 300 top-level resources per policy; Worker tags nest under the account.
const (
	maxGrants           = 10
	maxPermissionGroups = 50
	maxZones            = 300
	maxBuckets          = 300
	maxScripts          = 800
	maxCIDRs            = 50
)

const defaultJurisdiction = "default"

var (
	effects       = []string{"allow", "deny"}
	resourceTypes = []string{"account", "zones", "r2_buckets", "worker_scripts"}
	jurisdictions = []string{defaultJurisdiction, "eu", "fedramp", "us"}
	// A zone id or a Worker tag goes into a token resource name, where a "*"
	// would widen what the token reaches.
	hexIDRe = regexp.MustCompile(`^[0-9a-f]{32}$`)
	// R2's bucket naming rules, as the Hush API checks them: a "*" in a name
	// would widen what the token reaches.
	bucketRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)
)

// resourceField is a resources field that belongs to one type. The list and
// its flag ask for some values or for all of them.
type resourceField struct {
	owner string
	unit  string // what the list holds, for messages
}

var resourceFields = map[string]resourceField{
	"zones":        {owner: "zones", unit: "zone"},
	"all_zones":    {owner: "zones"},
	"buckets":      {owner: "r2_buckets", unit: "bucket"},
	"all_buckets":  {owner: "r2_buckets"},
	"jurisdiction": {owner: "r2_buckets"},
	"scripts":      {owner: "worker_scripts", unit: "Worker"},
	"all_scripts":  {owner: "worker_scripts"},
}

// listAndFlag names each type's list and the flag for all of its values.
var listAndFlag = map[string][2]string{
	"zones":          {"zones", "all_zones"},
	"r2_buckets":     {"buckets", "all_buckets"},
	"worker_scripts": {"scripts", "all_scripts"},
}

func validateScriptTag(v any, k string) ([]string, []error) {
	if s := v.(string); !hexIDRe.MatchString(s) {
		return nil, []error{fmt.Errorf(
			"%s: a script is the Worker's tag, 32 lowercase hex characters, not its name; got %q", k, s)}
	}
	return nil, nil
}

// validateCIDR mirrors the Hush API, which refuses a bare address, a zone, a
// /0 and host bits. It also asks for the canonical form, which the API
// stores: another spelling would show as a change after every apply.
func validateCIDR(v any, k string) ([]string, []error) {
	s := v.(string)
	p, err := netip.ParsePrefix(s)
	if err != nil {
		return nil, []error{fmt.Errorf(
			"%s: invalid CIDR %q; write a network such as 192.0.2.0/24, or 192.0.2.1/32 for one address", k, s)}
	}
	// The API prints these in a form Go does not, so the state would never match.
	if p.Addr().Is4In6() {
		return nil, []error{fmt.Errorf("%s: %q is an IPv4-mapped IPv6 network; write the IPv4 network", k, s)}
	}
	if p.Bits() == 0 {
		return nil, []error{fmt.Errorf(
			"%s: %q covers every address, which Cloudflare refuses; set all_ips = true for every address", k, s)}
	}
	if m := p.Masked(); m != p {
		return nil, []error{fmt.Errorf(
			"%s: %q has host bits set; use %s for the network, or %s/%d for one address",
			k, s, m, p.Addr(), p.Addr().BitLen())}
	}
	if p.String() != s {
		return nil, []error{fmt.Errorf("%s: write %q as %q, the form Hush stores", k, s, p.String())}
	}
	return nil, nil
}

// suppressDefaultJurisdiction treats an omitted jurisdiction as "default",
// which the API returns for it. Not Computed: removing a jurisdiction must
// plan the change back to "default".
func suppressDefaultJurisdiction(_, old, new string, _ *schema.ResourceData) bool {
	norm := func(v string) string {
		if v == "" {
			return defaultJurisdiction
		}
		return v
	}
	return norm(old) == norm(new)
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

func stringSet(desc string, maxItems int, validate func(any, string) ([]string, []error)) *schema.Schema {
	return &schema.Schema{
		Description: desc,
		Type:        schema.TypeSet,
		Optional:    true,
		MaxItems:    maxItems,
		Elem:        &schema.Schema{Type: schema.TypeString, ValidateFunc: validate},
	}
}

func optionalBool(desc string) *schema.Schema {
	return &schema.Schema{Description: desc, Type: schema.TypeBool, Optional: true}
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
	// A list: each grant is a token policy, and the API keeps their order.
	s["grants"] = &schema.Schema{
		Description: grantsDesc,
		Type:        schema.TypeList,
		Required:    true,
		MinItems:    1,
		MaxItems:    maxGrants,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"effect": {
					Description:  effectDesc,
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(effects, false),
				},
				// Sets, here and below, as the API sorts them: a list would show
				// any other order as a change.
				"permission_groups": {
					Description: permissionGroupsDesc,
					Type:        schema.TypeSet,
					Required:    true,
					MinItems:    1,
					MaxItems:    maxPermissionGroups,
					Elem: &schema.Schema{
						Type:         schema.TypeString,
						ValidateFunc: validation.StringLenBetween(1, 100),
					},
				},
				"resources": {
					Description: resourcesDesc,
					Type:        schema.TypeList,
					Required:    true,
					MinItems:    1,
					MaxItems:    1,
					Elem: &schema.Resource{
						Schema: map[string]*schema.Schema{
							"type": {
								Description:  resourceTypeDesc,
								Type:         schema.TypeString,
								Required:     true,
								ValidateFunc: validation.StringInSlice(resourceTypes, false),
							},
							"zones": stringSet(zonesDesc, maxZones,
								validation.StringMatch(hexIDRe, "a zone is its ID, 32 lowercase hex characters")),
							"all_zones": optionalBool(allZonesDesc),
							"buckets": stringSet(bucketsDesc, maxBuckets, validation.StringMatch(bucketRe,
								"a bucket name must be 3-63 lowercase letters, digits or '-', with no '-' at either end")),
							"all_buckets": optionalBool(allBucketsDesc),
							"jurisdiction": {
								Description:      jurisdictionDesc,
								Type:             schema.TypeString,
								Optional:         true,
								ValidateFunc:     validation.StringInSlice(jurisdictions, false),
								DiffSuppressFunc: suppressDefaultJurisdiction,
							},
							"scripts":     stringSet(scriptsDesc, maxScripts, validateScriptTag),
							"all_scripts": optionalBool(allScriptsDesc),
						},
					},
				},
			},
		},
	}
	s["client_ip"] = &schema.Schema{
		Description: clientIPDesc,
		Type:        schema.TypeList,
		Required:    true,
		MinItems:    1,
		MaxItems:    1,
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"in":      stringSet(inDesc, maxCIDRs, validateCIDR),
				"not_in":  stringSet(notInDesc, maxCIDRs, validateCIDR),
				"all_ips": optionalBool(allIPsDesc),
			},
		},
	}

	return s
}

func computedSet(desc string) *schema.Schema {
	return &schema.Schema{
		Description: desc,
		Type:        schema.TypeSet,
		Computed:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
	}
}

func computed(desc string, typ schema.ValueType) *schema.Schema {
	return &schema.Schema{Description: desc, Type: typ, Computed: true}
}

func DataSourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"id": {
			Description: idDesc,
			Type:        schema.TypeString,
			Required:    true,
		},
		"name":        computed(nameDesc, schema.TypeString),
		"description": computed(descriptionDesc, schema.TypeString),
		"grants": {
			Description: grantsDesc,
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"effect":            computed(effectDesc, schema.TypeString),
					"permission_groups": computedSet(permissionGroupsDesc),
					"resources": {
						Description: resourcesDesc,
						Type:        schema.TypeList,
						Computed:    true,
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"type":         computed(resourceTypeDesc, schema.TypeString),
								"zones":        computedSet(zonesDesc),
								"all_zones":    computed(allZonesDesc, schema.TypeBool),
								"buckets":      computedSet(bucketsDesc),
								"all_buckets":  computed(allBucketsDesc, schema.TypeBool),
								"jurisdiction": computed(jurisdictionDesc, schema.TypeString),
								"scripts":      computedSet(scriptsDesc),
								"all_scripts":  computed(allScriptsDesc, schema.TypeBool),
							},
						},
					},
				},
			},
		},
		"client_ip": {
			Description: clientIPDesc,
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"in":      computedSet(inDesc),
					"not_in":  computedSet(notInDesc),
					"all_ips": computed(allIPsDesc, schema.TypeBool),
				},
			},
		},
		"type": computed(typeDesc, schema.TypeString),
	}
}

func validatePrivilege(_ context.Context, d *schema.ResourceDiff, _ any) error {
	c := d.GetRawConfig()
	if err := checkGrants(c.GetAttr("grants")); err != nil {
		return err
	}
	return checkClientIP(c.GetAttr("client_ip"))
}

// checkGrants mirrors the Hush API on the raw config, which tells an empty
// set from an omitted flag, and a field set to false from one left out.
// Unknown values are left to apply.
func checkGrants(grants cty.Value) error {
	if !grants.IsKnown() || grants.IsNull() {
		return nil
	}
	allow, effectUnknown := false, false
	jurisdictionsSeen := map[string]bool{}
	i := 0
	for it := grants.ElementIterator(); it.Next(); i++ {
		_, g := it.Element()
		if !g.IsKnown() || g.IsNull() {
			effectUnknown = true
			continue
		}
		switch e := g.GetAttr("effect"); {
		case !e.IsKnown():
			effectUnknown = true
		case !e.IsNull() && e.AsString() == "allow":
			allow = true
		}
		res := g.GetAttr("resources")
		if !res.IsKnown() || res.IsNull() || res.LengthInt() == 0 {
			continue
		}
		path := fmt.Sprintf("grants.%d.resources", i)
		if err := checkResources(path, res.Index(cty.NumberIntVal(0)), jurisdictionsSeen); err != nil {
			return err
		}
	}
	// Cloudflare denies what no policy allows, so a deny alone grants nothing.
	if i > 0 && !allow && !effectUnknown {
		return errors.New(`no grant has effect "allow"; a deny only narrows an allow`)
	}
	if len(jurisdictionsSeen) > 1 {
		names := make([]string, 0, len(jurisdictionsSeen))
		for j := range jurisdictionsSeen {
			names = append(names, j)
		}
		sort.Strings(names)
		return fmt.Errorf("r2_buckets grants name the jurisdictions %v; all r2_buckets grants share one", names)
	}
	return nil
}

// checkResources refuses a field of another type, even as false or empty, as
// the API does, and asks each type for its list or its flag, never neither.
func checkResources(path string, r cty.Value, jurisdictionsSeen map[string]bool) error {
	if !r.IsKnown() || r.IsNull() {
		return nil
	}
	typ := r.GetAttr("type")
	if !typ.IsKnown() || typ.IsNull() {
		return nil
	}
	t := typ.AsString()
	names := make([]string, 0, len(resourceFields))
	for name := range resourceFields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		f := resourceFields[name]
		if v := r.GetAttr(name); f.owner != t && v.IsKnown() && !v.IsNull() {
			return fmt.Errorf("%s: %s applies only to type %q; remove it from a %q grant", path, name, f.owner, t)
		}
	}
	if t == "r2_buckets" {
		j := r.GetAttr("jurisdiction")
		switch {
		case !j.IsKnown():
		case j.IsNull():
			jurisdictionsSeen[defaultJurisdiction] = true
		default:
			jurisdictionsSeen[j.AsString()] = true
		}
	}
	lf, ok := listAndFlag[t]
	if !ok {
		return nil
	}
	return checkListOrAll(path, r.GetAttr(lf[0]), r.GetAttr(lf[1]), lf[0], lf[1], resourceFields[lf[0]].unit)
}

// checkListOrAll asks for the list or the flag: every value comes only from
// the flag, never from leaving the list out.
func checkListOrAll(path string, list, flag cty.Value, listName, flagName, unit string) error {
	if !list.IsKnown() || !flag.IsKnown() {
		return nil
	}
	hasList := !list.IsNull()
	if hasList && list.IsWhollyKnown() && list.LengthInt() == 0 {
		return fmt.Errorf("%s: %s cannot be empty; set %s = true for every %s", path, listName, flagName, unit)
	}
	all := !flag.IsNull() && flag.True()
	if hasList && all {
		return fmt.Errorf("%s: set %s or %s = true, not both", path, listName, flagName)
	}
	if !hasList && !all {
		return fmt.Errorf("%s: set %s, or %s = true for every %s", path, listName, flagName, unit)
	}
	return nil
}

// checkClientIP mirrors the Hush API: in or all_ips, so a removed in never
// leaves not_in alone, which would read as every other address.
func checkClientIP(clientIP cty.Value) error {
	if !clientIP.IsKnown() || clientIP.IsNull() || clientIP.LengthInt() == 0 {
		return nil
	}
	c := clientIP.Index(cty.NumberIntVal(0))
	if !c.IsKnown() || c.IsNull() {
		return nil
	}
	in, notIn := c.GetAttr("in"), c.GetAttr("not_in")
	if err := checkListOrAll("client_ip", in, c.GetAttr("all_ips"), "in", "all_ips", "address"); err != nil {
		return err
	}
	return checkCoveredIn(knownStrings(in), knownStrings(notIn))
}

// checkCoveredIn refuses an in network inside a not_in one: Cloudflare takes
// it, and the token then gets 401 from every address in it.
func checkCoveredIn(in, notIn []string) error {
	for _, i := range in {
		ip, err := netip.ParsePrefix(i)
		if err != nil {
			continue
		}
		for _, n := range notIn {
			np, err := netip.ParsePrefix(n)
			if err != nil || ip.Addr().Is4() != np.Addr().Is4() {
				continue
			}
			if np.Bits() <= ip.Bits() && np.Contains(ip.Addr()) {
				return fmt.Errorf("client_ip: in %s is covered by not_in %s, so the token would work from no address in it", i, n)
			}
		}
	}
	return nil
}

// knownStrings returns the known string elements of a set or list.
func knownStrings(v cty.Value) []string {
	if !v.IsKnown() || v.IsNull() {
		return nil
	}
	var out []string
	for it := v.ElementIterator(); it.Next(); {
		_, e := it.Element()
		if e.IsKnown() && !e.IsNull() {
			out = append(out, e.AsString())
		}
	}
	return out
}

// expandGrants builds the grants the API takes: each resources holds only its
// type's fields, so no field needs a null. A list and its flag go as
// configured, never the wider flag alone: should a contradiction pass the
// plan check, the API refuses it.
func expandGrants(d *schema.ResourceData) []client.CloudflareGrant {
	raw := d.Get("grants").([]any)
	grants := make([]client.CloudflareGrant, 0, len(raw))
	for _, item := range raw {
		g := item.(map[string]any)
		grant := client.CloudflareGrant{
			Effect:           g["effect"].(string),
			PermissionGroups: setStrings(g["permission_groups"]),
		}
		if res := g["resources"].([]any); len(res) > 0 && res[0] != nil {
			grant.Resources = expandResources(res[0].(map[string]any))
		}
		grants = append(grants, grant)
	}
	return grants
}

func expandResources(r map[string]any) client.CloudflareResources {
	out := client.CloudflareResources{Type: r["type"].(string)}
	switch out.Type {
	case "zones":
		out.AllZones = r["all_zones"].(bool)
		out.Zones = setStrings(r["zones"])
	case "r2_buckets":
		out.AllBuckets = r["all_buckets"].(bool)
		out.Buckets = setStrings(r["buckets"])
		out.Jurisdiction = r["jurisdiction"].(string)
	case "worker_scripts":
		out.AllScripts = r["all_scripts"].(bool)
		out.Scripts = setStrings(r["scripts"])
	}
	return out
}

func expandClientIP(d *schema.ResourceData) client.CloudflareClientIP {
	var out client.CloudflareClientIP
	raw := d.Get("client_ip").([]any)
	if len(raw) == 0 || raw[0] == nil {
		return out
	}
	c := raw[0].(map[string]any)
	// Both as configured, as in expandResources: never all_ips alone for an in.
	out.AllIPs = c["all_ips"].(bool)
	out.In = setStrings(c["in"])
	out.NotIn = setStrings(c["not_in"])
	return out
}

func setStrings(v any) []string {
	set, ok := v.(*schema.Set)
	if !ok || set.Len() == 0 {
		return nil
	}
	out := make([]string, 0, set.Len())
	for _, e := range set.List() {
		out = append(out, e.(string))
	}
	sort.Strings(out)
	return out
}

func flattenGrants(grants []client.CloudflareGrant) []any {
	out := make([]any, 0, len(grants))
	for _, g := range grants {
		r := g.Resources
		out = append(out, map[string]any{
			"effect":            g.Effect,
			"permission_groups": g.PermissionGroups,
			"resources": []any{map[string]any{
				"type":         r.Type,
				"zones":        r.Zones,
				"all_zones":    r.AllZones,
				"buckets":      r.Buckets,
				"all_buckets":  r.AllBuckets,
				"jurisdiction": r.Jurisdiction,
				"scripts":      r.Scripts,
				"all_scripts":  r.AllScripts,
			}},
		})
	}
	return out
}

func flattenClientIP(c client.CloudflareClientIP) []any {
	return []any{map[string]any{
		"in":      c.In,
		"not_in":  c.NotIn,
		"all_ips": c.AllIPs,
	}}
}
