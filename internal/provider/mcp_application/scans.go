package mcp_application

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

const (
	scanDesc = "A scan of the results of calls to any of the application's tools, or to one tool, " +
		"with one scan engine. A tool's scan with an engine takes precedence over the " +
		"application's scan with that engine. One block per target and engine; a scan without " +
		"a block is removed, including one set elsewhere, such as in the console."
	scanTypeDesc = "The engine's type: 'builtin', one of Hush's own engines, or 'lua', one of the " +
		"organization's Lua scan engines."
	scanNameDesc = "The engine's name: 'pii_simple' or 'secrets' for 'builtin', or the name of " +
		"the Lua scan engine for 'lua', which must exist when the scan is set, and runs only on " +
		"the gateways of the deployments it is placed on."
	scanTargetTypeDesc = "'app' or 'tool'."
	scanTargetDesc     = "For 'tool', the tool's name (see `tools`). Unset for 'app'."
	scanActionDesc     = "'warn' lets a result through and flags the call in the activity log " +
		"when the scan finds something; 'disable' turns the engine off on the target, such " +
		"as on one tool of an application scanned with it."
)

var (
	scanNamePattern      = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)
	luaEngineNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
)

func scanSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"scan": {
			Description: scanDesc,
			Type:        schema.TypeSet,
			Optional:    true,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"type": {
					Description:  scanTypeDesc,
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(client.ScanTypes, false),
				},
				"name": {
					Description: scanNameDesc,
					Type:        schema.TypeString,
					Required:    true,
					ValidateFunc: validation.StringMatch(scanNamePattern,
						"must be lowercase letters, digits, '_' and '-'"),
				},
				"target_type": {
					Description:  scanTargetTypeDesc,
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(client.ScanTargetTypes, false),
				},
				"target": {
					Description: scanTargetDesc,
					Type:        schema.TypeString,
					Optional:    true,
				},
				"action": {
					Description:  scanActionDesc,
					Type:         schema.TypeString,
					Optional:     true,
					Default:      "warn",
					ValidateFunc: validation.StringInSlice(client.ScanActions, false),
				},
			}},
		},
	}
}

type scanKey struct{ scanType, name, targetType, target string }

func (k scanKey) String() string {
	if k.targetType == "app" {
		return fmt.Sprintf("%s %q on the app", k.scanType, k.name)
	}
	return fmt.Sprintf("%s %q on %s %q", k.scanType, k.name, k.targetType, k.target)
}

func scanKeyOf(block map[string]any) scanKey {
	return scanKey{
		scanType:   knownString(block["type"]),
		name:       knownString(block["name"]),
		targetType: knownString(block["target_type"]),
		target:     knownString(block["target"]),
	}
}

func scanMap(set any) map[scanKey]client.ScanIn {
	out := map[scanKey]client.ScanIn{}
	if set == nil {
		return out
	}
	for _, v := range set.(*schema.Set).List() {
		block := v.(map[string]any)
		out[scanKeyOf(block)] = client.ScanIn{Action: block["action"].(string)}
	}
	return out
}

func validateScans(d *schema.ResourceDiff) error {
	if err := validateTargetsSet(d, "scan", "scan", "tool"); err != nil {
		return err
	}
	if !d.NewValueKnown("scan") {
		return nil
	}
	seen := map[scanKey]bool{}
	for _, v := range d.Get("scan").(*schema.Set).List() {
		key := scanKeyOf(v.(map[string]any))
		if key.targetType == "app" && key.target != "" {
			return errors.New("scan: an 'app' scan takes no target")
		}
		if key.scanType == "builtin" && key.name != "" && !slices.Contains(client.BuiltInScanNames, key.name) {
			return fmt.Errorf("scan: %q is not one of the built-in engines %v", key.name, client.BuiltInScanNames)
		}
		if key.scanType == "lua" && key.name != "" && !luaEngineNamePattern.MatchString(key.name) {
			return fmt.Errorf("scan: %q cannot name a Lua scan engine, whose names are lowercase "+
				"letters, digits and '-'", key.name)
		}
		if key.name == "" || (key.target == "" && key.targetType != "app") {
			continue
		}
		if seen[key] {
			return fmt.Errorf("scan: %s has more than one block", key)
		}
		seen[key] = true
	}
	return nil
}

func validateLuaScanEngines(ctx context.Context, d *schema.ResourceDiff, c *client.Client) error {
	if !d.NewValueKnown("scan") {
		return nil
	}
	var names []string
	for _, v := range d.Get("scan").(*schema.Set).List() {
		key := scanKeyOf(v.(map[string]any))
		if key.scanType == "lua" && key.name != "" {
			names = append(names, key.name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	engines, err := client.ListScanEngines(ctx, c)
	if err != nil {
		return nil
	}
	for _, name := range names {
		if !slices.ContainsFunc(engines, func(e client.ScanEngine) bool {
			return e.Type == "lua" && e.Name == name
		}) {
			return fmt.Errorf("scan: the organization has no Lua scan engine %q", name)
		}
	}
	return nil
}

func validateScanToolNames(d *schema.ResourceDiff, appCatalogID string, tools []string) error {
	if !d.NewValueKnown("scan") {
		return nil
	}
	for _, v := range d.Get("scan").(*schema.Set).List() {
		key := scanKeyOf(v.(map[string]any))
		if key.targetType == "tool" && key.target != "" && !slices.Contains(tools, key.target) {
			return fmt.Errorf("scan: %q has no tool %q (see the hush_mcp_catalog_entry "+
				"data source for its tools)", appCatalogID, key.target)
		}
	}
	return nil
}

func applyScans(ctx context.Context, c *client.Client, d *schema.ResourceData) error {
	if !d.HasChange("scan") {
		return nil
	}
	previous, current := d.GetChange("scan")
	before, after := scanMap(previous), scanMap(current)
	for key, scan := range after {
		if old, ok := before[key]; ok && old == scan {
			continue
		}
		if err := client.SetScan(ctx, c, d.Id(), key.scanType, key.name, key.targetType, key.target, &scan); err != nil {
			return explainScanNotFound(key, err)
		}
	}
	for key := range before {
		if _, kept := after[key]; kept {
			continue
		}
		if err := client.SetScan(ctx, c, d.Id(), key.scanType, key.name, key.targetType, key.target, nil); err != nil {
			return fmt.Errorf("scan: %w", err)
		}
	}
	return nil
}

func explainScanNotFound(key scanKey, err error) error {
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		return fmt.Errorf("scan: %w", err)
	}
	lua, tool := key.scanType == "lua", key.targetType == "tool"
	switch {
	case lua && tool:
		return fmt.Errorf("scan: the organization has no Lua scan engine %q, or the application "+
			"has no tool %q (see its tools attribute): %w", key.name, key.target, err)
	case lua:
		return fmt.Errorf("scan: the organization has no Lua scan engine %q: %w", key.name, err)
	case tool:
		return fmt.Errorf("scan: the application has no tool %q (see its tools attribute): %w", key.target, err)
	}
	return fmt.Errorf("scan: %w", err)
}

func flattenScans(scans []client.Scan) []any {
	out := make([]any, 0, len(scans))
	for _, s := range scans {
		out = append(out, map[string]any{
			"type":        s.Type,
			"name":        s.Name,
			"target_type": s.TargetType,
			"target":      deref(s.Target),
			"action":      s.Action,
		})
	}
	return out
}
