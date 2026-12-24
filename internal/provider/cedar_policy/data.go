package cedar_policy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/dsschema"
)

func DataSource() *schema.Resource {
	s := dsschema.FromResource(Resource().Schema, dsschema.Options{
		Descriptions: map[string]string{
			"policy":   "The Cedar policy.",
			"enabled":  "Whether the policy applies.",
			"mode":     "`enforce`, or `monitor` when it only logs what it would block.",
			"on_error": "What happens to a call the policy fails on: `deny` or `skip`.",
		},
	})
	for key, description := range map[string]string{
		"application_id": "The application's ID.",
		"name":           "The policy's name.",
	} {
		s[key].Required = true
		s[key].Computed = false
		s[key].Description = description
	}
	return &schema.Resource{
		Description: "A Cedar policy of an application, read by name.",
		ReadContext: cedarPolicyDataRead,
		Schema:      s,
	}
}

func cedarPolicyDataRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	appID, name := d.Get("application_id").(string), d.Get("name").(string)
	policies, err := client.ListCedarPolicies(ctx, m.(*client.Client), appID)
	if err != nil {
		return diag.FromErr(err)
	}
	var found *client.CedarPolicy
	for i := range policies {
		if policies[i].Name != name {
			continue
		}
		if found != nil {
			return diag.Errorf("application %s has several Cedar policies named %q", appID, name)
		}
		found = &policies[i]
	}
	if found == nil {
		return diag.Errorf("application %s has no Cedar policy named %q", appID, name)
	}
	return diag.FromErr(flatten(d, appID, found))
}
