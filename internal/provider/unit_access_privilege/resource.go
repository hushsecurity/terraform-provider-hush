package unit_access_privilege

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

func Resource() *schema.Resource {
	return &schema.Resource{
		Description:   "Manage Unit access privileges in the Hush Security platform: the scopes of the Org API tokens issued with a `hush_unit_access_credential`, the addresses they work from and the accounts or cards they reach. The addresses and the accounts or cards bind only the minted token: a workload can mint further tokens of the same Unit user, with the same scopes and neither limit, which Hush never revokes.",
		CreateContext: resourceCreate,
		ReadContext:   resourceRead,
		UpdateContext: resourceUpdate,
		DeleteContext: resourceDelete,
		CustomizeDiff: customdiff.All(validateSourceIPs, validateResources),
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: ResourceSchema(),
	}
}

func expandGrant(d *schema.ResourceData) client.UnitGrant {
	return client.UnitGrant{
		Scopes:       sortedSet(d, "scopes"),
		SourceIPs:    sortedSet(d, "source_ips"),
		AllSourceIPs: d.Get("all_source_ips").(bool),
		Resources:    expandResources(d),
	}
}

func resourceCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)

	input := &client.CreateUnitAccessPrivilegeInput{
		Name:        d.Get("name").(string),
		Description: d.Get("description").(string),
		Grant:       expandGrant(d),
	}

	privilege, err := client.CreateUnitAccessPrivilege(ctx, c, input)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(privilege.ID)

	return resourceRead(ctx, d, meta)
}

func resourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)

	id := d.Id()
	if id == "" {
		if v, ok := d.GetOk("id"); ok {
			id = v.(string)
		}
	}

	if id == "" {
		return diag.Errorf("id is required")
	}

	privilege, err := client.GetUnitAccessPrivilege(ctx, c, id)
	if err != nil {
		if apiErr, ok := err.(*client.APIError); ok && apiErr.StatusCode == http.StatusNotFound {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	d.SetId(privilege.ID)

	fields := map[string]any{
		"name":           privilege.Name,
		"description":    privilege.Description,
		"scopes":         privilege.Scopes,
		"source_ips":     privilege.SourceIPs,
		"all_source_ips": privilege.AllSourceIPs,
		"resources":      flattenResources(privilege.Resources),
		"all_resources":  privilege.AllResources,
		"type":           privilege.Type,
	}

	for field, value := range fields {
		if err := d.Set(field, value); err != nil {
			return diag.FromErr(err)
		}
	}

	return nil
}

func resourceUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)
	id := d.Id()

	input := &client.UpdateUnitAccessPrivilegeInput{}

	if d.HasChange("name") {
		v := d.Get("name").(string)
		input.Name = &v
	}
	if d.HasChange("description") {
		v := d.Get("description").(string)
		input.Description = &v
	}
	// Every grant field goes with any change to one, so a switch between
	// source_ips and all_source_ips lands in one request.
	if d.HasChanges("scopes", "source_ips", "all_source_ips", "resources") {
		grant := expandGrant(d)
		input.Grant = &grant
	}

	_, err := client.UpdateUnitAccessPrivilege(ctx, c, id, input)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceRead(ctx, d, meta)
}

func resourceDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)
	id := d.Id()

	err := client.DeleteAccessPrivilege(ctx, c, id)
	if err != nil {
		if apiErr, ok := err.(*client.APIError); ok && apiErr.StatusCode == http.StatusNotFound {
			return nil
		}
		return diag.FromErr(err)
	}

	return nil
}
