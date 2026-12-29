package scan_engine

import (
	"fmt"
	"maps"
	"slices"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/writeonly"
)

const (
	credentialSecretWODesc = "The same as `secret`, kept out of Terraform state. Sent when " +
		"`secret_wo_version` changes."
	credentialSecretWOVersionDesc = "Change it to send `secret_wo` again. Required with it."
)

// credentialTypes maps the types of credential an engine takes to the API's
// name for the type's secret, or to "" when it has none.
type credentialTypes map[string]string

func (t credentialTypes) schema(desc, typeDesc, secretDesc string) *schema.Schema {
	return &schema.Schema{
		Description: desc,
		Type:        schema.TypeList,
		Required:    true,
		MaxItems:    1,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"type": {
				Description:  typeDesc,
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice(slices.Sorted(maps.Keys(t)), false),
			},
			"secret": {
				Description: secretDesc + " Stored in Terraform state; prefer `secret_wo`. The API never returns it.",
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
			},
			"secret_wo": {
				Description: credentialSecretWODesc,
				Type:        schema.TypeString,
				Optional:    true,
				Sensitive:   true,
				WriteOnly:   true,
			},
			"secret_wo_version": {
				Description: credentialSecretWOVersionDesc,
				Type:        schema.TypeString,
				Optional:    true,
			},
		}},
	}
}

func (t credentialTypes) validate(d *schema.ResourceDiff) error {
	if !d.NewValueKnown("credential.0.type") {
		return nil
	}
	set := func(name string) bool { return writeonly.IsSetNested(d, "credential", 0, name) }
	typ := d.Get("credential.0.type").(string)
	switch {
	case t[typ] == "" && (set("secret") || set("secret_wo") || set("secret_wo_version")):
		return fmt.Errorf("credential: type %q takes no secret", typ)
	case t[typ] == "":
		return nil
	case set("secret") && set("secret_wo"):
		return fmt.Errorf("credential: secret and secret_wo are mutually exclusive")
	case !set("secret") && !set("secret_wo"):
		return fmt.Errorf("credential: one of secret or secret_wo is required with type %q", typ)
	case set("secret_wo") && !set("secret_wo_version"):
		return fmt.Errorf("credential: secret_wo requires secret_wo_version")
	}
	return nil
}

func (t credentialTypes) expand(d *schema.ResourceData) map[string]any {
	typ := d.Get("credential.0.type").(string)
	out := map[string]any{"type": typ}
	if key := t[typ]; key != "" {
		secret := d.Get("credential.0.secret").(string)
		if secret == "" {
			secret = writeonly.GetNestedString(d, "credential", 0, "secret_wo")
		}
		out[key] = secret
	}
	return out
}

// flattenCredential keeps what the API doesn't return as the configuration
// last set it.
func flattenCredential(d *schema.ResourceData, typ string) map[string]any {
	return map[string]any{
		"type":              typ,
		"secret":            d.Get("credential.0.secret"),
		"secret_wo_version": d.Get("credential.0.secret_wo_version"),
	}
}

// optional is a request's value for a setting that null removes.
func optional(d *schema.ResourceData, key string) any {
	if value := d.Get(key).(string); value != "" {
		return value
	}
	return nil
}
