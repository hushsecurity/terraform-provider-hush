package unit_access_credential

import (
	"context"
	"errors"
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
		Description:   "Manage Unit (unit.co) dynamic access credentials in the Hush Security platform. With an Org API token, the access manager mints an Org API token of the same Unit user per policy version, with the privilege's scopes, hands the workload `api_token` and `api_url`, and deletes the token on rotation. Any Unit Org API token can mint further tokens of its user, which Hush never revokes. Needs hush-am 0.35.1 or later on the deployment.",
		CreateContext: resourceCreate,
		ReadContext:   resourceRead,
		UpdateContext: resourceUpdate,
		DeleteContext: resourceDelete,
		CustomizeDiff: customdiff.All(validateEnvironmentChangeDiff, credutil.ForbidDeploymentIDsChange),
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: ResourceSchema(),
	}
}

func getAPIToken(d *schema.ResourceData) string {
	return writeonly.GetString(d, "api_token", "api_token_wo")
}

func resourceCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)

	deploymentIDs := make([]string, 0)
	if v, ok := d.GetOk("deployment_ids"); ok {
		for _, item := range v.([]any) {
			deploymentIDs = append(deploymentIDs, item.(string))
		}
	}

	input := &client.CreateUnitAccessCredentialInput{
		Name:          d.Get("name").(string),
		Description:   d.Get("description").(string),
		Tags:          resourcetags.Get(d),
		DeploymentIDs: deploymentIDs,
		SecretStoreID: d.Get("secret_store_id").(string),
		Environment:   d.Get("environment").(string),
		APIToken:      getAPIToken(d),
	}

	credential, err := client.CreateUnitAccessCredential(ctx, c, input)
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

	credential, err := client.GetUnitAccessCredential(ctx, c, id)
	if err != nil {
		if apiErr, ok := err.(*client.APIError); ok && apiErr.StatusCode == http.StatusNotFound {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	d.SetId(credential.ID)

	fields := map[string]any{
		"name":            credential.Name,
		"description":     credential.Description,
		"tags":            resourcetags.Flatten(credential.Tags),
		"deployment_ids":  credential.DeploymentIDs,
		"environment":     credential.Environment,
		"user_id":         credential.UserID,
		"type":            string(credential.Type),
		"kind":            credential.Kind,
		"secret_store_id": credential.SecretStoreID,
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

	input := &client.UpdateUnitAccessCredentialInput{}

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
	if d.HasChange("environment") {
		v := d.Get("environment").(string)
		input.Environment = &v
	}
	// Only on a change: every token sent issues new credentials to every
	// policy on the credential.
	if d.HasChange("api_token") || d.HasChange("api_token_wo_version") {
		v := getAPIToken(d)
		input.APIToken = &v
	}

	_, err := client.UpdateUnitAccessCredential(ctx, c, id, input)
	if err != nil {
		// A planned token in state would hide an unsent change and block the retry.
		if keepPriorState(err) {
			d.Partial(true)
		}
		return diag.FromErr(err)
	}

	return resourceRead(ctx, d, meta)
}

// keepPriorState reports whether a failed update may not have reached Hush.
// Only a failed status wait follows an accepted PATCH, so Hush has the token.
func keepPriorState(err error) bool {
	var waitErr *client.StatusWaitError
	return !errors.As(err, &waitErr)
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
