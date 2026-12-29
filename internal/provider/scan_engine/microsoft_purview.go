package scan_engine

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/writeonly"
)

const (
	purviewDesc = "A scan engine that evaluates the results of applications' tools against your Microsoft Purview " +
		"DLP policies. Purview reports the policy's action, not the text it matched, so a scan of the engine " +
		"can't mask. An application uses it once it has a scan of the engine. Destroying the engine also " +
		"removes its scans from every application."
	purviewTenantIDDesc = "The Entra tenant whose policies apply, a GUID."
	purviewUserIDDesc   = "The Entra object ID of the user in `tenant_id` that text is evaluated for. " +
		"Required without `use_entra_user`."
	purviewUseEntraUserDesc = "Whether to evaluate text for the tool call's caller, when they are a user " +
		"of `tenant_id`. For any other caller it is `user_id`. Default `false`."
	purviewCredentialDesc     = "What the gateway calls Microsoft Graph with. The app needs the `Content.Process.All` application permission."
	purviewCredentialTypeDesc = "`entra_client_secret`, an app in `tenant_id` with a client secret; or " +
		"`entra_identity`, for an on-prem gateway, the app its pod is federated with, which takes no `client_id` or secret."
	purviewCredentialSecretDesc   = "The app's client secret."
	purviewCredentialClientIDDesc = "The app's client ID. Required with `entra_client_secret`."
)

var purviewCredentials = credentialTypes{
	client.EntraClientSecret: "client_secret",
	client.EntraIdentity:     "",
}

func MicrosoftPurview() *schema.Resource {
	credential := purviewCredentials.schema(purviewCredentialDesc, purviewCredentialTypeDesc, purviewCredentialSecretDesc)
	credential.Elem.(*schema.Resource).Schema["client_id"] = guid(purviewCredentialClientIDDesc, false)
	return engineType[client.MicrosoftPurviewScanEngine]{
		name:        client.ScanEngineTypeMicrosoftPurview,
		description: purviewDesc,
		schema: map[string]*schema.Schema{
			"tenant_id": guid(purviewTenantIDDesc, true),
			"user_id":   guid(purviewUserIDDesc, false),
			"use_entra_user": {
				Description: purviewUseEntraUserDesc,
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"credential": credential,
		},
		validate: validatePurview,
		settings: purviewSettings,
		flatten:  flattenPurview,
	}.resource()
}

// guid is an Entra ID, which the API returns in lowercase.
func guid(desc string, required bool) *schema.Schema {
	return &schema.Schema{
		Description:  desc,
		Type:         schema.TypeString,
		Required:     required,
		Optional:     !required,
		ValidateFunc: validation.IsUUID,
		DiffSuppressFunc: func(_, old, new string, _ *schema.ResourceData) bool {
			return strings.EqualFold(old, new)
		},
	}
}

func validatePurview(_ context.Context, d *schema.ResourceDiff, _ any) error {
	if err := purviewCredentials.validate(d); err != nil {
		return err
	}
	if d.NewValueKnown("credential.0.type") {
		hasClientID := writeonly.IsSetNested(d, "credential", 0, "client_id")
		switch typ := d.Get("credential.0.type").(string); {
		case typ == client.EntraClientSecret && !hasClientID:
			return fmt.Errorf("credential: client_id is required with type %q", typ)
		case typ == client.EntraIdentity && hasClientID:
			return fmt.Errorf("credential: type %q takes no client_id", typ)
		}
	}
	if d.NewValueKnown("use_entra_user") && !d.Get("use_entra_user").(bool) && !writeonly.IsSet(d, "user_id") {
		return fmt.Errorf("user_id is required without use_entra_user")
	}
	return nil
}

func purviewSettings(d *schema.ResourceData) map[string]any {
	out := map[string]any{}
	for _, key := range []string{"tenant_id", "use_entra_user"} {
		if d.HasChange(key) {
			out[key] = d.Get(key)
		}
	}
	if d.HasChange("user_id") {
		out["user_id"] = optional(d, "user_id")
	}
	// The API refuses a new tenant without the credential.
	if d.HasChanges("credential", "tenant_id") {
		credential := purviewCredentials.expand(d)
		if clientID := d.Get("credential.0.client_id").(string); clientID != "" {
			credential["client_id"] = clientID
		}
		out["credential"] = credential
	}
	return out
}

func flattenPurview(d *schema.ResourceData, engine *client.MicrosoftPurviewScanEngine) map[string]any {
	credential := flattenCredential(d, engine.Credential.Type)
	credential["client_id"] = engine.Credential.ClientID
	return map[string]any{
		"tenant_id":      engine.Config.TenantID,
		"user_id":        engine.Config.UserID,
		"use_entra_user": engine.Config.UseEntraUser,
		"credential":     []any{credential},
	}
}
