package oidc_provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

const resourceDescription = "Manages an OIDC provider: the issuer whose tokens Hush accepts, either " +
	"for user claims or for workloads that identify themselves to the access manager with a " +
	"JWT instead of a SPIRE identity (`oidc_provider_id` of `hush_access_policy`). The " +
	"access manager then needs neither SPIRE nor Kubernetes, so it can run on EC2."

func Resource() *schema.Resource {
	return &schema.Resource{
		Description: resourceDescription,

		CreateContext: resourceCreate,
		ReadContext:   oidcProviderRead,
		UpdateContext: resourceUpdate,
		DeleteContext: resourceDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema:        OidcProviderResourceSchema(),
		CustomizeDiff: customizeDiff,
	}
}

// customizeDiff applies the per-type rules the API applies on create and
// update, which a ValidateFunc cannot: each sees one attribute.
func customizeDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	raw := d.GetRawConfig()
	if !d.NewValueKnown("type") || raw.IsNull() || !raw.IsKnown() {
		return nil
	}
	// The raw config tells an unset jwks_uri from the value the API derived; an
	// unknown one, from another resource, counts as set.
	jwksURISet := !raw.GetAttr("jwks_uri").IsNull()

	switch d.Get("type").(string) {
	case client.OidcProviderTypeAws:
		if jwksURISet {
			return fmt.Errorf(
				"jwks_uri is derived from the issuer for type %q: leave it unset",
				client.OidcProviderTypeAws)
		}
		if !d.NewValueKnown("issuer") {
			return d.SetNewComputed("jwks_uri")
		}
		issuer := d.Get("issuer").(string)
		if !awsIssuerRegex.MatchString(issuer) {
			return fmt.Errorf(
				"issuer of type %q must be the account's outbound identity federation issuer, https://<uuid>.tokens.sts.global.api.aws, got %q",
				client.OidcProviderTypeAws, issuer)
		}
		if d.HasChange("issuer") {
			return d.SetNewComputed("jwks_uri")
		}
	case client.OidcProviderTypeCustom:
		if !jwksURISet {
			return fmt.Errorf("type %q needs jwks_uri", client.OidcProviderTypeCustom)
		}
	}
	return nil
}

func resourceCreate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	c := m.(*client.Client)

	input := &client.CreateOidcProviderInput{
		Name:        d.Get("name").(string),
		Description: d.Get("description").(string),
		Type:        d.Get("type").(string),
		Issuer:      d.Get("issuer").(string),
		Audience:    d.Get("audience").(string),
	}
	if input.Type != client.OidcProviderTypeAws {
		input.JwksURI = d.Get("jwks_uri").(string)
	}

	provider, err := client.CreateOidcProvider(ctx, c, input)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(provider.ID)

	return oidcProviderRead(ctx, d, m)
}

func resourceUpdate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	c := m.(*client.Client)

	input := &client.UpdateOidcProviderInput{}
	hasChanges := false
	for field, target := range map[string]**string{
		"name":        &input.Name,
		"description": &input.Description,
		"issuer":      &input.Issuer,
		"audience":    &input.Audience,
	} {
		if d.HasChange(field) {
			v := d.Get(field).(string)
			*target = &v
			hasChanges = true
		}
	}
	// The API refuses jwks_uri on an aws provider, and derives it from the issuer.
	if d.Get("type").(string) != client.OidcProviderTypeAws && d.HasChange("jwks_uri") {
		v := d.Get("jwks_uri").(string)
		input.JwksURI = &v
		hasChanges = true
	}

	if hasChanges {
		if _, err := client.UpdateOidcProvider(ctx, c, d.Id(), input); err != nil {
			if isNotFound(err) {
				d.SetId("")
				return nil
			}
			return diag.FromErr(err)
		}
	}

	return oidcProviderRead(ctx, d, m)
}

func resourceDelete(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	c := m.(*client.Client)

	if err := client.DeleteOidcProvider(ctx, c, d.Id()); err != nil && !isNotFound(err) {
		return diag.FromErr(err)
	}
	d.SetId("")
	return nil
}
