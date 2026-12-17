package service_agent

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/assignment"
)

const (
	resourceDescription = "A service agent: an AI agent that signs in to Hush with the identity of the " +
		"workload it runs on (an AWS IAM role, a Kubernetes service account, an Azure / Entra service " +
		"principal, a GCP service account or Vertex AI agent, a Claude agent, a Devin session, a Workload Authorization Grant (e.g. Claude Managed Agents), a SPIFFE ID or any OIDC issuer) instead of a person's sign-in. It acts as itself or, when " +
		"`acts_for_users` is on, for a signed-in user. Give it apps with a `hush_mcp_application` " +
		"assignment rule on `agent.id`: assigning an app to all users does not cover service agents. " +
		"A client secret is managed with `hush_service_agent_client_secret`. An identity can belong " +
		"to one agent at a time: to move it to another agent, remove it from the first in one apply " +
		"and add it to the second in the next."
	nameDesc         = "The agent's name."
	descriptionDesc  = "What the agent does."
	enabledDesc      = "Whether the agent can sign in."
	actsForUsersDesc = "Whether the agent can act for a signed-in user, by exchanging the user's token " +
		"(RFC 8693 token exchange)."
	sessionLifetimeDesc = "Seconds (300 to 86400) the agent keeps acting for a user after exchanging " +
		"their token, past that token's expiry. Unset, it stops when the user's token expires. " +
		"Removing it ends the agent's running sessions. Needs `acts_for_users`."
	resourceAttrDesc = "What a front end passes as `resource` when it signs a user in for this agent " +
		"to act for them."
	userTokensDesc = "Lets the agent act for a user with the user's token from the gateway's identity " +
		"provider, instead of a Hush user token. Give " +
		"`audiences`, `clients` or both; each given must match. Needs `acts_for_users`."
	audiencesDesc = "Apps the token may be addressed to (`aud`): the agent's own app, or the front " +
		"ends that call it."
	clientsDesc = "Apps that may have obtained the token (`azp`, `client_id` or `cid`), for identity " +
		"providers whose `aud` names a shared API (e.g. Okta, PingOne)."
	assignmentDesc = "A rule naming users the agent may act for: any user matching one of the " +
		"rules; a rule matches when all of its `condition` blocks do. Without any, the agent may act " +
		"for every user of the gateway's identity provider. Takes effect with `acts_for_users`."
	matchDesc    = "One comparison of a property of the user."
	sourceDesc   = "Always 'user'."
	propertyDesc = "A claim of the user's identity provider profile, such as 'email', or 'groups' " +
		"for the groups the user is in."
	handedOffByDesc = "A rule naming agents that may hand off to this one, with or without a user: " +
		"any agent matching one of the rules; a rule matches when all of its `condition` blocks do. " +
		"Without any, every agent may, unless `accepts_hand_offs` is false."
	acceptsHandOffsDesc = "Whether agents may hand off to this one. False refuses every agent; " +
		"leave `handed_off_by` out then."
	agentMatchDesc    = "One comparison of a property of the agent handing off."
	agentSourceDesc   = "Always 'agent'."
	agentPropertyDesc = "Always 'id', the agent's id."

	awsDesc = "An AWS IAM role, signing in with `sts:GetWebIdentityToken` tokens whose audience is " +
		"the `issuer` of the `hush_agent_authorization_server` data source (`https://api.<realm>.hush-security.com/v1/deployments/<id>/agents`), not the deployment's `oidc_provider` audience."
	awsIssuerDesc = "The AWS account's outbound identity federation issuer, from " +
		"`aws iam get-outbound-web-identity-federation-info`."
	awsRoleDesc = "The role's ARN. The role needs `sts:GetWebIdentityToken`. With `subject_match = \"prefix\"`, " +
		"a role path ending in `/` (e.g. `arn:aws:iam::123456789012:role/agents/`) admits every role under it."
	k8sDesc = "A Kubernetes service account, signing in with a projected token whose audience is " +
		"the `issuer` of the `hush_agent_authorization_server` data source (`https://api.<realm>.hush-security.com/v1/deployments/<id>/agents`), not the deployment's `oidc_provider` audience."
	k8sIssuerDesc    = "The cluster's OIDC issuer, as its `/.well-known/openid-configuration` reports it."
	k8sNSDesc        = "The service account's namespace."
	k8sSADesc        = "The service account's name. Leave it out, with `subject_match = \"prefix\"`, to admit every service account in the namespace."
	azureDesc        = "An Azure / Entra service principal: a managed identity, an app registration or an Entra agent identity (e.g. a Foundry agent). It signs in with an app-only Entra token for `audience`, so it also sends `resource` (the gateway) when it signs in. The app registration must issue v2 tokens and be dedicated to Hush: anything that receives tokens for it could replay them."
	azureTenantDesc  = "The Entra tenant id, lowercase."
	azureSPDesc      = "The service principal's object id (the token's `sub`), lowercase."
	azureAudDesc     = "The application (client) id of the app registration the identity requests tokens for, lowercase."
	spiffeDesc       = "A SPIFFE workload, signing in with a JWT-SVID from an issuer with public OIDC discovery (SPIRE with `jwt_issuer` set and its OIDC Discovery Provider, Teleport Workload ID, a Vertex AI Agent Engine agent with Agent Identity), with the `issuer` of the `hush_agent_authorization_server` data source as its audience. Accepted for up to 24 hours."
	spiffeIssuerDesc = "The SVIDs' `iss`, an https URL whose `/.well-known/openid-configuration` is public."
	spiffeTDDesc     = "The trust domain, lowercase (e.g. `acme.org`)."
	spiffePathDesc   = "The SPIFFE ID's path (e.g. `/ns/prod/sa/invoice`). With `subject_match = \"prefix\"`, a path ending in `/` admits every ID under it; leave it out to admit the whole trust domain."
	gcpDesc          = "A GCP service account, signing in with its Google-signed ID token (the metadata server's identity endpoint, `generateIdToken` or `gcloud auth print-identity-token`) with the `issuer` of the `hush_agent_authorization_server` data source as its audience. Accepted for up to an hour."
	gcpIDDesc        = "The service account's unique ID (the token's `sub`), from `gcloud iam service-accounts describe <email> --format='value(uniqueId)'`."
	gcpEmailDesc     = "The service account's email. If set, the token's `email` must match, and Google adds it only when asked (`format=full` on the metadata server, `includeEmail` on `generateIdToken`)."
	gcpAgentDesc     = "A Vertex AI Agent Engine agent deployed with Agent Identity, signing in with its ID token (`google.oauth2.id_token.fetch_id_token`) with the `issuer` of the `hush_agent_authorization_server` data source as its audience. Accepted for up to 24 hours."
	gcpOrgDesc       = "The Google Cloud organization ID. Leave it out for a project without an organization."
	gcpProjectDesc   = "The project number (not its ID)."
	gcpLocDesc       = "The agent's region, e.g. `us-central1`. Leave it out, with `subject_match = \"prefix\"`, for every agent in the project."
	gcpEngineDesc    = "The agent's reasoning engine ID. Leave it out, with `subject_match = \"prefix\"`, for every agent in the location (or project)."
	claudeDesc       = "Claude agents of a Claude organization, such as Claude in Slack, signing in with Anthropic's agent identity token; Claude requests the Hush token itself. Without `agent_id`, every agent of the organization: narrow it with conditions such as `slack_channel_id`."
	claudeOrgDesc    = "The Claude organization ID (`org_...`), shown as Tenant ID in the Claude console's Connect an authorization server."
	claudeAgentDesc  = "One Claude agent (`cagt_...`). Leave it out for every agent of the organization."
	devinDesc        = "Devin sessions of a Devin organization, signing in with the session's OIDC token (`devin-oidc token --audience <issuer>`, from Cognition's `setup-devin-oidc` action, default subject keys) with the `issuer` of the `hush_agent_authorization_server` data source as its audience. Covers every session of the organization, for any user and trigger: narrow it with conditions such as `devin_trigger` or `service_user_id`."
	devinOrgDesc     = "The Devin organization ID (`org-...`), the token's `org_id` claim."
	devinIssuerDesc  = "The Devin URL that issues the tokens: `https://app.devin.ai` (the default), or a dedicated deployment's own URL."
	wagDesc          = "Agents of a platform that issues Workload Authorization Grants, e.g. Claude Managed Agents: the platform trades the grant at Hush's token endpoint itself, once per token (single use, at most 5 minutes). Without `subject`, every agent of the issuer; a shared issuer then needs `conditions`."
	wagIssuerDesc    = "The platform's issuer, e.g. `https://identity.anthropic.com/issuers/iss_...` from the `wag` credential in a Claude Managed Agents vault."
	wagSubjectDesc   = "One agent's identifier, the grant's `sub` (e.g. `wimse://identity.anthropic.com/issuers/<iss>/agent/<agent>`). Leave it out for every agent of the issuer."
	oidcDesc         = "Any OIDC issuer: a token from `issuer` whose `sub` is `subject`, with the `issuer` of the `hush_agent_authorization_server` data source as its audience."
	oidcIssuerDesc   = "The issuer, an https URL whose `/.well-known/openid-configuration` is public."
	oidcSubjectDesc  = "The token's `sub`, or with `subject_match = \"prefix\"` what it starts with: it ends " +
		"in `:` or `/` and has at least two parts (e.g. `repo:acme/`)."
	subjectMatchDesc = "'exact' (the default) or 'prefix'. The most specific credential wins: a workload's " +
		"own exact credential, else the longest prefix, so one agent can own a namespace or path and " +
		"another a narrower one inside it. If that credential refuses the token (a condition fails, or " +
		"its agent is disabled), a broader one is not tried."
	conditionsDesc = "Extra checks on the token's claims; all must hold."
	claimDesc      = "The claim: its name, or a path into nested claims (up to 5 names)."
	opDesc         = "'eq' (equal), 'pfx' (starts with) or 'sfx' (ends with)."
	valueDesc      = "The value to compare with. A list claim matches if any element does."
)

