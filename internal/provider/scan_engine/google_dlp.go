package scan_engine

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/writeonly"
)

const (
	dlpDesc = "A scan engine that finds sensitive data in the results of applications' tools with Google Cloud's " +
		"Sensitive Data Protection (DLP). An application uses it once it has a scan of the engine. " +
		"Destroying the engine also removes its scans from every application."
	dlpProjectIDDesc = "The Google Cloud project DLP inspects in."
	dlpInfoTypesDesc = "The DLP detectors to run, such as `EMAIL_ADDRESS`, at most 150. Without any, " +
		"the detectors of `inspect_template` run, or DLP's defaults when there is no template."
	dlpRegionDesc          = "The Google Cloud region DLP processes the text in, such as `europe-west3`. Global when left out."
	dlpInspectTemplateDesc = "The ID of a DLP inspect template in `project_id` and `region`. Its " +
		"detectors, custom ones included, run along with `info_types`. It can't be used with a `gcp_api_key`."
	dlpCredentialDesc     = "What the gateway calls DLP with."
	dlpCredentialTypeDesc = "`gcp_api_key`, a Google Cloud API key; `gcp_service_account`, a service " +
		"account's key; or `gcp_identity`, for an on-prem gateway, the Google identity it runs as, such as " +
		"GKE Workload Identity's, which takes no secret. The last two need `roles/dlp.user` in `project_id`."
	dlpCredentialSecretDesc = "The API key, or the service account's JSON key file."
)

var dlpCredentials = credentialTypes{
	client.GCPAPIKey:         "api_key",
	client.GCPServiceAccount: "service_account_key",
	client.GCPIdentity:       "",
}

func GoogleDLP() *schema.Resource {
	return engineType[client.GoogleDLPScanEngine]{
		name:        client.ScanEngineTypeGoogleDLP,
		description: dlpDesc,
		schema: map[string]*schema.Schema{
			"project_id": {
				Description: dlpProjectIDDesc,
				Type:        schema.TypeString,
				Required:    true,
			},
			"info_types": {
				Description: dlpInfoTypesDesc,
				Type:        schema.TypeSet,
				Optional:    true,
				MaxItems:    150,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"region": {
				Description: dlpRegionDesc,
				Type:        schema.TypeString,
				Optional:    true,
			},
			"inspect_template": {
				Description: dlpInspectTemplateDesc,
				Type:        schema.TypeString,
				Optional:    true,
			},
			"credential": dlpCredentials.schema(dlpCredentialDesc, dlpCredentialTypeDesc, dlpCredentialSecretDesc),
		},
		validate: validateDLP,
		settings: dlpSettings,
		flatten:  flattenDLP,
	}.resource()
}

func validateDLP(_ context.Context, d *schema.ResourceDiff, _ any) error {
	if err := dlpCredentials.validate(d); err != nil {
		return err
	}
	if d.Get("credential.0.type") == client.GCPAPIKey && writeonly.IsSet(d, "inspect_template") {
		return fmt.Errorf("inspect_template can't be used with a %q credential", client.GCPAPIKey)
	}
	return nil
}

func dlpSettings(d *schema.ResourceData) map[string]any {
	out := map[string]any{}
	if d.HasChange("project_id") {
		out["project_id"] = d.Get("project_id")
	}
	if d.HasChange("info_types") {
		out["info_types"] = d.Get("info_types").(*schema.Set).List()
	}
	for _, key := range []string{"region", "inspect_template"} {
		if d.HasChange(key) {
			out[key] = optional(d, key)
		}
	}
	if d.HasChange("credential") {
		out["credential"] = dlpCredentials.expand(d)
	}
	return out
}

func flattenDLP(d *schema.ResourceData, engine *client.GoogleDLPScanEngine) map[string]any {
	return map[string]any{
		"project_id":       engine.Config.ProjectID,
		"info_types":       engine.Config.InfoTypes,
		"region":           engine.Config.Region,
		"inspect_template": engine.Config.InspectTemplate,
		"credential":       []any{flattenCredential(d, engine.Credential.Type)},
	}
}
