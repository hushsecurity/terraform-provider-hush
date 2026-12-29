package mcp_application

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
)

const (
	resourceDescription = "An MCP application: an MCP server made available to agents through the " +
		"agent gateways of the deployments it is placed on. It is created from an entry of Hush's " +
		"catalog (see the `hush_mcp_catalog_entry` data source) or from a " +
		"`hush_custom_mcp_application`."
	appCatalogIDDesc = "The catalog entry the application is created from, such as 'github', or " +
		"a custom app's `app_catalog_id` ('custom-<name>'). Fixed at creation."
	nameDesc          = "The name agents see the application under: the catalog id, suffixed with the lowercased `url_label` when one was picked, then with `alias` when set."
	catalogNameDesc   = "The name the catalog shows for the entry."
	displayNameDesc   = "The name the application is shown under. Unique within the organization."
	descriptionDesc   = "A description of the application."
	deploymentIDsDesc = "The deployments whose gateways serve the application. A server Hush hosts " +
		"(the catalog entry's `hosted`) can only be placed on deployments of kind 'hosted'."
	urlLabelDesc = "Which of the entry's addresses to use, by label, when it has more than one " +
		"(the catalog entry's `urls`). Not allowed when it has one. Fixed at creation. It is " +
		"checked at plan time against the custom app as it stands, so an address added to a " +
		"custom app in the same apply that creates this application is refused: apply the " +
		"custom app first."
	aliasDesc = "Makes the application its own connection, for another account of the same server: " +
		"named with this suffix, with its own sign-in per user. Applications without it, or with " +
		"the same one, share a connection. Lowercase letters, digits and '-'. Fixed at creation."
	enabledDesc       = "Whether the gateways serve the application. A disabled application keeps its configuration."
	idJAGDesc         = "Connect users signed in to the gateway with Okta through Cross App Access (ID-JAG), with no sign-in to the app. Needs Cross App Access set up in Okta and in the app (see the catalog entry's `id_jag`); users it fails for connect as usual. Applications with the same `name` share it, so left unset it follows theirs; set it to false to turn it off."
	allowedAgentsDesc = "Limit the application to these agent types: 'claude', 'cursor', 'windsurf', 'vscode', 'openclaw', 'kiro', 'amazon-quick', 'devin', 'codex', 'gemini' and 'copilot'. Leave unset, or empty, to allow any agent."
	scopesDesc        = "The OAuth scopes to request from the server. Left unset, an application starts with the catalog entry's; removing the attribute later keeps the scopes the application has. An application of a custom app is rewritten whenever the custom app's scopes change, so set scopes on one of the two, not both."
	clientIDDesc      = "The client id of an OAuth app registered with the server. Required for an " +
		"entry with `manual_registration`. An application of a custom app left without one " +
		"inherits the custom app's client id and secret, and follows the custom app when they " +
		"change. Removing it removes the client secret too, except on an application of a " +
		"custom app, where removing it leaves the credentials the application has. An application " +
		"of `m365` or `azuredevops` left without one uses Hush's Entra app."
	clientSecretDesc      = "The client secret of that OAuth app. Stored in Terraform state; prefer client_secret_wo. The API never returns it."
	clientSecretWODesc    = "The client secret, kept out of Terraform state. Sent when client_secret_wo_version changes."
	clientSecretWOVerDesc = "Change to re-send client_secret_wo. Required with it: a write-only value is not in state, so without a version a rotated secret would never be sent."
	googleProjectIDDesc   = "The Google Cloud project the server bills its quota to. Required, and only allowed, for the Google Workspace entries: gcalendar, gdocs, gdrive, gmail, gpeople, gsheets and gslides."
	quickbooksDesc        = "The QuickBooks company the server works on. Required, and only allowed, for the 'quickbooks' entry."
	qbCompanyIDDesc       = "The QuickBooks company (realm) id."
	qbSandboxDesc         = "Whether the company is a sandbox one, reached with the Intuit app's development keys."
	authDesc              = "A fixed credential the gateway presents to the server instead of per-user OAuth, for an entry that takes one (the catalog entry's `auth_types`). With type 'connector' Hush issues the credential from an access credential, and the application takes no `client_id`. An application with `auth` cannot share its `name` with another application, so it needs an `alias` of its own when another application of the same entry and `url_label` exists. Required for an entry with `auth_required`. Removing it, or changing its type to or from 'connector', replaces the application."
	authTypeDesc          = "One of the entry's `auth_types`: 'bearer', 'basic', 'header', 'client_credentials' or 'connector'."
	authUsernameDesc      = "The user name, for type 'basic'."
	authNameDesc          = "The header the secret is sent in, for type 'header'."
	authClientIDDesc      = "The client id, for type 'client_credentials'."
	authTokenURLDesc      = "The token endpoint the gateway gets access tokens from, for type 'client_credentials'. Set by the entry, from `url_label`."
	authMethodDesc        = "How the client authenticates to the token endpoint, 'basic' or 'post', for type 'client_credentials'. Set by the entry."
	authSecretDesc        = "The token, password, header value or client secret, for every type but 'connector'. Stored in Terraform state; prefer secret_wo. The API never returns it."
	authSecretWODesc      = "The secret, kept out of Terraform state."
	authCredentialIDDesc  = "The access credential Hush issues the gateway's credential from, for type 'connector'. Its type must be one of the entry's `connector_types`, and it must serve the application's deployment: an application with a connector is placed on one deployment."
	authPrivilegeIDsDesc  = "The access privilege the issued credential gets, as a list of one, for type 'connector'. It must be of the access credential's type. A Datadog privilege needs `key_type = \"both\"`."
	authHeadersDesc       = "The templates of the headers the gateway sends, for type 'connector', as the entry sets them for the access credential's type. The gateway fills each `{item}` from the issued credential."
	authSecretWOVerDesc   = "Change to send a new secret_wo. Required with it: a write-only value is not in state, so without a version a new secret would never be sent."
	urlDesc               = "The address the gateway reaches the server at. Empty for a server Hush hosts."
	hostedDesc            = "Whether Hush hosts the server."
	oauthRelayDesc        = "Whether the server's OAuth flow goes through Hush's relay."
	toolsDesc             = "The tools the application offers, as copied from its catalog entry or custom app."
	toolNameDesc          = "The tool's name."
	toolTypeDesc          = "The tool's class: 'read', 'write' or 'destructive'."
	toolDescDesc          = "What the tool does."
	toolOperationDesc     = "What the gateway does when an agent calls the tool: 'allow', 'block' or 'user_consent'. This is the tool's own setting where it has one and its class default otherwise."
)