var (
	awsRolePattern     = regexp.MustCompile(`^arn:aws[a-z-]*:iam::\d{12}:role/[\w+=,.@/-]+$`)
	k8sNSPattern       = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	k8sSAPattern       = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)
	claudeOrgPattern   = regexp.MustCompile(`^org_[A-Za-z0-9_-]+$`)
	claudeAgentPattern = regexp.MustCompile(`^cagt_[A-Za-z0-9_-]+$`)
	devinOrgPattern    = regexp.MustCompile(`^org-[A-Za-z0-9]+$`)
	gcpLocPattern      = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
	gcpIDPattern       = regexp.MustCompile(`^[0-9]{1,32}$`)
	gcpEmailPattern    = regexp.MustCompile(`^[a-z0-9._-]+@([a-z0-9-]+\.)*gserviceaccount\.com$`)
	spiffeTDPattern    = regexp.MustCompile(`^[a-z0-9_-]+(\.[a-z0-9_-]+)*$`)
	spiffePathPattern  = regexp.MustCompile(`^(/[A-Za-z0-9._-]+)+/?$`)
	dotSegment         = regexp.MustCompile(`/\.\.?(/|$)`)
	guidPattern        = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

// credentialFields are each federated type's own fields, in the order they
// are written in a block.
var credentialFields = map[string][]string{
	client.CredentialAWSIAMRole: {"issuer", "role_arn", "subject_match"},
	client.CredentialKubernetes: {"issuer", "namespace", "service_account", "subject_match"},
	client.CredentialAzure:      {"tenant_id", "service_principal_id", "audience"},
	client.CredentialSPIFFE:     {"issuer", "trust_domain", "path", "subject_match"},
	client.CredentialGCP:        {"service_account_id", "service_account_email"},
	client.CredentialGCPAgent:   {"organization_id", "project_number", "location", "engine_id", "subject_match"},
	client.CredentialClaude:     {"organization_id", "agent_id", "subject_match"},
	client.CredentialDevin:      {"issuer", "organization_id"},
	client.CredentialWAG:        {"issuer", "subject", "subject_match"},
	client.CredentialOIDC:       {"issuer", "subject", "subject_match"},
}

