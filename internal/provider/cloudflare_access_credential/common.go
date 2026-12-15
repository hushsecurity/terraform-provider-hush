package cloudflare_access_credential

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"unicode"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/accessname"
	"github.com/hushsecurity/terraform-provider-hush/internal/resourcetags"
)

const (
	idDesc            = "The unique identifier of the Cloudflare access credential"
	nameDesc          = "The name of the Cloudflare access credential"
	descriptionDesc   = "The description of the Cloudflare access credential"
	deploymentIDsDesc = "List of deployment IDs that can access this credential. Currently limited to a single deployment"
	accountIDDesc     = "The Cloudflare account ID: 32 lowercase hex characters. Changing it requires a new `api_token` (or a bumped `api_token_wo_version`)"
	apiTokenDesc      = "The root account API token, with the `Account API Tokens` `Edit` permission on the account. The access manager creates and revokes the workloads' tokens with it; it never reaches a workload. Every change issues new credentials to every policy that uses the credential"
	apiTokenWODesc    = "The root account API token (write-only). More secure than `api_token` because Terraform will not store this value in the state file."
	apiTokenWOVerDesc = "Used to trigger updates for `api_token_wo`. Change when the token changes."
	typeDesc          = "The type of access credential"
	kindDesc          = "The kind of access credential"
	secretStoreIDDesc = "The ID of the secret store where this credential is saved (optional)"
)

// maxAPITokenLen is the Hush API's limit, in characters.
const maxAPITokenLen = 4096

// validateAPIToken mirrors the Hush API: the access manager never retries a
// token it refuses, and a pasted token often ends in a newline. No message
// echoes the token, as it is a secret.
func validateAPIToken(v any, k string) ([]string, []error) {
	s := v.(string)
	if n := utf8.RuneCountInString(s); n < 1 || n > maxAPITokenLen {
		return nil, []error{fmt.Errorf("%s must be 1 to %d characters, got %d", k, maxAPITokenLen, n)}
	}
	for _, r := range s {
		if unicode.IsSpace(r) || !unicode.IsPrint(r) {
			return nil, []error{fmt.Errorf("%s cannot contain whitespace or control characters", k)}
		}
	}
	return nil, nil
}

// charLenBetween counts characters, as the Hush API does;
// validation.StringLenBetween counts bytes.
func charLenBetween(minLen, maxLen int) func(any, string) ([]string, []error) {
	return func(v any, k string) ([]string, []error) {
		if n := utf8.RuneCountInString(v.(string)); n < minLen || n > maxLen {
			return nil, []error{fmt.Errorf("%s must be %d to %d characters, got %d", k, minLen, maxLen, n)}
		}
		return nil, nil
	}
}

// diffChecker is the subset of *schema.ResourceDiff validateAccountChange
// needs, so the rule is unit-testable.
type diffChecker interface {
	Id() string
	HasChange(string) bool
	NewValueKnown(string) bool
}

func validateAccountChangeDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	return validateAccountChange(d)
}

// validateAccountChange mirrors the Hush API: a root token works only in its
// own account. An unknown account_id is left to the API.
func validateAccountChange(d diffChecker) error {
	if d.Id() == "" || !d.NewValueKnown("account_id") || !d.HasChange("account_id") {
		return nil
	}
	if d.HasChange("api_token") || d.HasChange("api_token_wo_version") {
		return nil
	}
	return errors.New(
		"changing account_id requires a new api_token (or api_token_wo with a bumped api_token_wo_version)")
}

func ResourceSchema() map[string]*schema.Schema {
	s := DataSourceSchema()

	s["id"] = &schema.Schema{
		Description: idDesc,
		Type:        schema.TypeString,
		Computed:    true,
	}
	s["name"] = &schema.Schema{
		Description:  nameDesc,
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: accessname.Validate,
	}
	s["description"] = &schema.Schema{
		Description:  descriptionDesc,
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: charLenBetween(0, 200),
	}
	s["tags"] = resourcetags.ResourceSchema()
	s["deployment_ids"] = &schema.Schema{
		Description: deploymentIDsDesc + ". Changing this after creation is not supported; the credential must be deleted and recreated.",
		Type:        schema.TypeList,
		Required:    true,
		MinItems:    1,
		MaxItems:    1,
		Elem: &schema.Schema{
			Type:         schema.TypeString,
			ValidateFunc: validation.StringMatch(regexp.MustCompile(`^dep-`), "deployment_id must start with 'dep-'"),
		},
	}
	s["secret_store_id"] = &schema.Schema{
		Description:  secretStoreIDDesc,
		Type:         schema.TypeString,
		Optional:     true,
		ValidateFunc: validation.StringMatch(regexp.MustCompile(`^sst-`), "secret_store_id must start with 'sst-'"),
	}
	s["account_id"] = &schema.Schema{
		Description: accountIDDesc,
		Type:        schema.TypeString,
		Required:    true,
		// The access manager puts it in API paths and token resource names.
		ValidateFunc: validation.StringMatch(
			regexp.MustCompile(`^[0-9a-f]{32}$`),
			"account_id must be 32 lowercase hex characters"),
	}
	s["api_token"] = &schema.Schema{
		Description:   apiTokenDesc,
		Type:          schema.TypeString,
		Optional:      true,
		Sensitive:     true,
		ConflictsWith: []string{"api_token_wo"},
		ExactlyOneOf:  []string{"api_token", "api_token_wo"},
		ValidateFunc:  validateAPIToken,
	}
	s["api_token_wo"] = &schema.Schema{
		Description:   apiTokenWODesc,
		Type:          schema.TypeString,
		Optional:      true,
		Sensitive:     true,
		WriteOnly:     true,
		ConflictsWith: []string{"api_token"},
		ExactlyOneOf:  []string{"api_token", "api_token_wo"},
		RequiredWith:  []string{"api_token_wo_version"},
		ValidateFunc:  validateAPIToken,
	}
	s["api_token_wo_version"] = &schema.Schema{
		Description:  apiTokenWOVerDesc,
		Type:         schema.TypeString,
		Optional:     true,
		RequiredWith: []string{"api_token_wo"},
	}

	return s
}

func DataSourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"id": {
			Description: idDesc,
			Type:        schema.TypeString,
			Required:    true,
		},
		"name": {
			Description: nameDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"description": {
			Description: descriptionDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"tags": resourcetags.DataSourceSchema(),
		"deployment_ids": {
			Description: deploymentIDsDesc,
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
		},
		"account_id": {
			Description: accountIDDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"type": {
			Description: typeDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"kind": {
			Description: kindDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"secret_store_id": {
			Description: secretStoreIDDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
	}
}
