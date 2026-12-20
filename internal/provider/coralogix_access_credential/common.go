package coralogix_access_credential

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/accessname"
	"github.com/hushsecurity/terraform-provider-hush/internal/resourcetags"
)

const (
	idDesc            = "The unique identifier of the Coralogix access credential"
	nameDesc          = "The name of the Coralogix access credential"
	descriptionDesc   = "The description of the Coralogix access credential"
	deploymentIDsDesc = "List of deployment IDs that can access this credential. Currently limited to a single deployment"
	regionDesc        = "The Coralogix region of the team: `us1`, `us2`, `us3`, `eu1`, `eu2`, `ap1`, `ap2`, `ap3` or `gov1`, as in its domain, such as `eu2.coralogix.com` (`gov1.coralogixgov.us` for `gov1`). Changing it requires a new `api_key` (or a bumped `api_key_wo_version`), and the Hush API refuses it while an access policy uses the credential"
	teamIDDesc        = "The team's Company ID, from Settings > Send Your Data in Coralogix. The access manager checks that `api_key` belongs to this team before each use. Changing it requires a new `api_key` (or a bumped `api_key_wo_version`), and the Hush API refuses it while an access policy uses the credential"
	apiKeyDesc        = "A Coralogix team API key with the `APIKeys` preset. The access manager creates and deletes the team's keys with it; it never reaches a workload. It can create keys with other permissions than its own, so treat it as an admin key. Every change issues new credentials to every policy that uses the credential"
	apiKeyWODesc      = "A Coralogix team API key with the `APIKeys` preset (write-only). More secure than `api_key` because Terraform will not store this value in the state file."
	apiKeyWOVerDesc   = "Used to trigger updates for `api_key_wo`. Change when the key changes."
	typeDesc          = "The type of access credential"
	kindDesc          = "The kind of access credential"
	secretStoreIDDesc = "The ID of the secret store where this credential is saved (optional)"
)

var regions = []string{"us1", "us2", "us3", "eu1", "eu2", "ap1", "ap2", "ap3", "gov1"}

// At most 18 digits: the access manager reads it as a 64-bit integer.
var teamIDPattern = regexp.MustCompile(`^[1-9][0-9]{0,17}$`)

// maxKeyLen is the Hush API's limit, in characters.
const maxKeyLen = 4096

// validateKey mirrors the Hush API: no whitespace or control character, which
// the access manager would refuse for good. A pasted key often ends in a
// newline.
func validateKey(v any, k string) ([]string, []error) {
	s := v.(string)
	if n := utf8.RuneCountInString(s); n < 1 || n > maxKeyLen {
		return nil, []error{fmt.Errorf("%s must be 1 to %d characters, got %d", k, maxKeyLen, n)}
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

// diffChecker is the subset of *schema.ResourceDiff validateTeamChange needs,
// so the rule is unit-testable.
type diffChecker interface {
	Id() string
	HasChange(string) bool
	NewValueKnown(string) bool
}

func validateTeamChangeDiff(_ context.Context, d *schema.ResourceDiff, _ any) error {
	return validateTeamChange(d)
}

// validateTeamChange mirrors the Hush API: a key works only in its own team and
// region. An unknown value is left to the API.
func validateTeamChange(d diffChecker) error {
	if d.Id() == "" || d.HasChange("api_key") || d.HasChange("api_key_wo_version") {
		return nil
	}
	var changed []string
	for _, k := range []string{"region", "team_id"} {
		if d.NewValueKnown(k) && d.HasChange(k) {
			changed = append(changed, k)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	return fmt.Errorf(
		"changing %s requires a new api_key (or api_key_wo with a bumped api_key_wo_version)",
		strings.Join(changed, " and "))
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
	s["region"] = &schema.Schema{
		Description:  regionDesc,
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: validation.StringInSlice(regions, false),
	}
	s["team_id"] = &schema.Schema{
		Description: teamIDDesc,
		Type:        schema.TypeString,
		Required:    true,
		ValidateFunc: validation.StringMatch(teamIDPattern,
			"must be a Coralogix Company ID: up to 18 digits, no leading zero"),
	}
	s["api_key"] = &schema.Schema{
		Description:   apiKeyDesc,
		Type:          schema.TypeString,
		Optional:      true,
		Sensitive:     true,
		ConflictsWith: []string{"api_key_wo"},
		ExactlyOneOf:  []string{"api_key", "api_key_wo"},
		ValidateFunc:  validateKey,
	}
	s["api_key_wo"] = &schema.Schema{
		Description:   apiKeyWODesc,
		Type:          schema.TypeString,
		Optional:      true,
		Sensitive:     true,
		WriteOnly:     true,
		ConflictsWith: []string{"api_key"},
		ExactlyOneOf:  []string{"api_key", "api_key_wo"},
		RequiredWith:  []string{"api_key_wo_version"},
		ValidateFunc:  validateKey,
	}
	s["api_key_wo_version"] = &schema.Schema{
		Description:  apiKeyWOVerDesc,
		Type:         schema.TypeString,
		Optional:     true,
		RequiredWith: []string{"api_key_wo"},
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
		"region": {
			Description: regionDesc,
			Type:        schema.TypeString,
			Computed:    true,
		},
		"team_id": {
			Description: teamIDDesc,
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
