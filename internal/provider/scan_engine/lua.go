package scan_engine

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/structure"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/custom_mcp_application"
)

const (
	luaDesc = "A scan engine that runs your Lua script on the gateway, to find sensitive data in " +
		"the results of applications' tools. An application uses it once it has a scan of the engine. " +
		"Destroying the engine also removes its scans from every application."
	luaScriptDesc = "The Lua source, up to 4096 characters. It defines `scan(text)`, which returns " +
		"what it finds. Hush checks it at apply."
	luaParamsDesc = "The script's `params` global, as a JSON object. Use `jsonencode`. They aren't " +
		"secret: put a credential in `auth`."
	luaSupportsMaskDesc = "Whether the script's findings carry the text they matched, so that a scan " +
		"can mask it. Default `false`. It can't be turned off while an application masks with the engine."
	luaAuthDesc     = "The credential the script calls a service with. `hush.http_post` adds its header to each call."
	luaAuthTypeDesc = "'bearer' (sent as 'Authorization: Bearer <secret>'), 'basic' (sent as basic auth " +
		"with `username`), 'header' (sent as header `name`) or 'client_credentials' (an OAuth client, " +
		"`client_id` with the secret, that the gateway exchanges at `token_url` for access tokens)."
)

func Lua() *schema.Resource {
	auth := custom_mcp_application.AuthSchema(luaAuthDesc, luaAuthTypeDesc)
	auth.Elem.(*schema.Resource).Schema["name"].Description = "The header name, for type 'header' only. It cannot be 'Authorization': use 'bearer' or 'basic'."
	return engineType[client.LuaScanEngine]{
		name:        client.ScanEngineTypeLua,
		description: luaDesc,
		schema: map[string]*schema.Schema{
			"script": {
				Description:  luaScriptDesc,
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
			"params": {
				Description:      luaParamsDesc,
				Type:             schema.TypeString,
				Optional:         true,
				Default:          "{}",
				ValidateFunc:     isJSONObject,
				DiffSuppressFunc: structure.SuppressJsonDiff,
			},
			"supports_mask": {
				Description: luaSupportsMaskDesc,
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"auth": auth,
		},
		validate: func(_ context.Context, d *schema.ResourceDiff, _ any) error {
			return custom_mcp_application.ValidateAuth(d)
		},
		settings: luaSettings,
		flatten:  flattenLua,
	}.resource()
}

func isJSONObject(v any, key string) ([]string, []error) {
	var object map[string]any
	if err := json.Unmarshal([]byte(v.(string)), &object); err != nil || object == nil {
		return nil, []error{fmt.Errorf("%s must be a JSON object", key)}
	}
	return nil, nil
}

func luaSettings(d *schema.ResourceData) map[string]any {
	out := map[string]any{}
	if d.HasChange("script") {
		out["script"] = d.Get("script")
	}
	if d.HasChange("params") {
		out["params"] = json.RawMessage(d.Get("params").(string))
	}
	if d.HasChange("supports_mask") {
		out["supports_mask"] = d.Get("supports_mask")
	}
	if d.HasChange("auth") {
		// null, when the block is gone, removes the credential.
		out["auth"] = custom_mcp_application.ExpandAuth(d)
	}
	return out
}

func flattenLua(d *schema.ResourceData, engine *client.LuaScanEngine) map[string]any {
	return map[string]any{
		"script":        engine.Config.Script,
		"params":        string(engine.Config.Params),
		"supports_mask": engine.SupportsMask,
		"auth":          custom_mcp_application.FlattenAuth(d, engine.Auth, true),
	}
}
