package scan_engine

import (
	"context"
	"fmt"
	"maps"
	"regexp"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

const (
	nameDesc = "Unique name: lowercase letters, digits and dashes, starting with a letter or digit, " +
		"at most 63 characters. Fixed at creation."
	displayNameDesc   = "The name the engine is shown under, up to 60 characters."
	deploymentIDsDesc = "The deployments whose gateways run the engine."
)

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

func commonSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"name": {
			Description:  nameDesc,
			Type:         schema.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringMatch(namePattern, "must be lowercase letters, digits and dashes, starting with a letter or digit, at most 63 characters"),
		},
		"display_name": {
			Description:  displayNameDesc,
			Type:         schema.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotEmpty,
		},
		"deployment_ids": {
			Description: deploymentIDsDesc,
			Type:        schema.TypeSet,
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
	}
}

// engineType is what one type of scan engine adds to the common part. T is
// the engine as the API returns it.
type engineType[T interface{ Common() client.ScanEngine }] struct {
	name        string
	description string
	schema      map[string]*schema.Schema
	validate    schema.CustomizeDiffFunc
	// settings is the type's own part of a request body: the fields that
	// changed, which on a create are all that are set.
	settings func(d *schema.ResourceData) map[string]any
	flatten  func(d *schema.ResourceData, engine *T) map[string]any
}

func (t engineType[T]) resource() *schema.Resource {
	s := commonSchema()
	maps.Copy(s, t.schema)
	return &schema.Resource{
		Description: t.description,

		CreateContext: t.create,
		ReadContext:   t.read,
		UpdateContext: t.update,
		DeleteContext: deleteEngine,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		CustomizeDiff: t.validate,
		Schema:        s,
	}
}

func (t engineType[T]) create(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	input := t.settings(d)
	input["name"] = d.Get("name")
	input["display_name"] = d.Get("display_name")
	input["deployment_ids"] = d.Get("deployment_ids").(*schema.Set).List()
	engine, err := client.CreateScanEngine[T](ctx, m.(*client.Client), t.name, input)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId((*engine).Common().ID)
	return diag.FromErr(t.set(d, engine))
}

func (t engineType[T]) read(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	engine, err := client.GetTypedScanEngine[T](ctx, m.(*client.Client), d.Id(), t.name)
	if err != nil {
		if client.IsNotFoundError(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	return diag.FromErr(t.set(d, engine))
}

func (t engineType[T]) update(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	c := m.(*client.Client)
	if changes := t.settings(d); len(changes) > 0 {
		if err := client.UpdateTypedScanEngine(ctx, c, d.Id(), t.name, changes); err != nil {
			// Without this a secret that failed to change is in the state as
			// changed, and is never sent again.
			d.Partial(true)
			return diag.FromErr(err)
		}
	}
	changes := map[string]any{}
	if d.HasChange("display_name") {
		changes["display_name"] = d.Get("display_name")
	}
	if d.HasChange("deployment_ids") {
		changes["deployment_ids"] = d.Get("deployment_ids").(*schema.Set).List()
	}
	if len(changes) > 0 {
		if err := client.UpdateScanEngine(ctx, c, d.Id(), changes); err != nil {
			d.Partial(true)
			return diag.FromErr(err)
		}
	}
	return t.read(ctx, d, m)
}

func deleteEngine(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	err := client.DeleteScanEngine(ctx, m.(*client.Client), d.Id())
	if err != nil && !client.IsNotFoundError(err) {
		return diag.FromErr(err)
	}
	d.SetId("")
	return nil
}

func (t engineType[T]) set(d *schema.ResourceData, engine *T) error {
	common := (*engine).Common()
	values := t.flatten(d, engine)
	values["name"] = common.Name
	values["display_name"] = common.DisplayName
	values["deployment_ids"] = common.DeploymentIDs
	for key, value := range values {
		if err := d.Set(key, value); err != nil {
			return fmt.Errorf("setting %s: %w", key, err)
		}
	}
	return nil
}
