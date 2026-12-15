package unit_access_credential

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"unicode"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/accessname"
	"github.com/hushsecurity/terraform-provider-hush/internal/resourcetags"
)

const (
	idDesc            = "The unique identifier of the Unit access credential"
	nameDesc          = "The name of the Unit access credential"
	descriptionDesc   = "The description of the Unit access credential"
	deploymentIDsDesc = "List of deployment IDs that can access this credential. Currently limited to a single deployment"
	environmentDesc   = "The Unit environment the token belongs to: `sandbox` (api.s.unit.sh) or `live` (api.unit.co). Changing it requires a new `api_token` (or a bumped `api_token_wo_version`), and the Hush API refuses it while an access policy uses the credential"
	apiTokenDesc      = "A Unit Org API token holding every scope the privileges hand out. The access manager mints and deletes tokens of the same Unit user with it; it never reaches a workload. Any Unit Org API token can mint further tokens of its user, which Hush never revokes. A token of another Unit user is refused while an access policy uses the credential. Every change issues new credentials to every policy that uses the credential"
	apiTokenWODesc    = "A Unit Org API token (write-only). More secure than `api_token` because Terraform will not store this value in the state file."
	apiTokenWOVerDesc = "Used to trigger updates for `api_token_wo`. Change when the token changes."
	userIDDesc        = "The Unit user the token belongs to, read from the token by the Hush API"
	typeDesc          = "The type of access credential"
	kindDesc          = "The kind of access credential"
	secretStoreIDDesc = "The ID of the secret store where this credential is saved (optional)"
)

var environments = []string{"sandbox", "live"}

// validateToken mirrors the Hush API: no whitespace or control character,
// which the access manager would refuse for good.
func validateToken(v any, k string) ([]string, []error) {
	s := v.(string)
	if s == "" {
		return nil, []error{fmt.Errorf("%s must not be empty", k)}
	}
	for _, r := range s {
		if unicode.IsSpace(r) || !unicode.IsPrint(r) {
			return nil, []error{fmt.Errorf("%s cannot contain whitespace or control characters", k)}
		}
	}
	return nil, nil
}

// diffChecker is the subset of *schema.ResourceDiff validateEnvironmentChange
// needs, so the rule is unit-testable.
type diffChecker interface {
	Id() string
	HasChange(string) bool
	NewValueKnown(string) bool
}

func validateEnvironmentChangeDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	return validateEnvironmentChange(d)
}

// validateEnvironmentChange mirrors the Hush API: a token works only in its
// own environment. An unknown environment is left to the API.
func validateEnvironmentChange(d diffChecker) error {
	if d.Id() == "" || !d.NewValueKnown("environment") || !d.HasChange("environment") {
		return nil
	}
	if d.HasChange("api_token") || d.HasChange("api_token_wo_version") {
		return nil
	}
	return errors.New(
		"changing environment requires a new api_token (or api_token_wo with a bumped api_token_wo_version)")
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
		ValidateFunc: validation.StringLenBetween(0, 1000),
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
	s["environment"] = &schema.Schema{
		Description:  environmentDesc,
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: validation.StringInSlice(environments, false),
	}
	s["api_token"] = &schema.Schema{
		Description:   apiTokenDesc,
		Type:          schema.TypeString,
		Optional:      true,
		Sensitive:     true,
		ConflictsWith: []string{"api_token_wo"},
		ExactlyOneOf:  []string{"api_token", "api_token_wo"},
		ValidateFunc:  validateToken,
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
		ValidateFunc:  validateToken,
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
		"environment": {
			Description: environmentDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"user_id": {
			Description: userIDDesc,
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
