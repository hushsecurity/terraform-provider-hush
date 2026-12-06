package aws_access_key_access_credential

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/customdiff"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/credutil"
	"github.com/hushsecurity/terraform-provider-hush/internal/resourcetags"
	"github.com/hushsecurity/terraform-provider-hush/internal/writeonly"
)

func Resource() *schema.Resource {
	return &schema.Resource{
		Description:   "Manage AWS access key dynamic access credentials in the Hush Security platform.",
		CreateContext: resourceCreate,
		ReadContext:   resourceRead,
		UpdateContext: resourceUpdate,
		DeleteContext: resourceDelete,
		CustomizeDiff: customdiff.All(validateKeyPairing, credutil.ForbidDeploymentIDsChange),
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: ResourceSchema(),
	}
}

func validateKeyPairing(_ context.Context, d *schema.ResourceDiff, _ any) error {
	hasKeyID := writeonly.IsSet(d, "access_key_id_value")
	hasSecret := writeonly.IsSet(d, "secret_access_key")
	hasSecretWO := writeonly.IsSet(d, "secret_access_key_wo")

	if hasKeyID && !hasSecret && !hasSecretWO && d.Id() == "" {
		return fmt.Errorf("access_key_id_value requires one of secret_access_key or secret_access_key_wo")
	}
	return nil
}

func resourceCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)

	deploymentIDs := make([]string, 0)
	if v, ok := d.GetOk("deployment_ids"); ok {
		for _, item := range v.([]any) {
			deploymentIDs = append(deploymentIDs, item.(string))
		}
	}

	secretAccessKey := getSecretAccessKey(d)

	input := &client.CreateAWSAccessKeyAccessCredentialInput{
		Name:               d.Get("name").(string),
		Description:        d.Get("description").(string),
		Tags:               resourcetags.Get(d),
		DeploymentIDs:      deploymentIDs,
		SecretStoreID:      d.Get("secret_store_id").(string),
		AccessKeyID:        d.Get("access_key_id_value").(string),
		SecretAccessKey:    secretAccessKey,
		PermissionBoundary: d.Get("permission_boundary").(bool),
	}

	credential, err := client.CreateAWSAccessKeyAccessCredential(ctx, c, input)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(credential.ID)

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

	credential, err := client.GetAWSAccessKeyAccessCredential(ctx, c, id)
	if err != nil {
		if apiErr, ok := err.(*client.APIError); ok && apiErr.StatusCode == http.StatusNotFound {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	d.SetId(credential.ID)

	fields := map[string]any{
		"name":                credential.Name,
		"description":         credential.Description,
		"tags":                resourcetags.Flatten(credential.Tags),
		"deployment_ids":      credential.DeploymentIDs,
		"access_key_id_value": credential.AccessKeyID,
		"permission_boundary": credential.PermissionBoundary,
		"type":                string(credential.Type),
		"kind":                credential.Kind,
		"secret_store_id":     credential.SecretStoreID,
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

	input := &client.UpdateAWSAccessKeyAccessCredentialInput{}

	if d.HasChange("name") {
		v := d.Get("name").(string)
		input.Name = &v
	}
	if d.HasChange("description") {
		v := d.Get("description").(string)
		input.Description = &v
	}
	input.Tags = resourcetags.Update(d)
	if d.HasChange("secret_store_id") {
		v := d.Get("secret_store_id").(string)
		input.SecretStoreID = client.NewSecretStoreIDUpdate(v)
	}
	if d.HasChange("access_key_id_value") {
		v := d.Get("access_key_id_value").(string)
		input.AccessKeyID = &v
	}
	if d.HasChange("secret_access_key") || d.HasChange("secret_access_key_wo") || d.HasChange("secret_access_key_wo_version") {
		secretAccessKey := getSecretAccessKey(d)
		input.SecretAccessKey = &secretAccessKey
	}
	if d.HasChange("permission_boundary") {
		v := d.Get("permission_boundary").(bool)
		input.PermissionBoundary = &v
	}

	_, err := client.UpdateAWSAccessKeyAccessCredential(ctx, c, id, input)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceRead(ctx, d, meta)
}

func resourceDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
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

func getSecretAccessKey(d *schema.ResourceData) string {
	return writeonly.GetString(d, "secret_access_key", "secret_access_key_wo")
}
