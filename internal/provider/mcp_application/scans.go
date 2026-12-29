package mcp_application

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

const (
	scanDesc = "A scan of what tools return for sensitive data, by one of the organization's scan engines: of " +
		"the results of all the application's tools, of its tools of one class, or of one tool. A call's " +
		"arguments aren't scanned. For the same " +
		"engine, a tool's scan takes precedence over its class's, and a class's over the application's. " +
		"Each target takes one scan per engine. The configuration is the full list: a scan that isn't in " +
		"it is removed, including one set elsewhere, such as in the console."
	scanEngineIDDesc = "The scan engine's ID, from its resource or the `hush_scan_engine` data source."
	scanActionDesc   = "What happens to a result the engine finds something in: 'warn' (the default) lets it " +
		"through and flags the call in the activity log, 'mask' hides what was found, and 'block' returns an " +
		"error instead of the result. The tool has already run by then, so 'block' doesn't undo what the call did. " +
		"A Microsoft Purview engine can't mask, and a Lua one only with `supports_mask`. 'disable' turns the engine off for the target, such as " +
		"for one tool of an application that is scanned."
	scanFailModeDesc = "What happens to a result the engine fails to scan: 'open' (the default) lets it through, " +
		"'closed' returns an error instead. A result the gateway can't get scanned at all, such as when its " +
		"scanner is down, is let through with either."
)

func scanSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"scan": {
			Description: scanDesc,
			Type:        schema.TypeSet,
			Optional:    true,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"engine_id": {
					Description: scanEngineIDDesc,
					Type:        schema.TypeString,
					Required:    true,
				},
				"target_type": {
					Description:  rateLimitTargetTypeDesc,
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(client.TargetTypes, false),
				},
				"target": {
					Description: rateLimitTargetDesc,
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
				"fail_mode": {
					Description:  scanFailModeDesc,
					Type:         schema.TypeString,
					Optional:     true,
					Default:      "open",
					ValidateFunc: validation.StringInSlice(client.ScanFailModes, false),
				},
			}},
		},
	}
}

type scanKey struct{ engineID, targetType, target string }

func scanMap(set any) map[scanKey]client.ScanIn {
	out := map[scanKey]client.ScanIn{}
	for _, v := range set.(*schema.Set).List() {
		scan := v.(map[string]any)
		key := scanKey{scan["engine_id"].(string), scan["target_type"].(string), scan["target"].(string)}
		out[key] = client.ScanIn{Action: scan["action"].(string), FailMode: scan["fail_mode"].(string)}
	}
	return out
}

// validateScans is validateRateLimits for scans, of which a target may have
// one for each engine.
func validateScans(d *schema.ResourceDiff) error {
	if err := validateTargetsSet(d, "scan", "scan", "group", "tool"); err != nil {
		return err
	}
	if !d.NewValueKnown("scan") {
		return nil
	}
	seen := map[scanKey]bool{}
	for _, v := range d.Get("scan").(*schema.Set).List() {
		scan := v.(map[string]any)
		key := scanKey{scan["engine_id"].(string), scan["target_type"].(string), scan["target"].(string)}
		if key.targetType == "app" && key.target != "" {
			return errors.New("scan: an 'app' scan takes no target")
		}
		if key.targetType == "group" && key.target != "" && !slices.Contains(client.ToolTypes, key.target) {
			return fmt.Errorf("scan: group %q is not one of %v", key.target, client.ToolTypes)
		}
		if key.engineID == "" || (key.target == "" && key.targetType != "app") {
			continue // not known yet
		}
		if seen[key] {
			return fmt.Errorf("scan: %s %q has more than one scan by engine %s", key.targetType, key.target, key.engineID)
		}
		seen[key] = true
	}
	return nil
}

// applyScans sets every scan that is new or changed, and removes those that
// are gone.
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
		if err := client.SetScan(ctx, c, d.Id(), key.engineID, key.targetType, key.target, &scan); err != nil {
			return fmt.Errorf("scan: %w", err)
		}
	}
	for key := range before {
		if _, kept := after[key]; kept {
			continue
		}
		if err := client.SetScan(ctx, c, d.Id(), key.engineID, key.targetType, key.target, nil); err != nil {
			return fmt.Errorf("scan: %w", err)
		}
	}
	return nil
}

func flattenScans(scans []client.Scan) []any {
	out := make([]any, 0, len(scans))
	for _, scan := range scans {
		out = append(out, map[string]any{
			"engine_id":   scan.EngineID,
			"target_type": scan.TargetType,
			"target":      deref(scan.Target),
			"action":      scan.Action,
			"fail_mode":   scan.FailMode,
		})
	}
	return out
}
