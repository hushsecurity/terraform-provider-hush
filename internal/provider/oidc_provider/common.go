package oidc_provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

const (
	idDesc          = "The ID of the OIDC provider"
	nameDesc        = "The name of the OIDC provider, 1 to 60 characters"
	descriptionDesc = "The description of the OIDC provider, at most 200 characters"
	typeDesc        = "The issuer family, which sets what the provider takes. `custom` (default): any " +
		"issuer, with `issuer`, `audience` and `jwks_uri` all given. `aws`: the account's AWS " +
		"outbound identity federation issuer, whose `jwks_uri` Hush derives. Changing it " +
		"replaces the provider, and Hush refuses to delete a provider an access policy " +
		"uses: give such a provider `lifecycle { create_before_destroy = true }`, so the " +
		"policy moves to the new one before the old one is deleted. A JWT access policy of an `aws` provider needs a `jwt:eq` " +
		"criterion on `sub` with a role ARN, or a `jwt:pfx` one on a role path ending in `/` " +
		"below the root; one of a `custom` provider needs a `jwt:eq` or `jwt:pfx` criterion on " +
		"`sub`, and a `custom` provider cannot take an AWS, GitHub Actions or Microsoft Entra " +
		"issuer for JWT policies. The API checks these when the policy is applied"
	issuerDesc = "The issuer workload tokens must carry in `iss`, compared exactly. For `aws`, " +
		"the account's outbound identity federation issuer, " +
		"`https://<uuid>.tokens.sts.global.api.aws` (the `issuer_identifier` of " +
		"`aws_iam_outbound_web_identity_federation`)"
	audienceDesc = "The audience workload tokens must carry in `aud`, compared exactly"
	jwksURIDesc  = "The https URL of the issuer's signing keys. Required for `custom`. For " +
		"`aws`, derived from the issuer: leave it unset"
)

// The issuer of AWS outbound identity federation, one per account.
var awsIssuerRegex = regexp.MustCompile(
	`^https://[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.tokens\.sts\.global\.api\.aws$`)

func OidcProviderResourceSchema() map[string]*schema.Schema {
	s := OidcProviderDataSourceSchema()

	s["id"] = &schema.Schema{
		Description: idDesc,
		Type:        schema.TypeString,
		Computed:    true,
	}
	s["name"] = &schema.Schema{
		Description:  nameDesc,
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: validation.StringLenBetween(1, 60),
	}
	s["description"] = &schema.Schema{
		Description:  descriptionDesc,
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: validation.StringLenBetween(0, 200),
	}
	s["type"] = &schema.Schema{
		Description:  typeDesc,
		Type:         schema.TypeString,
		Optional:     true,
		Default:      client.OidcProviderTypeCustom,
		ForceNew:     true,
		ValidateFunc: validation.StringInSlice(client.OidcProviderTypes, false),
	}
	s["issuer"] = &schema.Schema{
		Description:  issuerDesc,
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: tokenClaimValidation,
	}
	s["audience"] = &schema.Schema{
		Description:  audienceDesc,
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: tokenClaimValidation,
	}
	s["jwks_uri"] = &schema.Schema{
		Description:      jwksURIDesc,
		Type:             schema.TypeString,
		Optional:         true,
		Computed:         true,
		ValidateFunc:     httpsURLValidation,
		DiffSuppressFunc: suppressEquivalentURL,
	}
	return s
}

func OidcProviderDataSourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"id": {
			Description:   idDesc,
			Type:          schema.TypeString,
			Optional:      true,
			Computed:      true,
			ConflictsWith: []string{"name"},
		},
		"name": {
			Description:   nameDesc,
			Type:          schema.TypeString,
			Optional:      true,
			Computed:      true,
			ConflictsWith: []string{"id"},
		},
		"description": {
			Description: descriptionDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"type": {
			Description: typeDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"issuer": {
			Description: issuerDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"audience": {
			Description: audienceDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"jwks_uri": {
			Description: jwksURIDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
	}
}

// tokenClaimValidation refuses what simba's exact comparison never matches.
func tokenClaimValidation(i any, k string) ([]string, []error) {
	v, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected %s to be a string", k)}
	}
	if v == "" {
		return nil, []error{fmt.Errorf("%s must not be empty", k)}
	}
	if v != strings.TrimSpace(v) {
		return nil, []error{fmt.Errorf("%s must not have leading or trailing whitespace, got %q", k, v)}
	}
	return nil, nil
}

func httpsURLValidation(i any, k string) ([]string, []error) {
	v, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected %s to be a string", k)}
	}
	// The API strips surrounding spaces; Go would encode a trailing one as %20.
	if v != strings.TrimSpace(v) {
		return nil, []error{fmt.Errorf("%s must not have leading or trailing whitespace, got %q", k, v)}
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return nil, []error{fmt.Errorf("%s must be an https URL, got %q", k, v)}
	}
	return nil, nil
}

// suppressEquivalentURL hides the rewrite of a URL the API stores as parsed: a
// lowercased scheme and host, no :443, and / for an empty path.
func suppressEquivalentURL(_, old, new string, _ *schema.ResourceData) bool {
	return old != "" && normalizeURL(old) == normalizeURL(new)
}

func normalizeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	u.Scheme = strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	if port := u.Port(); port != "" && (u.Scheme != "https" || port != "443") {
		host += ":" + port
	}
	u.Host = host
	if u.Path == "" {
		u.Path = "/"
	}
	return u.String()
}

func oidcProviderRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	c := m.(*client.Client)

	var provider *client.OidcProvider
	var err error

	if id := d.Id(); id != "" {
		provider, err = client.GetOidcProvider(ctx, c, id)
		if err != nil {
			if isNotFound(err) {
				d.SetId("")
				return nil
			}
			return diag.FromErr(err)
		}
	} else if id, exists := d.GetOk("id"); exists {
		providerID := id.(string)
		provider, err = client.GetOidcProvider(ctx, c, providerID)
		if err != nil {
			if isNotFound(err) {
				return diag.Errorf("no OIDC provider found with ID: %s", providerID)
			}
			return diag.FromErr(err)
		}
	} else if name, exists := d.GetOk("name"); exists {
		providerName := name.(string)
		providers, lookupErr := client.GetOidcProvidersByName(ctx, c, providerName)
		if lookupErr != nil {
			return diag.FromErr(fmt.Errorf("failed to lookup OIDC provider by name '%s': %w", providerName, lookupErr))
		}
		if len(providers) == 0 {
			return diag.Errorf("no OIDC provider found with name: %s", providerName)
		}
		if len(providers) > 1 {
			return diag.Errorf("multiple OIDC providers found with name: %s, please use id instead", providerName)
		}
		provider = &providers[0]
	} else {
		return diag.Errorf("one of `id` or `name` must be specified")
	}

	d.SetId(provider.ID)
	fields := map[string]any{
		"name":        provider.Name,
		"description": provider.Description,
		"type":        provider.Type,
		"issuer":      provider.Issuer,
		"audience":    provider.Audience,
		"jwks_uri":    provider.JwksURI,
	}
	for k, v := range fields {
		if err := d.Set(k, v); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set %s: %w", k, err))
		}
	}
	return nil
}

func isNotFound(err error) bool {
	apiErr, ok := err.(*client.APIError)
	return ok && apiErr.StatusCode == http.StatusNotFound
}