var (
	catalogIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	googleProject    = regexp.MustCompile(`^([a-z][a-z0-9-]{4,28}[a-z0-9]|[1-9][0-9]{5,19})$`)
	qbCompanyID      = regexp.MustCompile(`^[0-9]{1,20}$`)
)

func ResourceSchema() map[string]*schema.Schema {
	s := map[string]*schema.Schema{
		"app_catalog_id": {
			Description:  appCatalogIDDesc,
			Type:         schema.TypeString,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringMatch(catalogIDPattern, "must be lowercase letters, digits and dashes"),
		},
		"name":                 {Description: nameDesc, Type: schema.TypeString, Computed: true},
		"catalog_display_name": {Description: catalogNameDesc, Type: schema.TypeString, Computed: true},
		"display_name": {
			Description:  displayNameDesc,
			Type:         schema.TypeString,
			Required:     true,
			ValidateFunc: validation.StringIsNotWhiteSpace,
		},
		"description": {Description: descriptionDesc, Type: schema.TypeString, Optional: true},
		"deployment_ids": {
			Description: deploymentIDsDesc,
			Type:        schema.TypeSet,
			Required:    true,
			Elem: &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringMatch(regexp.MustCompile(`^dep-`), "deployment_id must start with 'dep-'"),
			},
		},
		"alias": {
			Description:  aliasDesc,
			Type:         schema.TypeString,
			Optional:     true,
			ForceNew:     true,
			ValidateFunc: validation.StringMatch(regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`), "must be lowercase letters, digits and '-'"),
		},
		"url_label": {
			Description: urlLabelDesc,
			Type:        schema.TypeString,
			Optional:    true,
			ForceNew:    true,
			// A read can only recover the label lowercased, from the name.
			DiffSuppressFunc: func(_, old, new string, _ *schema.ResourceData) bool {
				return strings.EqualFold(old, new)
			},
		},
		"enabled": {Description: enabledDesc, Type: schema.TypeBool, Optional: true, Default: true},
		"id_jag":  {Description: idJAGDesc, Type: schema.TypeBool, Optional: true, Computed: true},
		// No MinItems: an empty set means no limit, exactly as leaving it out
		// does, and it is what an import's generated configuration writes for
		// an application that has none.
		"allowed_agents": {
			Description: allowedAgentsDesc,
			Type:        schema.TypeSet,
			Optional:    true,
			Elem: &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringInSlice(client.AgentTypes, false),
			},
		},
		"scopes": {
			Description: scopesDesc,
			Type:        schema.TypeList,
			Optional:    true,
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"client_id": {
			Description: clientIDDesc,
			Type:        schema.TypeString,
			Optional:    true,
			// An application of a custom app takes the custom app's OAuth
			// client when it names none, and heimdall copies the custom app's
			// later changes to it; an Entra entry takes Hush's Entra app.
			// What a read finds then is inherited, not drift, and
			// "correcting" it to empty would send a null that strips the
			// credentials the application was given.
			DiffSuppressFunc: func(_, _, new string, d *schema.ResourceData) bool {
				id := d.Get("app_catalog_id").(string)
				return new == "" && (strings.HasPrefix(id, client.CustomAppCatalogPrefix) || slices.Contains(client.EntraMCPCatalogIDs, id))
			},
		},
		"client_secret": {
			Description:   clientSecretDesc,
			Type:          schema.TypeString,
			Optional:      true,
			Sensitive:     true,
			ConflictsWith: []string{"client_secret_wo"},
			RequiredWith:  []string{"client_id"},
		},
		"client_secret_wo": {
			Description:   clientSecretWODesc,
			Type:          schema.TypeString,
			Optional:      true,
			Sensitive:     true,
			WriteOnly:     true,
			ConflictsWith: []string{"client_secret"},
			RequiredWith:  []string{"client_id", "client_secret_wo_version"},
		},
		"client_secret_wo_version": {
			Description:  clientSecretWOVerDesc,
			Type:         schema.TypeString,
			Optional:     true,
			RequiredWith: []string{"client_secret_wo"},
		},
		"google_project_id": {
			Description:  googleProjectIDDesc,
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringMatch(googleProject, "must be a Google Cloud project id or number"),
		},
		"quickbooks": {
			Description: quickbooksDesc,
			Type:        schema.TypeList,
			Optional:    true,
			MaxItems:    1,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"company_id": {
					Description:  qbCompanyIDDesc,
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringMatch(qbCompanyID, "must be up to 20 digits"),
				},
				"sandbox": {Description: qbSandboxDesc, Type: schema.TypeBool, Optional: true, Default: false},
			}},
		},
		"auth": {
			Description: authDesc,
			Type:        schema.TypeList,
			Optional:    true,
			MaxItems:    1,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"type": {
					Description:  authTypeDesc,
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice(client.CatalogMCPAuthTypes, false),
				},
				"username":    {Description: authUsernameDesc, Type: schema.TypeString, Optional: true},
				"name":        {Description: authNameDesc, Type: schema.TypeString, Optional: true},
				"client_id":   {Description: authClientIDDesc, Type: schema.TypeString, Optional: true},
				"token_url":   {Description: authTokenURLDesc, Type: schema.TypeString, Computed: true},
				"auth_method": {Description: authMethodDesc, Type: schema.TypeString, Computed: true},
				"secret": {
					Description: authSecretDesc,
					Type:        schema.TypeString,
					Optional:    true,
					Sensitive:   true,
				},
				"secret_wo": {
					Description: authSecretWODesc,
					Type:        schema.TypeString,
					Optional:    true,
					Sensitive:   true,
					WriteOnly:   true,
				},
				"secret_wo_version": {
					Description: authSecretWOVerDesc,
					Type:        schema.TypeString,
					Optional:    true,
				},
				"access_credential_id": {Description: authCredentialIDDesc, Type: schema.TypeString, Optional: true},
				"access_privilege_ids": {
					Description: authPrivilegeIDsDesc,
					Type:        schema.TypeList,
					Optional:    true,
					Computed:    true,
					MaxItems:    1,
					Elem:        &schema.Schema{Type: schema.TypeString},
				},
				"headers": {
					Description: authHeadersDesc,
					Type:        schema.TypeMap,
					Computed:    true,
					Elem:        &schema.Schema{Type: schema.TypeString},
				},
			}},
		},
		"url":         {Description: urlDesc, Type: schema.TypeString, Computed: true},
		"hosted":      {Description: hostedDesc, Type: schema.TypeBool, Computed: true},
		"oauth_relay": {Description: oauthRelayDesc, Type: schema.TypeBool, Computed: true},
		"tools": {
			Description: toolsDesc,
			Type:        schema.TypeList,
			Computed:    true,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"name":        {Description: toolNameDesc, Type: schema.TypeString, Computed: true},
				"type":        {Description: toolTypeDesc, Type: schema.TypeString, Computed: true},
				"description": {Description: toolDescDesc, Type: schema.TypeString, Computed: true},
				"operation":   {Description: toolOperationDesc, Type: schema.TypeString, Computed: true},
			}},
		},
	}
	maps.Copy(s, assignmentSchema())
	maps.Copy(s, toolOperationsSchema())
	maps.Copy(s, rateLimitSchema())
	maps.Copy(s, scanSchema())
	return s
}
