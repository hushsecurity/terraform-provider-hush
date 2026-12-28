package cedar_policy

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

const resourceDescription = "A Cedar policy on an MCP or API application's tool calls, and on an MCP application's " +
	"prompts and resources. Once an application has an enabled policy in `enforce` mode, a call needs both the " +
	"application's tool operations and a Cedar `permit`, a prompt or resource needs a `permit`, and a matching " +
	"`forbid` always wins. An older gateway doesn't check prompts and resources. Adding a policy to an application " +
	"that has none also adds an \"Allow by default\" policy that permits everything, which this resource doesn't " +
	"manage. Import it to manage or remove it. It comes back if all the application's policies are replaced at once."

func Resource() *schema.Resource {
	return &schema.Resource{
		Description: resourceDescription,

		CreateContext: cedarPolicyCreate,
		ReadContext:   cedarPolicyRead,
		UpdateContext: cedarPolicyUpdate,
		DeleteContext: cedarPolicyDelete,
		Importer: &schema.ResourceImporter{
			StateContext: cedarPolicyImport,
		},
		Schema: map[string]*schema.Schema{
			"application_id": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The application's ID. It can't be a resource or database application.",
			},
			"name": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: nameLength,
				Description:  "Name. An `@id(\"...\")` in the policy is only a comment.",
			},
			"policy": {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
				Description:  "One Cedar policy, up to 4 KB. Hush checks it at apply.",
			},
			"enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether the policy applies. Default `true`.",
			},
			"mode": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "enforce",
				ValidateFunc: validation.StringInSlice([]string{"enforce", "monitor"}, false),
				Description:  "`enforce`, the default, or `monitor` to only log what the policy would block.",
			},
			"on_error": {
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "deny",
				ValidateFunc: validation.StringInSlice([]string{"deny", "skip"}, false),
				Description: "What to do with a call, prompt or resource the policy fails on, such as one without an " +
					"argument it reads: `deny`, the default, blocks it and `skip` ignores the policy.",
			},
			"policy_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The policy's ID, as Activity shows it.",
			},
		},
	}
}

// nameLength counts characters, as the API does; StringLenBetween counts bytes.
func nameLength(v any, key string) ([]string, []error) {
	if n := utf8.RuneCountInString(v.(string)); n < 1 || n > 100 {
		return nil, []error{fmt.Errorf("%s must have 1 to 100 characters, got %d", key, n)}
	}
	return nil, nil
}

func expand(d *schema.ResourceData) *client.CedarPolicyInput {
	return &client.CedarPolicyInput{
		Name:    d.Get("name").(string),
		Policy:  d.Get("policy").(string),
		Enabled: d.Get("enabled").(bool),
		Mode:    d.Get("mode").(string),
		OnError: d.Get("on_error").(string),
	}
}

func flatten(d *schema.ResourceData, appID string, p *client.CedarPolicy) error {
	d.SetId(appID + "/" + p.ID)
	for key, value := range map[string]any{
		"application_id": appID,
		"name":           p.Name,
		"policy":         p.Policy,
		"enabled":        p.Enabled,
		"mode":           p.Mode,
		"on_error":       p.OnError,
		"policy_id":      p.ID,
	} {
		if err := d.Set(key, value); err != nil {
			return err
		}
	}
	return nil
}

func find(policies []client.CedarPolicy, id string) *client.CedarPolicy {
	for i := range policies {
		if policies[i].ID == id {
			return &policies[i]
		}
	}
	return nil
}

func ids(d *schema.ResourceData) (appID, policyID string) {
	appID, policyID, _ = strings.Cut(d.Id(), "/")
	return appID, policyID
}

func cedarPolicyCreate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	appID := d.Get("application_id").(string)
	policies, err := client.AddCedarPolicy(ctx, m.(*client.Client), appID, expand(d))
	if err != nil {
		return diag.FromErr(err)
	}
	if len(policies) == 0 {
		return diag.Errorf("the API returned no policies for application %s", appID)
	}
	// The added policy is the last.
	return diag.FromErr(flatten(d, appID, &policies[len(policies)-1]))
}

func cedarPolicyRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	appID, policyID := ids(d)
	policies, err := client.ListCedarPolicies(ctx, m.(*client.Client), appID)
	if err != nil && !client.IsNotFoundError(err) {
		return diag.FromErr(err)
	}
	p := find(policies, policyID)
	if p == nil {
		d.SetId("")
		return nil
	}
	return diag.FromErr(flatten(d, appID, p))
}

func cedarPolicyUpdate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	appID, policyID := ids(d)
	input := expand(d)
	if !d.HasChange("policy") {
		input.Policy = "" // Hush would check it again
	}
	policies, err := client.UpdateCedarPolicy(ctx, m.(*client.Client), appID, policyID, input)
	if err != nil {
		// Keep the old values in state, so the next plan retries.
		d.Partial(true)
		return diag.FromErr(err)
	}
	p := find(policies, policyID)
	if p == nil {
		return diag.Errorf("the API didn't return policy %s", policyID)
	}
	return diag.FromErr(flatten(d, appID, p))
}

func cedarPolicyDelete(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	appID, policyID := ids(d)
	err := client.DeleteCedarPolicy(ctx, m.(*client.Client), appID, policyID)
	if err != nil && !client.IsNotFoundError(err) {
		return diag.FromErr(err)
	}
	d.SetId("")
	return nil
}

func cedarPolicyImport(_ context.Context, d *schema.ResourceData, _ any) ([]*schema.ResourceData, error) {
	if appID, policyID := ids(d); appID == "" || policyID == "" {
		return nil, fmt.Errorf("expected <application_id>/<policy_id>, got %q", d.Id())
	}
	return []*schema.ResourceData{d}, nil
}