func subjectMatchSchema() *schema.Schema {
	return &schema.Schema{
		Description:  subjectMatchDesc,
		Type:         schema.TypeString,
		Optional:     true,
		Default:      client.SubjectMatchExact,
		ValidateFunc: validation.StringInSlice([]string{client.SubjectMatchExact, client.SubjectMatchPrefix}, false),
	}
}

func conditionsSchema() *schema.Schema {
	return &schema.Schema{
		Description: conditionsDesc,
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    10,
		Elem: &schema.Resource{Schema: map[string]*schema.Schema{
			"claim": {
				Description: claimDesc,
				Type:        schema.TypeList,
				Required:    true,
				MinItems:    1,
				MaxItems:    5,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"op": {
				Description:  opDesc,
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "eq",
				ValidateFunc: validation.StringInSlice(client.ClaimOps, false),
			},
			"value": {
				Description:  valueDesc,
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
		}},
	}
}

func str(desc string, validate func(any, string) ([]string, []error)) *schema.Schema {
	return &schema.Schema{Description: desc, Type: schema.TypeString, Required: true, ValidateFunc: validate}
}

func credentialBlock(desc string, fields map[string]*schema.Schema) *schema.Schema {
	fields["conditions"] = conditionsSchema()
	return &schema.Schema{
		Description: desc,
		Type:        schema.TypeSet,
		Optional:    true,
		Elem:        &schema.Resource{Schema: fields},
	}
}

func ResourceSchema() map[string]*schema.Schema {
	https := validation.IsURLWithHTTPS
	guid := validation.StringMatch(guidPattern, "must be a lowercase GUID")
	return map[string]*schema.Schema{
		"name": {
			Description:  nameDesc,
			Type:         schema.TypeString,
			Required:     true,
			ValidateFunc: validation.StringLenBetween(1, 128),
		},
		"description": {
			Description:  descriptionDesc,
			Type:         schema.TypeString,
			Optional:     true,
			ValidateFunc: validation.StringLenBetween(0, 200),
		},
		"enabled":        {Description: enabledDesc, Type: schema.TypeBool, Optional: true, Default: true},
		"acts_for_users": {Description: actsForUsersDesc, Type: schema.TypeBool, Optional: true, Default: false},
		"user_session_lifetime": {
			Description:  sessionLifetimeDesc,
			Type:         schema.TypeInt,
			Optional:     true,
			ValidateFunc: validation.IntBetween(300, 86400),
		},
		"resource":   {Description: resourceAttrDesc, Type: schema.TypeString, Computed: true},
		"assignment": assignment.Schema(assignmentDesc, matchDesc, sourceDesc, propertyDesc, []string{"user"}),
		"handed_off_by": assignment.Schema(handedOffByDesc, agentMatchDesc, agentSourceDesc, agentPropertyDesc,
			[]string{"agent"}),
		"accepts_hand_offs": {Description: acceptsHandOffsDesc, Type: schema.TypeBool, Optional: true, Default: true},
		"user_tokens": {
			Description: userTokensDesc,
			Type:        schema.TypeList,
			Optional:    true,
			MaxItems:    1,
			Elem: &schema.Resource{Schema: map[string]*schema.Schema{
				"audiences": tokenClaims(audiencesDesc),
				"clients":   tokenClaims(clientsDesc),
			}},
		},
		client.CredentialAWSIAMRole: credentialBlock(awsDesc, map[string]*schema.Schema{
			"issuer":        str(awsIssuerDesc, https),
			"role_arn":      str(awsRoleDesc, validation.StringMatch(awsRolePattern, "must be an IAM role ARN")),
			"subject_match": subjectMatchSchema(),
		}),
		client.CredentialKubernetes: credentialBlock(k8sDesc, map[string]*schema.Schema{
			"issuer":    str(k8sIssuerDesc, https),
			"namespace": str(k8sNSDesc, validation.StringMatch(k8sNSPattern, "must be a Kubernetes namespace name")),
			"service_account": {
				Description:  k8sSADesc,
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringMatch(k8sSAPattern, "must be a Kubernetes service account name"),
			},
			"subject_match": subjectMatchSchema(),
		}),
		client.CredentialAzure: credentialBlock(azureDesc, map[string]*schema.Schema{
			"tenant_id":            str(azureTenantDesc, guid),
			"service_principal_id": str(azureSPDesc, guid),
			"audience":             str(azureAudDesc, guid),
		}),
		client.CredentialGCP: credentialBlock(gcpDesc, map[string]*schema.Schema{
			"service_account_id": str(gcpIDDesc, validation.StringMatch(gcpIDPattern, "must be a numeric unique ID")),
			"service_account_email": {
				Description:  gcpEmailDesc,
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringMatch(gcpEmailPattern, "must be a lowercase service account email"),
			},
		}),
		client.CredentialGCPAgent: credentialBlock(gcpAgentDesc, map[string]*schema.Schema{
			"organization_id": optionalStr(gcpOrgDesc, validation.StringMatch(gcpIDPattern, "must be numeric")),
			"project_number":  str(gcpProjectDesc, validation.StringMatch(gcpIDPattern, "must be the numeric project number")),
			"location":        optionalStr(gcpLocDesc, validation.StringMatch(gcpLocPattern, "must be a region, e.g. us-central1")),
			"engine_id":       optionalStr(gcpEngineDesc, validation.StringMatch(gcpIDPattern, "must be numeric")),
			"subject_match":   subjectMatchSchema(),
		}),
		client.CredentialClaude: credentialBlock(claudeDesc, map[string]*schema.Schema{
			"organization_id": str(claudeOrgDesc, validation.All(validation.StringLenBetween(1, 128),
				validation.StringMatch(claudeOrgPattern, "must be a Claude organization ID, org_..."))),
			"agent_id": optionalStr(claudeAgentDesc, validation.All(validation.StringLenBetween(1, 128),
				validation.StringMatch(claudeAgentPattern, "must be a Claude agent ID, cagt_..."))),
		}),
		client.CredentialDevin: credentialBlock(devinDesc, map[string]*schema.Schema{
			"organization_id": str(devinOrgDesc, validation.All(validation.StringLenBetween(1, 128),
				validation.StringMatch(devinOrgPattern, "must be a Devin organization ID, org-..."))),
			"issuer": {Description: devinIssuerDesc, Type: schema.TypeString, Optional: true, Default: client.DevinIssuer, ValidateFunc: https},
		}),
		client.CredentialWAG: credentialBlock(wagDesc, map[string]*schema.Schema{
			"issuer":  str(wagIssuerDesc, https),
			"subject": optionalStr(wagSubjectDesc, validation.StringLenBetween(1, 2048)),
		}),
		client.CredentialSPIFFE: credentialBlock(spiffeDesc, map[string]*schema.Schema{
			"issuer": str(spiffeIssuerDesc, https),
			"trust_domain": str(spiffeTDDesc, validation.All(validation.StringLenBetween(1, 255),
				validation.StringMatch(spiffeTDPattern, "must be a lowercase SPIFFE trust domain"))),
			"path": {
				Description: spiffePathDesc,
				Type:        schema.TypeString,
				Optional:    true,
				ValidateFunc: validation.All(
					validation.StringMatch(spiffePathPattern, "must be a SPIFFE ID path, e.g. /ns/prod/sa/invoice"),
					validation.StringDoesNotMatch(dotSegment, "must not have . or .. segments")),
			},
			"subject_match": subjectMatchSchema(),
		}),
		client.CredentialOIDC: credentialBlock(oidcDesc, map[string]*schema.Schema{
			"issuer":        str(oidcIssuerDesc, https),
			"subject":       str(oidcSubjectDesc, validation.StringLenBetween(1, 2048)),
			"subject_match": subjectMatchSchema(),
		}),
	}
}

// identityFields are the fields that name the identity; the rest of a block
// (its conditions, an Azure audience) can change while the identity stays.
var identityFields = map[string][]string{
	client.CredentialAWSIAMRole: {"issuer", "role_arn"},
	client.CredentialKubernetes: {"issuer", "namespace", "service_account"},
	client.CredentialAzure:      {"tenant_id", "service_principal_id"},
	client.CredentialSPIFFE:     {"issuer", "trust_domain", "path"},
	client.CredentialGCP:        {"service_account_id"},
	client.CredentialGCPAgent:   {"project_number", "location", "engine_id"},
	client.CredentialClaude:     {"organization_id", "agent_id"},
	client.CredentialDevin:      {"issuer", "organization_id"},
	client.CredentialWAG:        {"issuer", "subject"},
	client.CredentialOIDC:       {"issuer", "subject"},
}

// credential is a federated credential keyed two ways: key by everything in
// it (a changed block is a different credential), identity by the issuer and
// subject heimdall binds once per organization, whatever the block's type.
type credential struct {
	key      string
	identity string
	body     map[string]any
	id       string // heimdall's id, for one it holds
}

func newCredential(body map[string]any) (credential, error) {
	key, err := credentialKey(body)
	if err != nil {
		return credential{}, err
	}
	issuer, subject := identityOf(body)
	return credential{key: key, identity: issuer + " " + subject, body: body}, nil
}

// identityOf derives the issuer and subject as heimdall does, so a typed block
// and the oidc block naming the same identity collide here too.
func identityOf(body map[string]any) (issuer, subject string) {
	field := func(name string) string { v, _ := body[name].(string); return v }
	switch body["type"] {
	case client.CredentialAWSIAMRole:
		return field("issuer"), field("role_arn")
	case client.CredentialKubernetes:
		return field("issuer"), "system:serviceaccount:" + field("namespace") + ":" + field("service_account")
	case client.CredentialAzure:
		return "https://login.microsoftonline.com/" + field("tenant_id") + "/v2.0", field("service_principal_id")
	case client.CredentialGCP:
		return "https://accounts.google.com", field("service_account_id")
	case client.CredentialGCPAgent:
		parent, domain := "projects/"+field("project_number"), "agents.global.proj-"+field("project_number")
		if org := field("organization_id"); org != "" {
			parent, domain = "organizations/"+org, "agents.global.org-"+org
		}
		domain += ".system.id.goog"
		path := "/resources/aiplatform/projects/" + field("project_number") + "/"
		if loc := field("location"); loc != "" {
			path += "locations/" + loc + "/"
		}
		if engine := field("engine_id"); engine != "" {
			path += "reasoningEngines/" + engine
		}
		return "https://sts.googleapis.com/v1/" + parent + "/locations/global/workloadIdentityPools/" + domain,
			"spiffe://" + domain + path
	case client.CredentialClaude:
		return client.ClaudeIssuer, "wimse://identity.anthropic.com/org/" + field("organization_id") + "/agent/" + field("agent_id")
	case client.CredentialDevin:
		return field("issuer"), "org_id:" + field("organization_id")
	case client.CredentialSPIFFE:
		path := field("path")
		if path == "" {
			path = "/"
		}
		return field("issuer"), "spiffe://" + field("trust_domain") + path
	default:
		return field("issuer"), field("subject")
	}
}

// getter is what both a plan's diff and an applied resource read from.
type getter interface {
	Get(string) any
}

// configuredCredentials reads every federated credential block.
func configuredCredentials(d getter) ([]credential, error) {
	var out []credential
	for _, kind := range client.FederatedCredentialTypes {
		for _, raw := range d.Get(kind).(*schema.Set).List() {
			block, _ := raw.(map[string]any)
			body := map[string]any{"type": kind}
			for _, field := range credentialFields[kind] {
				value, _ := block[field].(string)
				setField(body, field, value)
			}
			if kind == client.CredentialWAG && body["subject"] == nil ||
				kind == client.CredentialClaude && body["agent_id"] == nil {
				body["subject_match"] = client.SubjectMatchPrefix // every agent of the issuer or org
			}
			conditions, _ := block["conditions"].([]any)
			if conditions := expandConditions(conditions); len(conditions) > 0 {
				body["conditions"] = conditions
			}
			c, err := newCredential(body)
			if err != nil {
				return nil, err
			}
			out = append(out, c)
		}
	}
	return out, nil
}

func expandConditions(blocks []any) []client.ClaimCondition {
	out := make([]client.ClaimCondition, 0, len(blocks))
	for _, raw := range blocks {
		block, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		claims, _ := block["claim"].([]any)
		claim := []string{}
		for _, name := range claims {
			if name, ok := name.(string); ok {
				claim = append(claim, name)
			}
		}
		op, _ := block["op"].(string)
		value, _ := block["value"].(string)
		out = append(out, client.ClaimCondition{Claim: claim, Op: op, Value: value})
	}
	return out
}

// existingCredential keys a credential heimdall holds the same way as a block.
func existingCredential(c client.AgentCredential) (credential, error) {
	body := map[string]any{"type": c.Type}
	values := map[string]string{
		"issuer": c.Issuer, "role_arn": c.RoleARN, "namespace": c.Namespace,
		"service_account": c.ServiceAccount, "tenant_id": c.TenantID,
		"service_principal_id": c.ServicePrincipalID, "audience": c.Audience, "subject": c.Subject,
		"trust_domain": c.TrustDomain, "path": c.Path,
		"service_account_id": c.ServiceAccountID, "service_account_email": c.ServiceAccountEmail,
		"organization_id": c.OrganizationID, "project_number": c.ProjectNumber, "location": c.Location,
		"engine_id": c.EngineID, "subject_match": c.SubjectMatch, "agent_id": c.AgentID,
	}
	for _, field := range credentialFields[c.Type] {
		setField(body, field, values[field])
	}
	if len(c.Conditions) > 0 {
		body["conditions"] = c.Conditions
	}
	out, err := newCredential(body)
	out.id = c.ID
	return out, err
}

// setField leaves out what heimdall takes as absent: an omitted service
// account and the other optional fields, and an exact match (its default), so
// heimdall from before subject prefixes accepts the body and keys match what
// either version returns.
var optionalFields = map[string]bool{
	"service_account": true, "path": true, "service_account_email": true,
	"organization_id": true, "location": true, "engine_id": true, "subject": true, "agent_id": true,
}

// prefixOptional fields may be empty in a prefix credential.
var prefixOptional = map[string]bool{"service_account": true, "path": true, "location": true, "engine_id": true}

func optionalStr(desc string, validate func(any, string) ([]string, []error)) *schema.Schema {
	return &schema.Schema{Description: desc, Type: schema.TypeString, Optional: true, ValidateFunc: validate}
}

func setField(body map[string]any, field, value string) {
	if (optionalFields[field] && value == "") ||
		(field == "subject_match" && value != client.SubjectMatchPrefix) {
		return
	}
	body[field] = value
}

func isPrefix(body map[string]any) bool {
	return body["subject_match"] == client.SubjectMatchPrefix
}

// credentialKey is the body as canonical JSON: map keys sort, and both sides
// carry conditions as client.ClaimCondition.
func credentialKey(body map[string]any) (string, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("encoding credential: %w", err)
	}
	return string(data), nil
}

func isFederated(kind string) bool {
	_, ok := credentialFields[kind]
	return ok
}

// flatten writes what heimdall returns. Client secrets have their own
// resource, so they are left out here.
func flatten(d *schema.ResourceData, agent *client.ServiceAgent) error {
	blocks := map[string][]any{}
	for _, kind := range client.FederatedCredentialTypes {
		blocks[kind] = []any{}
	}
	for _, c := range agent.Credentials {
		var block map[string]any
		switch c.Type {
		case client.CredentialAWSIAMRole:
			block = map[string]any{"issuer": c.Issuer, "role_arn": c.RoleARN}
		case client.CredentialKubernetes:
			block = map[string]any{
				"issuer": c.Issuer, "namespace": c.Namespace, "service_account": c.ServiceAccount,
			}
		case client.CredentialAzure:
			block = map[string]any{
				"tenant_id": c.TenantID, "service_principal_id": c.ServicePrincipalID,
				"audience": c.Audience,
			}
		case client.CredentialGCP:
			block = map[string]any{
				"service_account_id": c.ServiceAccountID, "service_account_email": c.ServiceAccountEmail,
			}
		case client.CredentialGCPAgent:
			block = map[string]any{
				"organization_id": c.OrganizationID, "project_number": c.ProjectNumber,
				"location": c.Location, "engine_id": c.EngineID,
			}
		case client.CredentialClaude:
			block = map[string]any{"organization_id": c.OrganizationID, "agent_id": c.AgentID}
		case client.CredentialDevin:
			block = map[string]any{"issuer": c.Issuer, "organization_id": c.OrganizationID}
		case client.CredentialWAG:
			block = map[string]any{"issuer": c.Issuer, "subject": c.Subject}
		case client.CredentialSPIFFE:
			block = map[string]any{"issuer": c.Issuer, "trust_domain": c.TrustDomain, "path": c.Path}
		case client.CredentialOIDC:
			block = map[string]any{"issuer": c.Issuer, "subject": c.Subject}
		default:
			continue
		}
		if c.Type != client.CredentialAzure && c.Type != client.CredentialGCP &&
			c.Type != client.CredentialDevin && c.Type != client.CredentialWAG &&
			c.Type != client.CredentialClaude {
			block["subject_match"] = client.SubjectMatchExact
			if c.SubjectMatch == client.SubjectMatchPrefix {
				block["subject_match"] = client.SubjectMatchPrefix
			}
		}
		block["conditions"] = flattenConditions(c.Conditions)
		blocks[c.Type] = append(blocks[c.Type], block)
	}

	values := map[string]any{
		"name":                  agent.Name,
		"description":           agent.Description,
		"enabled":               agent.Enabled,
		"acts_for_users":        agent.ActsForUsers,
		"user_tokens":           flattenUserTokens(agent.UserTokens),
		"user_session_lifetime": agent.UserSessionLifetime,
		"assignment":            assignment.Flatten(agent.Assignments),
		"handed_off_by":         assignment.Flatten(agent.HandedOffBy),
		"accepts_hand_offs":     agent.HandedOffBy == nil || len(agent.HandedOffBy) > 0,
		"resource":              agent.Resource,
	}
	for kind, list := range blocks {
		values[kind] = list
	}
	for key, value := range values {
		if err := d.Set(key, value); err != nil {
			return fmt.Errorf("setting %s: %w", key, err)
		}
	}
	return nil
}

func flattenConditions(conditions []client.ClaimCondition) []any {
	out := make([]any, 0, len(conditions))
	for _, c := range conditions {
		claim := make([]any, 0, len(c.Claim))
		for _, name := range c.Claim {
			claim = append(claim, name)
		}
		out = append(out, map[string]any{"claim": claim, "op": c.Op, "value": c.Value})
	}
	return out
}

// validateCredentials refuses at plan time what heimdall would refuse halfway
// through an apply: the same identity twice, or more than it allows.
func validateCredentials(d getter) error {
	wanted, err := configuredCredentials(d)
	if err != nil {
		return err
	}
	if len(wanted) > client.MaxAgentCredentials {
		return fmt.Errorf("an agent can have at most %d identities, got %d",
			client.MaxAgentCredentials, len(wanted))
	}
	seen := map[string]bool{}
	for _, c := range wanted {
		if !identityKnown(c) {
			continue // a value from another resource, unknown until apply
		}
		if seen[c.identity] {
			return fmt.Errorf("the same identity is written twice: %s", c.identity)
		}
		seen[c.identity] = true
	}
	return nil
}

func identityKnown(c credential) bool {
	for _, field := range identityFields[c.body["type"].(string)] {
		if prefixOptional[field] && isPrefix(c.body) {
			continue
		}
		if v, _ := c.body[field].(string); v == "" {
			return false
		}
	}
	return true
}

func tokenClaims(desc string) *schema.Schema {
	return &schema.Schema{
		Description: desc,
		Type:        schema.TypeList,
		Optional:    true,
		MaxItems:    20,
		Elem:        &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.StringLenBetween(1, 512)},
	}
}

