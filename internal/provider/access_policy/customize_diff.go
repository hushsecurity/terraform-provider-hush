package access_policy

import (
	"context"
	"fmt"
	"slices"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

// Delivery blocks a token caller cannot use, by the type the API names them:
// simba serves it through /getsecret, which env and sdk delivery read.
var tokenRefusedDeliveryBlocks = map[string]client.DeliveryType{
	"volume_delivery_config":     client.DeliveryTypeVolume,
	"aws_wif_delivery_config":    client.DeliveryTypeAwsWif,
	"gcp_wif_delivery_config":    client.DeliveryTypeGcpWif,
	"azure_wif_delivery_config":  client.DeliveryTypeAzureWif,
	"github_app_delivery_config": client.DeliveryTypeGithubApp,
}

// customizeDiff restates the API's structural rules for token policies; the
// criteria's values, counts and keys are left to the API, which refuses them at apply.
func customizeDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	raw := d.GetRawConfig()
	if raw.IsNull() || !raw.IsKnown() {
		return nil
	}
	providerSet := !raw.GetAttr("oidc_provider_id").IsNull()

	criteria := scanCriteria(raw.GetAttr("attestation_criteria"))
	if criteria.awsEc2 && criteria.k8s {
		return fmt.Errorf("'aws-ec2:' attestation criteria cannot be mixed with other types")
	}
	if criteria.awsEc2 && !providerSet {
		return fmt.Errorf("oidc_provider_id is required with 'aws-ec2:' attestation criteria")
	}
	if !providerSet {
		return nil
	}
	if !criteria.awsEc2 && !criteria.unknown {
		return fmt.Errorf("oidc_provider_id requires at least one 'aws-ec2:' attestation criterion")
	}
	for block, deliveryType := range tokenRefusedDeliveryBlocks {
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
	awsEc2, k8s bool
	// A criterion whose type is not known until apply.
	unknown bool
}

// scanCriteria sorts the criteria by kind. It reads the raw config, where a value
// from another resource is unknown and is let through rather than read as unset.
func scanCriteria(list cty.Value) criteriaKinds {
	var kinds criteriaKinds
	if list.IsNull() || !list.IsKnown() {
		kinds.unknown = true
		return kinds
	}
	for it := list.ElementIterator(); it.Next(); {
		_, c := it.Element()
		if c.IsNull() || !c.IsKnown() || !c.GetAttr("type").IsKnown() {
			kinds.unknown = true
			continue
		}
		typ := client.AttestationCriterionType(c.GetAttr("type").AsString())
		if slices.Contains(client.AwsEc2AttestationCriterionTypes, typ) {
			kinds.awsEc2 = true
		} else {
			kinds.k8s = true
		}
	}
	return kinds
}
