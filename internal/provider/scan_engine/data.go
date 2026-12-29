package scan_engine

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

func DataSource() *schema.Resource {
	return &schema.Resource{
		Description: "A scan engine of any type, read by ID or by name.",
		ReadContext: dataRead,
		Schema: map[string]*schema.Schema{
			"id": {
				Description:  "The engine's ID. Set either `id` or `name` to look the engine up.",
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ExactlyOneOf: []string{"id", "name"},
			},
			"name": {
				Description: "The engine's name. Set either `id` or `name` to look the engine up.",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
			},
			"type": {
				Description: "The engine's type, such as `lua`.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"display_name": {
				Description: "The name the engine is shown under.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"deployment_ids": {
				Description: deploymentIDsDesc,
				Type:        schema.TypeSet,
				Computed:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"supports_mask": {
				Description: "Whether a scan can mask what the engine finds.",
				Type:        schema.TypeBool,
				Computed:    true,
			},
		},
	}
}

func dataRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	engine, diags := findEngine(ctx, m.(*client.Client), d.Get("id").(string), d.Get("name").(string))
	if diags != nil {
		return diags
	}
	d.SetId(engine.ID)
	for key, value := range map[string]any{
		"name":           engine.Name,
		"type":           engine.Type,
		"display_name":   engine.DisplayName,
		"deployment_ids": engine.DeploymentIDs,
		"supports_mask":  engine.SupportsMask,
	} {
		if err := d.Set(key, value); err != nil {
			return diag.FromErr(err)
		}
	}
	return nil
}

func findEngine(ctx context.Context, c *client.Client, id, name string) (*client.ScanEngine, diag.Diagnostics) {
	if id != "" {
		engine, err := client.GetScanEngine(ctx, c, id)
		if client.IsNotFoundError(err) {
			return nil, diag.Errorf("no scan engine found with id: %s", id)
		}
		return engine, diag.FromErr(err)
	}
	engines, err := client.ListScanEngines(ctx, c)
	if err != nil {
		return nil, diag.FromErr(err)
	}
	for _, engine := range engines {
		if engine.Name == name {
			return &engine, nil
		}
	}
	return nil, diag.Errorf("no scan engine found with name: %s", name)
}