// sessionLifetime is nil when unset (0).
func sessionLifetime(d getter) *int {
	if v := d.Get("user_session_lifetime").(int); v > 0 {
		return &v
	}
	return nil
}

// expandUserTokens is nil without a block. An empty list isn't sent: heimdall
// takes a missing list as not checked.
func expandUserTokens(d getter) *client.UserTokens {
	blocks, _ := d.Get("user_tokens").([]any)
	if len(blocks) == 0 {
		return nil
	}
	block, _ := blocks[0].(map[string]any) // nil for an empty block
	strs := func(key string) []string {
		var out []string
		values, _ := block[key].([]any)
		for _, v := range values {
			if s, ok := v.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return &client.UserTokens{Audiences: strs("audiences"), Clients: strs("clients")}
}

func flattenUserTokens(tokens *client.UserTokens) []any {
	if tokens == nil {
		return []any{}
	}
	return []any{map[string]any{"audiences": tokens.Audiences, "clients": tokens.Clients}}
}

// validateUserTokens wants at least one list in a user_tokens block.
func validateUserTokens(d *schema.ResourceDiff) error {
	if !d.NewValueKnown("user_tokens.0.audiences") || !d.NewValueKnown("user_tokens.0.clients") {
		return nil
	}
	if tokens := expandUserTokens(d); tokens != nil && tokens.Audiences == nil && tokens.Clients == nil {
		return fmt.Errorf("user_tokens: give audiences, clients or both")
	}
	return nil
}

// expandHandedOffBy is empty, not nil, when no agent may hand off.
func expandHandedOffBy(d getter) []client.Assignment {
	if !d.Get("accepts_hand_offs").(bool) {
		return []client.Assignment{}
	}
	return expandAssignments(d, "handed_off_by")
}

// expandAssignments is nil without rules, which heimdall takes as anyone.
func expandAssignments(d getter, key string) []client.Assignment {
	if rules := assignment.Expand(d, key); len(rules) > 0 {
		return rules
	}
	return nil
}
