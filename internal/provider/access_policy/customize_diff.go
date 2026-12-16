package access_policy

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

// Delivery blocks a JWT caller cannot use, by the type the API names them:
// simba serves it through /getsecret, which env and sdk delivery read.
var jwtRefusedDeliveryBlocks = map[string]client.DeliveryType{
	"volume_delivery_config":     client.DeliveryTypeVolume,
	"aws_wif_delivery_config":    client.DeliveryTypeAwsWif,
	"gcp_wif_delivery_config":    client.DeliveryTypeGcpWif,
	"azure_wif_delivery_config":  client.DeliveryTypeAzureWif,
	"github_app_delivery_config": client.DeliveryTypeGithubApp,
}

// customizeDiff restates the API's rules for JWT policies that the config
// alone decides; those needing the OIDC provider's type stay with the API.
// It reads the raw config, where a value from another resource is unknown and
// is let through rather than read as unset.
func customizeDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() {
		return nil
	}
	providerSet := !raw.GetAttr("oidc_provider_id").IsNull()

	criteria, err := scanCriteria(raw.GetAttr("attestation_criteria"))
	if err != nil {
		return err
	}
	if criteria.jwt && criteria.k8s {
		return fmt.Errorf("'jwt:' attestation criteria cannot be mixed with other types")
	}
	if criteria.jwt && !providerSet {
		return fmt.Errorf("oidc_provider_id is required with 'jwt:' attestation criteria")
	}
	if !providerSet {
		return nil
	}
	if !criteria.jwt && !criteria.unknown {
		return fmt.Errorf("oidc_provider_id requires at least one 'jwt:' attestation criterion")
	}
	for block, deliveryType := range jwtRefusedDeliveryBlocks {
		v := raw.GetAttr(block)
		if v.IsKnown() && !v.IsNull() && v.LengthInt() > 0 {
			return fmt.Errorf(
				"delivery type '%s' is not supported with oidc_provider_id: use env_delivery_config or sdk_delivery_config",
				deliveryType)
		}
	}
	return nil
}

type criteriaKinds struct {
	jwt, k8s bool
	// A criterion whose type is not known until apply.
	unknown bool
}

// scanCriteria sorts the criteria by kind and checks each jwt: one's key and
// value, the API's rules for a single criterion.
func scanCriteria(list cty.Value) (criteriaKinds, error) {
	var kinds criteriaKinds
	if list.IsNull() || !list.IsKnown() {
		kinds.unknown = true
		return kinds, nil
	}
	for it := list.ElementIterator(); it.Next(); {
		_, c := it.Element()
		if c.IsNull() || !c.IsKnown() || !c.GetAttr("type").IsKnown() {
			kinds.unknown = true
			continue
		}
		typ := client.AttestationCriterionType(c.GetAttr("type").AsString())
		if !slices.Contains(client.JwtAttestationCriterionTypes, typ) {
			kinds.k8s = true
			continue
		}
		kinds.jwt = true
		if key := c.GetAttr("key"); key.IsKnown() {
			if key.IsNull() || key.AsString() == "" {
				return kinds, fmt.Errorf("attestation criterion %s needs key, the claim name", typ)
			}
			if strings.Contains(key.AsString(), ":") {
				return kinds, fmt.Errorf("attestation criterion %s: key cannot contain ':', got %q", typ, key.AsString())
			}
		}
		// An empty prefix or suffix would match every token.
		if value := c.GetAttr("value"); value.IsKnown() && !value.IsNull() && value.AsString() == "" {
			return kinds, fmt.Errorf("attestation criterion %s needs a value", typ)
		}
	}
	return kinds, nil
}
