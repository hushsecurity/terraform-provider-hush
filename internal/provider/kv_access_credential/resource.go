package kv_access_credential

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/credutil"
	"github.com/hushsecurity/terraform-provider-hush/internal/resourcetags"
)

func Resource() *schema.Resource {
	return &schema.Resource{
		Description:   "Manage key-value access credentials in the Hush Security platform. A KV credential stores a set of key-value pairs.",
		CreateContext: kvAccessCredentialCreate,
		ReadContext:   kvAccessCredentialRead,
		UpdateContext: kvAccessCredentialUpdate,
		DeleteContext: kvAccessCredentialDelete,
		CustomizeDiff: credutil.ForbidDeploymentIDsChange,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: KVAccessCredentialResourceSchema(),
	}
}

func kvAccessCredentialCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)

	deploymentIDs := make([]string, 0)
	if v, ok := d.GetOk("deployment_ids"); ok {
		list := v.([]any)
		for _, item := range list {
			deploymentIDs = append(deploymentIDs, item.(string))
		}
	}

	items := make([]client.KVItem, 0)
	if v, ok := d.GetOk("items"); ok {
		itemsList := v.([]any)
		for _, item := range itemsList {
			itemMap := item.(map[string]any)
			items = append(items, client.KVItem{
				Key:   itemMap["key"].(string),
				Value: itemMap["value"].(string),
			})
		}
	}

	input := &client.CreateKVAccessCredentialInput{
		Name:          d.Get("name").(string),
		Description:   d.Get("description").(string),
		Tags:          resourcetags.Get(d),
		DeploymentIDs: deploymentIDs,
		SecretStoreID: d.Get("secret_store_id").(string),
		Items:         items,
	}

	credential, err := client.CreateKVAccessCredential(ctx, c, input)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(credential.ID)

	return kvAccessCredentialRead(ctx, d, meta)
}

func kvAccessCredentialRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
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

	credential, err := client.GetKVAccessCredential(ctx, c, id)
	if err != nil {
		// Handle 404 by removing from state
		if apiErr, ok := err.(*client.APIError); ok && apiErr.StatusCode == http.StatusNotFound {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	d.SetId(credential.ID)

	if err := d.Set("name", credential.Name); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("description", credential.Description); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("tags", resourcetags.Flatten(credential.Tags)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("deployment_ids", credential.DeploymentIDs); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("keys", credential.Keys); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("type", string(credential.Type)); err != nil {
		return diag.FromErr(err)
	}
	if err := d.Set("secret_store_id", credential.SecretStoreID); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func kvAccessCredentialUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)
	id := d.Id()

	input := &client.UpdateKVAccessCredentialInput{}

	if d.HasChange("name") {
		name := d.Get("name").(string)
		input.Name = &name
	}

	if d.HasChange("description") {
		description := d.Get("description").(string)
		input.Description = &description
	}

	input.Tags = resourcetags.Update(d)

	if d.HasChange("secret_store_id") {
		secretStoreID := d.Get("secret_store_id").(string)
		input.SecretStoreID = client.NewSecretStoreIDUpdate(secretStoreID)
	}

	if d.HasChange("items") {
		items := make([]client.KVItem, 0)
		if v, ok := d.GetOk("items"); ok {
			for _, item := range v.([]any) {
				itemMap := item.(map[string]any)
				items = append(items, client.KVItem{
					Key:   itemMap["key"].(string),
					Value: itemMap["value"].(string),
				})
			}
		}
		input.Items = items
	}

	_, err := client.UpdateKVAccessCredential(ctx, c, id, input)
	if err != nil {
		return diag.FromErr(err)
	}

	return kvAccessCredentialRead(ctx, d, meta)
}

func kvAccessCredentialDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)
	id := d.Id()

	err := client.DeleteAccessCredential(ctx, c, id)
	if err != nil {
		if apiErr, ok := err.(*client.APIError); ok && apiErr.StatusCode == http.StatusNotFound {
			return nil
		}
		return diag.FromErr(err)
	}

	return nil
}
