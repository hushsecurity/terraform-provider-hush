# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

### Changed

* **Breaking: `hush_access_policy` takes `aws-ec2:` attestation criteria in place of `jwt:` ones**, as the Hush API no longer accepts `jwt:` criteria. A policy with `oidc_provider_id`, of a `hush_oidc_provider` of type `aws`, matches an EC2 instance's AWS token with `aws-ec2:role`, `aws-ec2:region`, `aws-ec2:vpc` and `aws-ec2:role-tag` criteria; the resource's schema gives their rules. Needs a Hush release with `aws-ec2:` criteria, and an access manager of at least 0.41.0. Rewrite each `jwt:` criterion; a `jwt:pfx` on a role path has no direct equivalent, so tag the roles and match the tag with `aws-ec2:role-tag`:

  ```hcl
  # Before
  attestation_criteria {
    type  = "jwt:eq"
    key   = "sub"
    value = aws_iam_role.app.arn
  }

  # After
  attestation_criteria {
    type  = "aws-ec2:role"
    value = aws_iam_role.app.arn
  }
  ```

## [1.50.0] - 2026-12-31

### Added

* **Connector credentials for MCP applications**: `hush_mcp_application` takes `auth` with `type = "connector"`, for a catalog entry that lists `connector` in its `auth_types`. `access_credential_id` names an access credential and `access_privilege_ids` its access privilege; Hush issues the server's credential from them, and the gateway sends it in the headers the entry sets, shown in `auth.headers`. The application holds no secret and takes no `client_id`. The access credential must be of one of the entry's `connector_types`, which `hush_mcp_catalog_entry` now shows, and must serve the application's deployment, so an application with a connector is placed on one deployment. Another access credential or privilege is changed in place; adding a connector to an application, or swapping it for another type of `auth`, replaces the application. Needs a Hush release with connector auth on MCP applications, and a gateway on the deployment that supports it: an older gateway leaves the application out.

  ```hcl
  resource "hush_mcp_application" "coralogix" {
    app_catalog_id = "coralogix"
    display_name   = "Coralogix"
    deployment_ids = [hush_deployment.gateway.id]
    url_label      = "EU2"

    auth {
      type                 = "connector"
      access_credential_id = hush_coralogix_access_credential.gateway.id
      access_privilege_ids = [hush_coralogix_access_privilege.data_querying.id]
    }
  }
  ```

* **Lua scan engines**: `hush_lua_scan_engine` runs your own Lua `script` on the gateway to find sensitive data in tool results, with its `params` (JSON), a credential for the service it calls (`auth`, as on `hush_custom_mcp_application`) and `supports_mask`. The `hush_scan_engine` data source reads a scan engine of any type by `id` or `name`.

* **Google DLP scan engines**: `hush_google_dlp_scan_engine` finds sensitive data in tool results with Google Cloud's Sensitive Data Protection, in a `project_id` and optionally a `region`, with the detectors in `info_types` and those of an `inspect_template`. Its `credential` is an API key, a service account key, or an on-prem gateway's own Google identity.

* **Microsoft Purview scan engines**: `hush_microsoft_purview_scan_engine` evaluates tool results against the DLP policies of an Entra tenant (`tenant_id`), for one user (`user_id`) or, with `use_entra_user`, for the caller. Its `credential` is an Entra app's client secret, or the app an on-prem gateway's pod is federated with. It can't mask.

* **Scans on MCP applications**: `hush_mcp_application` takes `scan` blocks, each scanning the results of all the application's tools, of its tools of one class, or of one tool with one scan engine. `action` is `warn`, `mask`, `block` or `disable`, and `fail_mode` says what happens to a result the engine fails to scan. A call's arguments aren't scanned, and `block` withholds the result of a call that has already run. **Before you apply with this version**: the configuration is the full list of an application's scans, as it is for `rate_limit`, so scans set in the console on an application Terraform manages are planned for removal until you write them as `scan` blocks. The data source shows an application's scans.

  ```hcl
  resource "hush_google_dlp_scan_engine" "personal_data" {
    name           = "personal-data"
    display_name   = "Personal data (Google DLP)"
    deployment_ids = [hush_deployment.gateway.id]
    project_id     = "acme-dlp"
    info_types     = ["EMAIL_ADDRESS", "CREDIT_CARD_NUMBER"]

    credential {
      type              = "gcp_service_account"
      secret_wo         = var.dlp_service_account_key
      secret_wo_version = "1"
    }
  }

  resource "hush_mcp_application" "datadog" {
    app_catalog_id = "datadog"
    display_name   = "Datadog"
    deployment_ids = [hush_deployment.gateway.id]
    url_label      = "EU"

    scan {
      engine_id   = hush_google_dlp_scan_engine.personal_data.id
      target_type = "app"
      action      = "mask"
    }
  }
  ```

### Changed

* **`hush_cedar_policy`**: policies can also decide on prompts (`Action::"GetPrompt"`, `Prompt::"<app>/<prompt>"`) and resources (`Action::"ReadResource"`, `Resource::"<uri>"`). `resource.uri`, for patterns, is only for policies scoped to `Action::"ReadResource"` or `Resource`. A matching `@consent` policy blocks prompts and resources, since only tools can ask for consent. Policies already applied change too: one that names no action now covers prompts and resources, and an application whose `permit` policies cover only tools has its prompts and resources blocked. A policy that reads an argument can fail on prompts and resources, since resources have none and prompt arguments can be missing. Use `action == Action::"CallTool"` to keep a policy on tools only. Needs a Hush release and a gateway that support it: an older gateway doesn't check prompts and resources.

### Fixed

* **Changing `auth` from `client_credentials` to another type**: on `hush_custom_mcp_application` and `hush_custom_api_application`, the plan was refused over `scopes` the configuration no longer had, or the apply over an `auth_method` it didn't have. The type is now changed in place.

* **Cloudflare docs**: the `hush_cloudflare_access_privilege` example that deploys one Worker granted `Workers Scripts Write`, an account group, on a `worker_scripts` grant, so its policy failed when the access manager issued the token. It now grants `Individual Workers Editor`, and the page names the `Individual Workers ...` groups for a grant on Workers. The pages also say that `client_ip` takes the workload's public egress addresses, that a call from outside the filter answers `401` on account endpoints and `403` on zone endpoints while `tokens/verify` still answers `active`, that the credential reaches most Cloudflare products but not all, and that `account_id` cannot change while a token issued from the credential awaits revocation.

## [1.49.0] - 2026-12-27

### Added

* **Access manager without SPIRE (JWT callers)**: workloads can now identify themselves to the access manager with a JWT instead of a SPIRE identity, so an access manager serving only JWT callers needs neither SPIRE nor Kubernetes and can run on EC2. `hush_oidc_provider` (and its data source, by ID or name) manages the issuer whose tokens it accepts. `type = "aws"` takes an AWS account's outbound identity federation issuer, `https://<uuid>.tokens.sts.global.api.aws`, whose tokens any IAM role allowed `sts:GetWebIdentityToken` can get, and Hush derives its `jwks_uri`; `type = "custom"`, the default, takes any issuer with its `jwks_uri`. `type` cannot change in place, and Hush refuses to delete a provider an access policy uses, so a provider a policy uses needs `lifecycle { create_before_destroy = true }` for `type` to change. `hush_access_policy` takes `oidc_provider_id` and `jwt:eq`, `jwt:pfx` and `jwt:sfx` attestation criteria, whose `key` is a claim name; the workload exchanges its JWT with the access manager for a session token and fetches the secrets of the policies its claims match. The plan refuses `jwt:` criteria without `oidc_provider_id` or mixed with `k8s:` ones, `oidc_provider_id` without `jwt:` criteria or with a delivery other than `env_delivery_config` and `sdk_delivery_config`, and a `jwt:` criterion without a `key`, with a `:` in it or with an empty `value`. Removing `oidc_provider_id` clears it. The API refuses at apply a policy that does not name the workload for its provider's type: for `aws`, a `jwt:eq` on `sub` with a role ARN or a `jwt:pfx` on a role path ending in `/` below the root; for `custom`, a `jwt:eq` or `jwt:pfx` on `sub`. Needs a Hush release with OIDC providers, and an access manager with JWT authentication enabled.

* **`hush_cedar_policy`** resource and data source: a Cedar policy on an MCP or API application's tool calls, by argument, group, user attribute, agent or time. Its text can come from a file with `file()`. `mode = "monitor"` only logs what it would block, and `on_error` says what happens to a call the policy fails on. Enforcing policies needs a gateway that supports it.

* **Coralogix credentials**: `hush_coralogix_access_credential` holds a Coralogix team API key with the `APIKeys` preset (`api_key` / `api_key_wo`), the team's `region` and its Company ID as `team_id`. The access manager creates a team API key per policy version and delivers its `api_key`, `domain` and `region`. `hush_coralogix_access_privilege` sets the key's `presets` and `permissions`; the `SendData` preset alone makes a Send-Your-Data key, for OpenTelemetry collectors. Removing either list from the configuration clears it in Hush. `region` and `team_id` change only together with a new key, and are refused while anything uses the credential or a key issued from it awaits revocation. Coralogix keeps a deleted key working for about 7 to 8 minutes. Needs hush-am 0.38.1 or later.

### Changed

* **Breaking: `hush_resource_server` token claims take a `type` and a `value`**, replacing `attribute`. `type = "attribute"` takes a user attribute name in `value`, as `attribute` did (`groups` gives the user's group names). `type = "cel"` takes a CEL expression of up to 1024 characters over `user` (the user's attributes) and `agent` (`id`, `name`), such as `user.given_name + " " + user.family_name`, `user.email.lowerAscii()` or `{"client_id": "orders-api"}`. An invalid expression or claim name fails the apply with the reason. Rewrite each `token_claim` block:

  ```hcl
  # Before
  token_claim {
    name      = "teams"
    attribute = "groups"
  }

  # After
  token_claim {
    name  = "teams"
    type  = "attribute"
    value = "groups"
  }
  ```

* **Plain-name audiences**: the `audience` of `hush_resource_server` can be a plain name such as `orders-api`, as well as an absolute URI. It takes up to 2048 characters, with no spaces and no `#fragment`, and stays unique in the organization.

Both need a Hush release with claim types and plain-name audiences.

## [1.48.0] - 2026-12-20

### Added

* **More agent types for `allowed_agents`**: `hush_mcp_application` and `hush_api_application` now accept `codex`, `gemini` and `copilot`, and the existing `kiro` and `amazon-quick`. Needs a Hush release with these agent types.

### Changed

* **`claude-code` no longer accepted in `allowed_agents`**: Hush rejects it on write and reads it back as `claude`, so it failed at apply and drifted on every plan. Use `claude`; it now fails at plan with the list of allowed values.

## [1.47.0] - 2026-12-17

### Added

* **Claude agent service agent credentials**: a `claude` block on `hush_service_agent` (and its data source) binds the Claude agents of a Claude organization, such as Claude in Slack, signing in with Anthropic's agent identity token: `organization_id`, and `agent_id` for one agent (left out: every agent of the organization; narrow it with `conditions` such as `slack_channel_id`).

### Fixed

* **Unit credentials need hush-am 0.38.0**: `hush_unit_access_credential` documented hush-am 0.35.1 as its minimum, but the first chart whose access manager carries the Unit connector is 0.38.0. A Hush release with the corrected minimum refuses a Unit credential on a deployment running an older chart at apply.

## [1.46.0] - 2026-12-16

### Added

* **Workload Authorization Grant service agent credentials**: a `wag` block on `hush_service_agent` (and its data source) binds the agents of a platform that issues Workload Authorization Grants, e.g. Claude Managed Agents: `issuer`, and `subject` for one agent (left out: every agent of the issuer; a shared issuer then needs `conditions`). The platform trades the grant at the token endpoint itself, single use, for up to 5 minutes. Needs a Hush release with the `wag` credential type.
* **Devin service agent credentials**: a `devin` block on `hush_service_agent` (and its data source) binds the Devin sessions of a Devin organization, signing in with the session's OIDC token: `organization_id`, and `issuer` for a dedicated Devin deployment (default `https://app.devin.ai`). `allowed_agents` on `hush_mcp_application` and `hush_api_application` takes `devin`. Needs a Hush release with the `devin` credential type.

## [1.45.0] - 2026-12-16

### Added

* **MongoDB Atlas grants on other databases**: a `db` on each `grants` block of `hush_mongodb_atlas_access_privilege` (and its data source) applies the grant to that database; left unset, the grant applies to the access credential's `db_name`, as before, so one credential and policy can reach several databases. A `db` must follow MongoDB's database-name rules (1 to 64 characters, none of `/\. "$*<>:|?` or a space), checked at plan time. The grant's actions may now include `LIST_SEARCH_INDEXES`, which takes effect only with `FIND` on the same resource. Needs a Hush release with grant databases: before it, the API refuses a grant that sets `db` or `LIST_SEARCH_INDEXES`.
* **Unit credentials**: `hush_unit_access_credential` holds a Unit (unit.co) Org API token (`api_token` / `api_token_wo`) and its `environment`, `sandbox` or `live`; the Hush API reads the token's Unit user into `user_id`. The access manager mints an Org API token of the same user per policy version and delivers its `api_token` and `api_url`. `hush_unit_access_privilege` sets the token's `scopes` and the IPv4 `source_ips` it works from, or `all_source_ips = true` for any address, never by default. It may also restrict the token to some accounts or cards with `resources` blocks, one per type; leaving them out reaches every account and card. `source_ips` and `resources` bind only the token Hush mints: a token the workload mints from it carries neither, only the scopes. `environment` changes only together with a new token; another environment or a token of another Unit user is refused while anything uses the credential or a token minted from it awaits revocation. Any Unit Org API token can mint further tokens of its user, which Hush never revokes. Needs hush-am 0.35.1 or later.

### Changed

* **Access names**: the `name` of `hush_access_policy` and of every `hush_*_access_credential` and `hush_*_access_privilege` takes 1 to 128 characters, counted as characters as the Hush API counts them. The plan took up to 255 bytes, which the API refused past 60 characters at apply, and up to 60 characters on the Cloudflare resources; a name of 129 characters or more is now refused at plan time. Needs a Hush release with 128-character names: before it, a name of 61 to 128 characters passes the plan and fails at apply.
* **Consent methods default**: the `hush_agw_consent_methods` data source reads `["oidc_callback"]`, the methods the gateway uses, for a deployment whose methods were never set, instead of an empty set; the resource can now import such a deployment. A configuration that took an empty set to mean "never set" no longer sees one. Needs a Hush release with the change: before it, the data source fails with `no deployment found` for such a deployment.
* **Cloudflare privileges**: organizations no longer get predefined Cloudflare privileges, so the documentation no longer mentions them. Write each privilege with `hush_cloudflare_access_privilege`; its data source still reads any privilege by ID.

## [1.44.0] - 2026-12-07

### Added

* **Cloudflare credentials**: `hush_cloudflare_access_credential` holds a Cloudflare `account_id` and a root account API token (`api_token` / `api_token_wo`) with the `Account API Tokens` `Edit` permission. The access manager issues a Cloudflare API token per policy version and delivers its `api_token` and `account_id`, plus the S3 `access_key_id`, `secret_access_key` and `endpoint` of the same token for R2. `hush_cloudflare_access_privilege` sets what the token may do: 1 to 10 ordered `grants`, each an `effect`, Cloudflare `permission_groups` and the `resources` of one `type` (`account`, `zones`, `r2_buckets` or `worker_scripts`), and a required `client_ip` filter. Every zone, bucket, Worker or address is always its `all_*` flag, never a missing or empty list, and the plan refuses a field of another type. Removing a list, `not_in` or `jurisdiction` from the configuration takes effect. Workers are given by tag, not name. `account_id` changes only together with a new token, and only while no access policy or dynamic credential uses the credential. Needs hush-am chart 0.34.2 or later; see the [resource documentation](docs/resources/cloudflare_access_credential.md).
* **Cross App Access**: `id_jag` on `hush_mcp_application` (and its data source) has the gateway connect users signed in with Okta to the app with an ID-JAG, with no sign-in to the app; users it fails for connect as usual. Off by default; applications with the same `name` share it, so left unset it follows theirs. `hush_mcp_catalog_entry` returns `id_jag` for servers known to take Okta ID-JAGs. Needs a Hush release with Cross App Access.
* **Skills**: `hush_skill` manages a skill from a local folder or `.zip` (`source`) holding its `SKILL.md`. A folder is zipped with sorted paths and fixed timestamps, so only a change to its files uploads a new version; content uploaded elsewhere is replaced on the next apply. `enabled`, `deployment_ids`, `assignment` and `assign_all` say where and to whom it is delivered. `publish = true` keeps the latest version published, like an alias that follows it; `publish_version` keeps the version it names published, like an alias pinned to it, so a new version can be uploaded and its scan checked before `publish_version` moves to it. Neither waits for the security scan or an approved review, and either publishes again after another version is published elsewhere. With neither, versions are only uploaded. `name`, `description`, `version`, `published_version`, `fingerprint` and the scan's `risk`, `status` and `scan_state` are read back. Imported by id, after which `source` is set from the configuration without an upload while it holds the skill's latest version.
* **Tags**: a `tags` map on `hush_access_policy` and every `hush_*_access_credential` (and their data sources), such as `{ owner = "payments", pci = "" }`, which hush-exporter can turn into metric labels. At most 20 tags; keys are 1-63 characters of letters, digits and `_ . -`, starting with a letter, and values at most 63 characters, checked at plan time. An empty value makes a key-only tag. Removing `tags` from a configuration clears them. Needs a Hush release with tags on access policies and credentials.

### Removed

* **Breaking: `hush_cloudflare_r2_access_credential` and `hush_cloudflare_r2_access_privilege` are removed**, with their data sources, as the Hush API no longer serves the `cloudflare_r2` type. The Hush `cloudflare` type covers R2: use `hush_cloudflare_access_credential` and a `hush_cloudflare_access_privilege` with an `r2_buckets` grant. Remove them from a configuration, and from its state with `terraform state rm`.

### Fixed

* **Rate limits without a target**: a `rate_limit` with `target_type = "group"` or `"tool"` and no `target`, on `hush_mcp_application` or `hush_api_application`, is refused at plan time. Before, the apply failed, and an application created in that apply was left tainted and replaced on the next one.

## [1.43.0] - 2026-12-03

### Added

* **Vertex AI agent credentials**: a `gcp_agent_engine` block binds a Vertex AI Agent Engine agent deployed with Agent Identity: `project_number`, an optional `organization_id` (left out for a project without an organization), and `location` and `engine_id` for one agent; without `engine_id` (and `location`), with `subject_match = "prefix"`, every agent in the location (or project). Tokens are accepted for up to 24 hours. Needs a Hush release with the `gcp_agent_engine` credential type.
* **GCP service agent credentials**: a `gcp_service_account` block on `hush_service_agent` (and its data source) binds a GCP service account signing in with its Google-signed ID token: `service_account_id` (its unique ID) and an optional `service_account_email` that the token's `email` must match. Tokens are accepted for up to an hour. Needs a Hush release with the `gcp_service_account` credential type.
* **SPIFFE service agent credentials**: a `spiffe` block on `hush_service_agent` (and its data source) binds a SPIFFE ID signing in with a JWT-SVID from an issuer with public OIDC discovery (SPIRE with `jwt_issuer` set, Teleport Workload ID, Vertex AI Agent Engine with Agent Identity): `issuer`, `trust_domain` and `path`. With `subject_match = "prefix"`, a path ending in `/` admits every ID under it, and no path the whole trust domain. Tokens are accepted for up to 24 hours. Needs a Hush release with the `spiffe` credential type.

## [1.42.0] - 2026-11-26

### Added

* **Service agent hand-offs**: `handed_off_by` on `hush_service_agent` and its data source names the agents that may hand off to the agent, with or without a user, in the `assignment` rule format with agent `id` matches only. Without it, any agent may, as before; `accepts_hand_offs = false` refuses every agent.
* **Trusted ID-JAG issuers**: `id_jag_issuers` in `hush_deployment`'s `agw` block (and its data source) lists issuers besides the gateway's identity provider whose identity assertions sign users in without a browser sign-in, matched by email among the organization's users, such as a Claude organization's issuer for Claude-issued auto-connect. At most 8 https URLs. Like `idp_id`, the configuration owns the list: issuers set elsewhere are removed unless listed.
* **Statsig credentials**: `hush_statsig_access_credential` holds a Statsig Console API key (`api_key` / `api_key_wo`) with the `omni_read_write` and `can_access_keys` scopes; `hush_statsig_access_privilege` picks the key the access manager mints for each policy: `key_type` `server` (the default) or `client`, optionally limited to `environments`, a `target_app_id` and `secondary_target_app_ids`. Removing those widens the key again. Statsig takes up to about five minutes to accept a new key. Creating the credential needs `hush-am` 0.34.1 or later on its deployment; on an older one the apply fails.
* **Cloudflare R2 credentials**: `hush_cloudflare_r2_access_credential` holds a Cloudflare `account_id` and a root account API token (`api_token` / `api_token_wo`) with the `Account API Tokens` `Edit` permission. The access manager issues an R2 token per policy version and delivers its S3 `access_key_id`, `secret_access_key` and `endpoint`. `hush_cloudflare_r2_access_privilege` sets the `permission`, the `buckets` and the `jurisdiction`; an object permission names its `buckets` or sets `all_buckets = true` for every bucket, never by default. `account_id` changes only together with a new token, and only while no access policy or dynamic credential uses the credential. Needs hush-am 0.34.1 or later; see the [resource documentation](https://github.com/hushsecurity/terraform-provider-hush/blob/v1.42.0/docs/resources/cloudflare_r2_access_credential.md).

### Changed

* Build provider binary with the Go 1.26 toolchain (previously Go 1.25)

### Fixed

* **MySQL certificate verification**: `hush_mysql_access_credential` takes `ssl_mode = "verify-ca"` and `"verify-identity"`, the forms the API accepts and `hush_mariadb_access_credential` already takes. It accepted `verify_ca` and `verify_identity` instead, which every apply refused, so Terraform could not select either verify mode for a MySQL credential. The `ssl_mode` descriptions of both resources now say what each mode does. From hush-am's next release, the modes mean what they mean in MySQL: `preferred` falls back to plaintext on a server without TLS, `required` encrypts without verifying the certificate, `verify-ca` checks it against `ssl_ca`, and `verify-identity` also checks the host name. Before that release, `verify-ca` accepts any certificate, so only `required` and `verify-identity` verify it.

## [1.41.0] - 2026-11-19

### Added

* **Access request notifications**: `hush_notification_configuration` creates `new_access_request` configurations, which notify admins when a user blocked in the agent gateway asks for access to an app. `aggregation = "short"`, the default on creation, sends each request as it's made; `day`, `week` or `month` sends a digest of the requests still pending. Removing `aggregation` keeps the current one: set `short` to go back from a digest. `dispatch_filters` narrow them by `deployment` and by `app`, an app instance name or its catalog id.
* **Atlas built-in roles**: `hush_mongodb_atlas_access_privilege` takes `builtin_roles`, granted on the admin database. `clusterMonitor`, the one offered, grants `$indexStats`; it also reads the oplog and every database's profiler, so a credential holding it sees documents and queries from the whole cluster. `grants` is now optional; a privilege needs at least one grant or built-in role. An older hush-am does not grant the built-in roles.
* **AWS integration role prefix**: `role_prefix` on `hush_aws_integration` (and its data source) sets the prefix of the StackSet role's name, which is `<role_prefix><unique_suffix>`. Only with `cf_stackset_arn`; defaults to `hush-security-`. Changing it replaces the integration.

## [1.40.0] - 2026-11-14

### Added

* **Resource servers and resource applications**: `hush_resource_server` declares an API behind your own gateway that agents get Hush tokens for: its `audience`, the `scope`s it supports, the `token_lifetime` and `token_claim`s from the user's profile. `hush_resource_application` says which agents and users get its tokens (`assignment`, `assign_all`), on which deployments, and with which of its `scopes` (empty grants all).
* **Service agents keep acting for a user**: `user_session_lifetime` on `hush_service_agent` (seconds, 300 to 86400) lets the agent keep acting for a user after exchanging their token, past that token's expiry. Unset, it stops when the user's token expires, as before; removing it ends the agent's running sessions.
* **Tool-call rate limits on API applications**: `hush_api_application` takes the `rate_limit` blocks of `hush_mcp_application`, capping how many calls one caller may make to any of the application's tools, to its tools of one class, or to one tool.

## [1.39.0] - 2026-11-12

### Added

* **API apps**: `hush_custom_api_application` describes a REST API (`url`, `spec_url`, `headers`, `auth` as on `hush_custom_mcp_application`) with its tools as `tool` blocks: name, title, description, type, enabled, method, path, `input_schema` (JSON) and `operation_id`. The blocks replace the whole tool list; without any, the tools are left as they are. Detecting the tools from the spec and optimizing them stay in the console: review them there, then import the custom app to copy its tools into the configuration. While applications use it, a tool list with no enabled tool is refused. `hush_api_application` creates an application from it, with the deployments, assignments, `tool_defaults` and `tool_operation` of an MCP application; rate limits are MCP-only. The `hush_custom_api_application` data source reads one with its tools.
* **`systemd` deployments**: `hush_deployment` accepts `kind = "systemd"`, the kind of a Linux VM the sensor or the connector is installed on with Hush's install script. Such deployments, created in the console or the API so far, can now be declared, or imported with `terraform import`, and the `hush_deployment` data source reads them as before. Like every kind, it is fixed at creation. A systemd deployment does not take an `agw` block yet; the plan refuses one, as on `ecs` and `serverless`.
* **GitHub App credentials**: `hush_github_app_access_credential` holds a GitHub App's `client_id`, `installation_id` and private key (`private_key` / `private_key_wo`); `hush_github_app_access_privilege` narrows the installation tokens to `repositories` and `permissions`. `hush_access_policy` takes a `github_app_delivery_config` block, the only delivery the credential supports: the access manager mints the tokens and keeps them fresh in the pod, and `git_credential_helper` (default `true`) configures git to use them. Creating the credential needs `hush-am` 0.34.0 or later on its deployment; on an older one the apply fails.
* **Redis access credentials**: new `redis_cloud` engine for `hush_redis_access_credential`, which provisions ACL users for a Redis Cloud database via the Redis Cloud API. Set `engine = "redis_cloud"` with `host` and `port` (plus the optional `database`, which must be 0, `tls` and `tls_ca`), `redis_cloud_subscription_id`, `database_id`, `api_key`, and `api_secret_key` (or the write-only `api_secret_key_wo`/`api_secret_key_wo_version`). `password`, `username`, and the other engines' fields must not be set. Changing `api_key` requires a new secret key, which is checked at plan time. Needs hush-am 0.33.2 or later; see the [resource documentation](docs/resources/redis_access_credential.md#redis-cloud-requirements).

### Changed

* **Docs**: `hush_agw_consent_methods` now documents `mcp_elicitation`, where the user answers the consent prompt in the chat through the MCP client's elicitation support. The provider has accepted it since 1.26.0; it was left undocumented until the gateway supported it. A client without elicitation support is offered the other methods.
* **Docs**: the `hush_plaintext_access_credential` and `hush_kv_access_credential` pages no longer name environment variables as the way to deliver them. An access policy also delivers them as files in a volume or through the SDK; the `hush_access_policy` examples show a plaintext credential delivered as a file.

## [1.38.0] - 2026-11-04

### Added

* **User tokens from the identity provider on `hush_service_agent`**: a `user_tokens` block with `audiences` and/or `clients` lets an agent acting for users exchange the user's token from the gateway's identity provider (for example one an AgentCore JWT authorizer already checked), not only a Hush user token. Removing the block clears it.
* **Which users a service agent may act for**: `hush_service_agent` takes `assignment` rules on user properties, like `hush_mcp_application`. Without any rule the agent may act for every user.
* **Pinot**: `hush_pinot_access_credential` and `hush_pinot_access_privilege`, with matching data sources.

## [1.37.0] - 2026-10-30

### Added

* **Auth on catalog MCP applications**: `hush_mcp_application` takes an `auth` block for an entry that accepts a fixed credential (see the entry's new `auth_types`): `bearer`, `basic`, `header`, or `client_credentials` with `client_id` and the secret in `secret` / `secret_wo`. For `client_credentials` the entry sets the token URL from `url_label`. An entry with `auth_required`, such as CrowdStrike Falcon, needs the block. A new secret or client id is sent in place; removing the block replaces the application.
* **`hush_mcp_catalog_entry`**: `auth_types` and `auth_required`.

### Fixed

* **`url_label` on hosted entries with several regions**: it was refused at plan time; a hosted entry's `urls` now lists its labels, with an empty `url`.

## [1.36.0] - 2026-10-28

### Deprecated

* **Text webhook payloads**: `payload_format = "text"` on a `webhook_config` is deprecated, and setting it warns at plan time: it sends one summary per cycle listing a capped number of issues and the rest are never delivered, while `json` sends one event per issue.

### Changed

* **`payload_format` default**: unset, a new webhook endpoint gets `json`. An existing endpoint keeps its format, so there is no plan diff.

## [1.35.0] - 2026-10-26

### Added

* **MCP application alias**: `hush_mcp_application` takes an optional `alias` (fixed at creation). It suffixes the application's `name` (e.g. `coralogix-us1-acme`), making it its own connection with its own sign-in, for another account of the same server. Applications without it, or with the same one, share a connection as before. The data source shows it too.

## [1.34.0] - 2026-10-26

### Added

* **Coralogix notification channels**: `hush_notification_channel` takes a `coralogix_config` block, with `region`, `application` (default `hush`) and a Send-Your-Data `api_key` / `api_key_wo`. Alerts and the agent gateway activity stream are sent to the region as logs; the key is validated when it is saved and never returned.
* **Client credentials on custom MCP apps**: the `auth` block of `hush_custom_mcp_application` takes `type = "client_credentials"`, with `client_id`, `token_url`, optional `scopes` and `auth_method` (`basic`, the default, or `post`), and the client secret in `secret` / `secret_wo`. The gateway exchanges the client for access tokens and refreshes them itself, for servers that hand out a client id and secret rather than a fixed key. The data source shows the new attributes too.

## [1.33.1] - 2026-10-26

### Fixed

* **MCP applications on Hush's Entra app**: an `m365` or `azuredevops` application with no `client_id` uses Hush's Entra app. The next plan no longer shows that `client_id` changing to null, so an apply no longer strips the application's credentials.

## [1.33.0] - 2026-10-20

### Added

* **MongoDB grants on all databases**: each `grants` block of `hush_mongodb_access_privilege` takes an optional `all_databases` (default `false`). With it the grant applies to every database instead of the access credential's `db_name`, so one grant can reach the same collection in every tenant's database. Such a privilege works only with an access credential whose `auth_source` is `admin`; `terraform apply` fails on any change that would put it under one access policy with a credential whose `auth_source` is something else. The data source shows the attribute too.

## [1.32.0] - 2026-10-19

### Added

* **Service agents: description**: `hush_service_agent` takes an optional `description` (up to 200 characters), also shown by the data source.

## [1.31.0] - 2026-10-18

### Added

* **Tool-call rate limits on MCP applications**: `hush_mcp_application` takes `rate_limit` blocks, each capping how many calls one caller (a user, or a service agent) may make through the gateway -- to any of the application's tools (`target_type = "app"`), to its tools of one class (`"group"`, with `target` 'read', 'write' or 'destructive'), or to one tool (`"tool"`, with the tool's name). `max_calls` calls are allowed at once and come back one by one over `window` seconds (60 to 86400). `mode` is `block` (the default), refusing calls past the limit, or `warn`, letting them through and flagging them in the activity log.

  One block per target, checked at plan time, as are the target's fit to its type and, on create, the tool's name. Like `tool_operation`, the blocks are authoritative: a limit set elsewhere, such as in the console, is removed on the next apply. The data source shows the limits too.

## [1.30.0] - 2026-10-16

### Added

* **Azure Key Vault secret stores**: `hush_secret_store` takes an `az_key_vault` block, storing each credential as one secret in an Azure Key Vault.

  The block needs `vault_url` and an `auth` block. `cloud` selects the Azure cloud -- `public`, `china` or `usgov` -- and picks the Entra ID authority as well as the data-plane audience. It must match the host -- `.vault.azure.net`, `.vault.azure.cn` and `.vault.usgovcloudapi.net` respectively. That, and `vault_url` being `https` and naming a vault and nothing else, are refused at plan time.

  `auth.method` is `default`, the access manager's own identity (on AKS, workload identity, which needs no secret configured anywhere), or `client_secret`, a service principal. `tenant_id` and `client_id` belong to `client_secret` alone, which needs both; `default` refuses both, because the access manager's own identity already carries them. The plan fails, as the API would: a store's config cannot be edited after it is created, so the pair is refused before anything exists rather than after. A user-assigned identity is named by `accessManager.workloadIdentity.azure.clientId` in the deployment's hush-am chart values. The secret for `client_secret` is the deployment's and no field here names it: set `secretStore.azKeyVault.auth.clientSecretRef`, or `auth.clientSecret`, in those same values.

  **The prefix maximum is 32 for this kind**, where every other allows 80: a Key Vault secret name is capped at 127 characters and the rest is taken by what the access manager appends.

  The vault must **not** have purge protection enabled, and the identity needs `get`, `set`, `delete` and `purge` on its secrets. The access manager deletes a secret by purging it so the name can be reused; a vault that forbids purging leaves every deleted name unusable for its retention period.

* **Datadog notification channels**: `hush_notification_channel` takes a `datadog_config` block, with `site` and `api_key` / `api_key_wo`.

* **Creating notification configurations**: without `config_id`, `hush_notification_configuration` creates one from `name` and `trigger` (`new_nhi_security_issue`, `new_ai_agent_security_issue`, `certificate_expiring` or `agw_activity`), with `dispatch_filters`, and deletes it on destroy. `agw_activity` is an activity stream to a Splunk, Elastic, Datadog or json webhook channel.

* **`dispatch_filters`, `status` and `status_message`** on notification configurations, and in the data source.

### Changed

* **Breaking: `webhook_config.method` takes `POST` only**, which is all the API accepts. A configuration with `method = "GET"` no longer plans; drop the line or set `POST`.

* **Breaking: `hush_notification_configuration.id` is computed**, no longer settable on the resource; manage a predefined configuration with `config_id`.

* **Breaking: trigger `new_nhi_at_risk` is `new_nhi_security_issue`**, as the API has named it. A data source looking it up by the old name fails to read.

* **Prefix maximums are checked at plan time** for every kind -- `aws_sm`, `aws_ssm`, `gcp_sm`, `k8s_secrets`, `hc_vault` and `az_key_vault`. The maximum was previously documented as enforced by the API, so an over-long prefix planned cleanly and failed on apply.

### Fixed

* **A predefined notification configuration is configured on create**: `enabled` and `channel_ids` were overwritten by the stored values before they were sent.

## [1.29.0] - 2026-10-14

### Added

* **Service agents: subject prefixes**: `kubernetes`, `aws_iam_role` and `oidc` identities take `subject_match = "prefix"` to admit every workload in a namespace (leave out `service_account`), under an IAM role path (`role_arn` ending in `/`) or under an OIDC subject prefix (e.g. `repo:acme/`). The most specific identity wins.

  ```hcl
  resource "hush_service_agent" "agents_namespace" {
    name = "agents-namespace"

    kubernetes {
      issuer        = "https://oidc.eks.eu-central-1.amazonaws.com/id/..."
      namespace     = "agents"
      subject_match = "prefix"
    }
  }
  ```

## [1.28.0] - 2026-10-08

### Added

* **Service agents**: `hush_service_agent` (resource and data source) manages an AI agent that signs in to Hush with the identity of the workload it runs on, instead of a person's sign-in. It acts as itself or, with `acts_for_users`, for a signed-in user, and exports the `resource` a front end signs users in with for it.

  Its identities are inline blocks, any number of each: `aws_iam_role` (e.g. Bedrock AgentCore), `kubernetes` (a service account), `azure` (a managed identity, an app registration or an Entra agent identity, e.g. Azure AI Foundry) and `oidc` (any issuer), each with optional claim `conditions`. Identities can't be edited in Hush, so a changed block is removed and added again. The data source reads an agent by `id` or `name`.

  `hush_service_agent_client_secret` creates a client secret for a workload with no identity to sign in with. Hush returns it only when it is created, so it is kept in state; an agent can have two, so rotating is adding a second one, moving the workload to it, then removing the first.

  Apps are given to a service agent with a `hush_mcp_application` assignment rule on `agent.id`: assigning an app to all users does not cover service agents.

* **HashiCorp Vault secret stores**: `hush_secret_store` takes an `hc_vault` block, storing each credential as one secret on a Vault KV v2 mount, with the credential's fields as the secret's own fields.

  The block needs the Vault `address` and an `auth` block naming the role. `mount` defaults to `secret`, `ca_cert` is needed only when the server's certificate does not chain to a publicly trusted root, and `vault_namespace` addresses a Vault Enterprise namespace. Prefix punctuation follows a KV v2 path: `_` `.` and `/` besides `-`, with `/` separating segments; nothing is reserved, since the access manager writes under `<mount>/data/<prefix>/`.

  `address` must be `https`, refused at plan time, so that Vault credentials never cross the network in plaintext.

  `auth.method` is one of three:

  | method | what it presents | what the block needs |
  | ------ | ---------------- | -------------------- |
  | `kubernetes` (default) | the access manager's own service-account token, which the cluster's TokenReview api vouches for | `role` |
  | `jwt` | the same token, validated against the cluster's JWKS -- for a Vault that cannot reach the api server | `role` |
  | `token` | a token the deployment already holds | nothing |

  A field belonging to another method is refused at plan time rather than ignored, because a store's config is immutable and cannot be corrected afterwards: `token` takes no `role` and no `mount`.

  With `token`, the `auth` block carries only `method = "token"`: no `role`, no `mount`, and nothing that identifies the token. The token comes from the deployment's own `hush-am` chart values, `secretStore.hcVault.auth.token` or `auth.tokenSecretRef`, which also carry the CA fallback and the audience of the service-account token a `kubernetes` or `jwt` role has to accept. It is one token for the whole deployment, shared by every token-authenticated store in it, and **nothing renews it** -- which is why `kubernetes` is the method a deployment should use.

  The Vault side needs, for `kubernetes` and `jwt`, the role bound to the access manager's service account; and for every method a policy granting `create`, `update`, `read` on `<mount>/data/<prefix>/*` and `read`, `delete` on `<mount>/metadata/<prefix>/*` -- a policy missing the metadata grants leaves a store that reads and writes but can never delete.

  **An `hc_vault` store can only be attached to deployments running `hush-am` 0.28.0 or later**, the chart release that added the kind. The API refuses an older deployment at apply, naming it, rather than letting the store sit in error with a config that cannot be edited.

```hcl
resource "hush_secret_store" "vault" {
  name           = "prod-vault"
  deployment_ids = ["dep-xxxxxxxxxxxxxxxx"]

  hc_vault {
    prefix  = "hush"
    address = "https://vault.example.internal:8200"
    mount   = "secret"

    auth {
      role = "hush-am"
    }
  }
}
```

* **`hush_access_policy.priority`**: decides which policy wins when several deliver the same environment variable, file or cloud identity to a workload: the higher priority wins. It takes a value from 0 to 1000 and defaults to 0, so existing policies behave as before until one is given a priority. The `hush_access_policy` data source exposes it too.

  Removing `priority` from a configuration sets it back to 0. A priority other than 0 needs hush-am 0.29.0 or later on the policy's deployment; on an older one the apply fails.

```hcl
resource "hush_access_policy" "canary" {
  name     = "api-key-canary-policy"
  priority = 10
  # ...
}
```

## [1.27.0] - 2026-10-01

### Added

* **Image pull credentials**: new `hush_image_pull_credentials` data source exposing the container registry credentials for the Hush container images. They are issued per organization rather than per deployment, so the data source takes no arguments.

```hcl
data "hush_image_pull_credentials" "this" {}
```

### Removed

* **`hush_deployment.image_pull_secret`**: removed. The create-deployment API never returned this field, so the attribute always read back as an empty string. Use the new `hush_image_pull_credentials` data source instead.

## [1.26.0] - 2026-09-25

### Added

* **MCP applications on the agent gateway**: a new `hush_mcp_application` resource manages an MCP server made available to agents through the gateways of the deployments in `deployment_ids`. It is created from an entry of Hush's catalog (`app_catalog_id = "github"`) or from a custom app, and covers the fields the console does: `display_name`, `description`, `enabled`, `allowed_agents`, `scopes`, and an OAuth client (`client_id` with `client_secret` or `client_secret_wo`).

  **Who gets it.** `assign_all = true` grants the application to every user. Otherwise `assignment` blocks grant it by rule: an assignment matches when all of its `condition` blocks do, and a condition when any of its `match` blocks does. A match compares a user property (an identity-provider claim such as `email`, or `groups`) or the agent's `id`, with `eq`/`neq` against `value` or `in`/`nin` against `values`. With neither, the application is granted to no one and users can only request it.

  **What the gateway does with each tool.** `tool_defaults` sets the operation -- `allow`, `block` or `user_consent` -- for each tool class (`read`, `write`, `destructive`), and `tool_operation` blocks override it for a single tool. The computed `tools` attribute lists every tool with the operation it resolves to. A class left out of `tool_defaults` keeps what the application has; the API has no way back to the built-in defaults, so removing the block changes nothing. Removing a `tool_operation` block does return that tool to its class default.

  **Entry-specific settings.** The Google Workspace entries (`gcalendar`, `gdocs`, `gdrive`, `gmail`, `gpeople`, `gsheets`, `gslides`) require `google_project_id`, and `quickbooks` requires a `quickbooks { company_id, sandbox }` block. Both are refused on any other entry.

  **Checked at plan time.** On create, the provider reads the catalog entry the application comes from and refuses what the API would refuse at apply: an `app_catalog_id` the catalog does not have, a `url_label` that is not one of the entry's (or none, when the entry has several addresses), and a missing `client_id` on an entry with `manual_registration`. An entry created from a custom app declared in the same configuration cannot be read yet, and is left to the apply.

  **A gateway that is not running yet.** An enabled application with a client secret cannot be placed on a gateway that has not published its encryption key, which it does once it runs -- so a deployment declared in the same configuration always hits this on its first apply. The provider creates the application disabled and enables it in a second call, so the refusal leaves a tainted resource that the next apply replaces, rather than an application Terraform has no id for. Apply again once the gateway is up, or create the application with `enabled = false` and enable it later. The API records the enable even when it refuses it, so if the next plan shows no change while the gateway is still not serving the application, set `enabled = false`, apply, and set it back.

  `url_label` is not returned by the API. On import it is recovered, lowercased, from the application's name, and compared without regard to case, so a configuration naming `"EU"` does not plan a replacement. The client secret is never returned, so after an import the next apply sends it again.

* **Custom MCP servers**: a new `hush_custom_mcp_application` resource describes an MCP server that is not in the catalog -- its addresses (`url` blocks, labelled when there are several), `scopes`, `tool` blocks, extra `headers`, an OAuth client, and a fixed `auth` credential (`bearer`, `basic` or `header`, with `secret` or `secret_wo`). Applications are created from it with `app_catalog_id = hush_custom_mcp_application.<name>.app_catalog_id`, and edits to it carry over to them. It cannot be destroyed while an application still uses it.

  `tool` is optional and computed: the gateway can detect a server's tools and write them to the custom app, and a configuration that declares none leaves them alone. Header names the gateway owns, an unlabelled address among several, and `bearer` or `basic` auth next to `client_id` (both use the Authorization header) are refused at plan time.

* **Gateway consent methods**: a new `hush_agw_consent_methods` resource sets how a deployment's gateway asks a user for consent when a tool's operation is `user_consent`: `oidc_callback` (a browser sign-in with the organization's identity provider) or `push_slack` (a Slack direct message). Declare it once per deployment. The API cannot clear the setting, so destroying the resource only stops Terraform managing it, and the gateway keeps the methods last applied.

* **Data sources for the new resources**: `hush_mcp_application` (by `id` or `display_name`), `hush_custom_mcp_application` (by `name`) and `hush_agw_consent_methods` (by `deployment_id`, with each method's description) report what the resources manage, including objects set up in the console. Secrets are never returned by the API, so the data sources have no attribute for them; `auth` on a custom app shows the credential's type, user name or header name only.

* **MCP catalog lookups**: a new `hush_mcp_catalog_entry` data source reads an entry of Hush's catalog: its addresses and their labels, whether Hush hosts it, whether it needs a manually registered OAuth app, its default scopes and its tools. Use it to pick a `url_label` or to check tool names in a precondition before applying.

## [1.25.0] - 2026-09-20

### Fixed

* **The published examples are type-checked now, and the ones that were wrong are corrected.** `tfplugindocs` embeds every `examples/resources/<name>/resource.tf` verbatim into `docs/resources/*.md`, which is what the Terraform registry serves, so a broken example is a broken snippet handed to whoever copies it. Twenty-one of them did not type-check.

  Most were the same omission: a write-only argument set without its version companion. `<field>_wo` and `<field>_wo_version` are `RequiredWith` each other -- the version is how a rotated value is re-sent -- and sixteen examples set the first without the second, so the resource refused to plan. Those now pair them, as the examples that were already right did. Every example's version is now the string `"1"`; the argument is a string in the schema, and a bare `1` next to a schema table that says String misleads the reader.

  Five were wrong in their own way. `hush_azure_app_access_privilege` and `hush_gcp_sa_access_privilege` both passed a top-level `roles` argument that has never existed: roles live inside the `app_config` / `sa_config` block that describes the app registration or service account to provision, and `hush_gcp_sa_access_privilege` was additionally missing the required `project_id`. Both examples are rewritten against the real schema, and each now also shows the other form of the block's `ExactlyOneOf` pair -- binding the privilege to an app or service account managed outside Hush, by `app_id` or `sa_email`. `hush_notification_configuration` set `id` where `config_id` is the required argument naming the predefined configuration to manage. `hush_apigee_access_credential` read its key with `file("service-account.json")`, a file that is not in the repository, so it now reads a variable like every other credential example. `hush_openai_access_credential` had `project_id = "proj-abc123"` against a validator that requires the `proj_` prefix.

  `hush_postgres_access_privilege` was wrong three times over in one block: `object_type = "table"` against a case-sensitive enum, `all_in_schema = "public"` against a boolean, and no `object_names`, which the API requires although the provider marks it optional. The first two failed at plan, the third at apply. It now reads `object_type = "TABLE"`, `object_names = ["public"]`, `all_in_schema = true`.

  The `hush_access_policy` examples templated a PostgreSQL connection string with `$${db}`; the credential's field is `db_name`, so the API rejected the template at apply while the plan looked clean. The MySQL, MariaDB and MongoDB templates in the same file were already right.

* **`make lint-examples` was checking nothing.** It runs `terraform fmt -check` over `examples/`, and `terraform fmt` does not recurse unless asked; since every example sits at `examples/resources/<name>/resource.tf` and nothing sits directly in `examples/`, the check inspected zero files and passed. It is recursive now, which brought twelve unformatted files with it.

  Formatting was only ever half of it, though, so there is also a `make validate-examples`, wired into `make lint` and therefore into CI. It builds the provider, points a `dev_overrides` configuration at the binary, and runs `terraform validate` over the examples. They reference each other -- most credentials point at `hush_deployment.example.id` -- so they are assembled into one module rather than validated a directory at a time. `examples/provider/provider.tf` is covered too, since `docs/index.md` embeds it the same way.

  It runs offline. `terraform init` is never called, so `make lint` costs nothing beyond a build and cannot be broken by a third-party release. The price is that the two examples reaching outside the hush provider -- the AWS and GCP integrations, which call an external onboard module -- are not validated at all. The run prints them every time rather than hiding the gap, and their module sources, version constraints and output names remain checked by nothing. Initialising instead would fetch some 700 MB of third-party providers on every lint and break the target behind a firewall. `make lint` also stays read-only: `validate-examples` depends on a build target that skips `go mod tidy`, so linting no longer rewrites `go.mod`.

  Two further things it cannot see, both inherent to `terraform validate`. It checks schemas only, so cross-field rules the API enforces still surface at apply and need acceptance tests -- as does an argument the provider marks optional and the API requires, which is why the `object_names` case above escaped it. And a value taken from a variable is unknown at validate time, which makes the SDK skip that argument's format check: `project_id = "proj_abc"` is verified, `project_id = var.foo` is not. Examples should prefer literals for anything that is not a secret.

### Changed

* **Per-kind secret store prefixes**: `prefix` was validated as 1-10 lowercase alphanumerics starting with a letter, the same rule whichever backend the store used. It is now validated against the rules of the backend its block names, so a prefix can be much longer and can carry the punctuation that backend accepts.

  | block | punctuation allowed besides `-` |
  | ----- | ------------------------------- |
  | `aws_sm` | `_` `.` `+` `=` `@` `/` |
  | `aws_ssm` | `_` `.` `/` |
  | `gcp_sm` | `_` |
  | `k8s_secrets` | `.` |

  Punctuation separates segments and may not lead or trail, so `acme/prod/secrets` is accepted while `/acme` and `acme/` are not, and the separator may not repeat, so `acme//prod` is refused. Other punctuation may sit next to itself -- `acme__prod` is accepted wherever the block's charset allows `_` -- except `.`, which may not repeat for any kind: `acme..prod` is an empty label in a DNS subdomain, and no backend here has a use for it. A leading digit is now allowed -- the old rule required a letter, which no backend here imposes, `k8s_secrets` included: a Secret name is an RFC 1123 DNS subdomain, and those permit a leading digit, while the letter-first rule is the older RFC 1035 label syntax that Kubernetes applies to Service names. The maximum is 80 characters for every kind, and the provider does not check it: the API enforces it, and a copy here would refuse prefixes the API accepts were that figure ever raised.

  **An extended prefix needs hush-am 0.27.0 or newer.** Anything outside the old `^[a-z][a-z0-9]{0,9}$` rule -- a delimiter, an underscore, a dot, a leading digit, more than ten characters -- is refused by the API while any deployment attached to the store reports an older access manager: `Deployments report no access-manager version or one below the extended-prefix minimum 0.27.0`. The provider cannot check this, having no view of a deployment's version, so the refusal arrives at apply time after a clean plan. A store with no deployments attached is unaffected, and so is a prefix that still fits the old rule.

  **One previously valid value is now refused.** For `aws_ssm`, a prefix beginning `aws` or `ssm` (case-insensitively) fails at plan time, because Parameter Store reserves those and the prefix is the first path element of every parameter name. Such a store never worked -- every write to it failed -- so this turns a runtime failure into a plan error. A store like that already in state can no longer be planned against: remove the resource block, or `terraform state rm` it -- editing the prefix is not a way out, since the edit has to pass the same validation. `aws_ssm` prefixes are also capped at nine `/`-separated segments, which no existing configuration can hit, since `/` was not previously allowed at all.

```hcl
resource "hush_secret_store" "example" {
  name = "acme-prod"

  aws_ssm {
    region = "eu-west-1"
    prefix = "acme/prod/secrets"
  }
}
```

---

## [1.24.0] - 2026-09-15

### Added

* **MCP gateway on a deployment**: a new `agw` block on `hush_deployment` configures the deployment's agent gateway, in either of the two forms Hush offers. What the block describes follows `kind`, and the pairing is checked at plan time. `agw.gateway_url` is computed in both forms and is the address agents connect to. The `hush_deployment` data source exposes the block too.

  **A gateway Hush runs** (`kind = "hosted"`, new to the provider). The block is required and takes `region`, which places the gateway; `hostname` is not valid, since the address is derived. The accepted values are `iad` (US East, N. Virginia) and `fra` (Europe, Frankfurt). Placement is fixed when the gateway is built; `region` cannot be changed afterwards, and the edit is refused when you plan it rather than answered with a replacement. Replacing the deployment would detach every application bound to the gateway, since applications follow the deployment id. Moving a gateway means removing the resource from the configuration, applying, and declaring it again -- `terraform apply -replace` does not work here, since a replacement keeps the prior state and the plan-time rule refuses it -- and re-attaching the applications afterwards is manual. The deployment's OIDC issuer is set to the cluster the gateway runs in, so `oidc_provider` is not valid on this kind and the resource does not read it back into state; the data source still reports it.

  **A gateway you run yourself** (`kind = "k8s"`). The block is optional and takes `hostname`; `region` is not valid. The hostname must be exactly the `agw.hostname` the `hush-agw` chart is installed with -- nothing reconciles the two, and connecting an application fails while they disagree. A bare lowercase domain name, without a scheme, port or path, is checked at plan time; Hush's own domains are reserved. Add the block when the gateway is installed and remove it when it is decommissioned; a deployment whose sensor stays is otherwise unaffected. The hostname can be changed in place, so a gateway can follow a DNS move without replacing the deployment and the token it authenticates with.

  Either form takes an optional `agw.idp_id`, naming the identity provider the gateway's login flow uses; omit it to fall back to the organization's default. It is the one member of the block an update may change on both kinds. Only an enabled provider is accepted, and it is checked when the deployment is written, which is the only check there is -- a provider disabled afterwards is not reported, and the login flow quietly falls back to the default.

  **Upgrading needs one edit per gateway.** A deployment that already carries a gateway -- set in the console, because Terraform could not set it before this release -- refreshes into state with the block filled in. Add the matching `agw` block to its configuration before the next apply, or the plan proposes to remove the block and the apply takes the gateway off the deployment. This reaches gateways you run yourself only: a hosted deployment could not be in Terraform state before this release, since `kind` did not accept the value.

```hcl
resource "hush_deployment" "gateway" {
  name     = "gateway-deployment"
  env_type = "prod"
  kind     = "k8s"

  agw {
    hostname = "gw.example.com"
  }
}

resource "hush_deployment" "hosted_gateway" {
  name     = "hosted-gateway-deployment"
  env_type = "prod"
  kind     = "hosted"

  agw {
    region = "fra"
  }
}

output "hosted_gateway_url" {
  value = hush_deployment.hosted_gateway.agw[0].gateway_url
}
```

### Fixed

* **Deployment kind**: editing `kind` on an existing `hush_deployment` is refused when you plan it, instead of failing the apply. The kind is fixed at creation and cannot be changed, so the edit could never be applied -- the apply failed, nothing in state moved, and the same failing plan came back on every run until the configuration was put back by hand. The field is not marked for replacement: destroying a deployment reissues its credentials and detaches any application bound to its gateway. Moving a deployment to another kind means removing the resource from the configuration, applying, and declaring it again -- note that `terraform apply -replace` does not work here, since a replacement keeps the prior state and the plan-time rule refuses it. A deployment that records no kind at all, created before the field was mandatory, is refused for the same reason: one cannot be set after the fact.
## [1.23.0] - 2026-09-11

### Added

* **Splunk notification channels.** A `splunk_config` block sends notifications to a Splunk HTTP Event Collector as a first-class channel type, instead of hand-assembling a `webhook_config` whose obvious url HEC rejects.
  * `url` is the HEC host. The API appends `/services/collector` and stores the bare collector; any spelling of the path (`/event`, `/raw`, a trailing slash) is accepted and never plans as a change.
  * `token_wo` with `token_wo_version` keeps the HEC token out of Terraform state; `token` is the in-state alternative. The API never returns it, so a refresh keeps what the configuration holds.
  * `index` chooses the index; unset means the token's default. `sourcetype` defaults to `hush:notification`. Both are sent explicitly, null included, so removing one clears it.
  * `onprem_deployment_id` and `tls_verify` work as they do for a webhook: the bridge for a collector on a private network, and certificate validation that only a bridge-bound destination may turn off.
  * The destination is proven against HEC when the token is saved, and refused with HEC's own reason. `verified` is always true; there is no verification to wait for.
  * The `hush_notification_channel` data source exposes `splunk_config` without the token.
* **Elasticsearch notification channels.** An `elastic_config` block sends notifications to an Elasticsearch index or data stream as a first-class channel type.
  * `url` is the cluster. The API builds `<cluster>/<index>/_bulk` from it and the index; a pasted bulk url is accepted and never plans as a change.
  * `api_key_wo` with `api_key_wo_version` keeps the api key out of Terraform state; `api_key` is the in-state alternative. The API never returns it.
  * `index` defaults to `hush-notifications`. An api key is usually scoped to one index, so the API checks a changed index against the cluster with the stored key and refuses one the key cannot write.
  * `onprem_deployment_id` and `tls_verify` work as they do for a webhook.
  * The `hush_notification_channel` data source exposes `elastic_config` without the key.

## [1.22.3] - 2026-09-09

### Added

* **Webhook notification channels: the options herald already accepted.** `webhook_config` could only set `url` and `method`, so four API fields were unreachable from Terraform.
  * `onprem_deployment_id` delivers the webhook through that deployment's access bridge instead of over the internet, which also relaxes the url rules -- http or https, any port, an internal hostname. The provider repeats the binding on every write, because the API inherits it by matching on the url and a changed url has nothing to inherit.
  * `payload_format` chooses between the human-readable `text` blob and the `json` envelope a SIEM or SOAR can field-extract. Defaults to `text`, matching the API and the stored value, so existing configurations are unaffected.
  * `tls_verify` opts out of certificate validation for an internal endpoint served from a private CA. The API only accepts it on a bridge-bound endpoint.
  * Removing `onprem_deployment_id` or the whole `auth` block clears them, rather than leaving what is stored in place: an omitted field means "not asked about" to the API, so both are now sent explicitly.
  * An `auth` block carries the credential the endpoint requires -- `bearer`, `basic` or a named `header`. Splunk HEC answers 401 without one. Use `credential_wo` with `credential_wo_version` to keep the secret out of Terraform state; `credential` is the in-state alternative. The API never returns a credential, so a refresh keeps what the configuration holds instead of showing a spurious diff.
  * The `hush_notification_channel` data source exposes all four, with `auth` reduced to the shape of the credential -- `type`, and `username` or `name` -- since the credential itself is never returned.

## [1.22.2] - 2026-09-08

### Fixed

* **GCP integrations**: destroying a `hush_gcp_integration` works again. The provider deleted through a GCP-specific `DELETE /integrations/{id}/gcp` route that the API no longer serves, so `terraform destroy` (and any replacement of the resource) failed against a current backend. It now calls the common `DELETE /integrations/{id}` endpoint that every other integration resource already used.

## [1.22.1] - 2026-08-30

### Fixed

* **Redis access credentials, `azure_managed_redis` on the default Azure credentials**: changing `tenant_id` no longer fails at plan time. The rebind rule -- a stored secret is issued for one app in one tenant, so re-pointing either half needs a fresh one -- was applied even to a credential that stores no `client_id`/`client_secret` pair and therefore has no secret to keep fresh. The plan error told you to adopt a pair or recreate the credential; the API accepts the move with `tenant_id` alone. Credentials that do store a pair are unchanged: re-pointing `client_id` or `tenant_id` still requires a new `client_secret` (or a bumped `client_secret_wo_version`).

## [1.22.0] - 2026-08-07

### Added

* **Multiple deployment OIDC providers**: `oidc_provider` on `hush_deployment` may now be repeated, up to eight times, so a deployment can trust more than one issuer. Each issuer may appear once.

  Existing configurations need no change. Note that the blocks are stored in the API's `oidc_providers` field: the provider writes that field and clears the singular `oidc_provider` in the same request. A deployment created by this release is stored that way from the start; one that predates it moves the first time its blocks change. Both fields are read, so a deployment written before this release still reads back correctly.

  **Downgrading is one way.** Once a deployment is stored in `oidc_providers`, provider 1.21.0 and earlier read no issuers from it, show a permanent diff proposing to add `oidc_provider`, and fail with `422 set oidc_provider or oidc_providers, not both` on apply. Pin or roll forward together -- a teammate or a CI job left on the older provider cannot manage such a deployment.

```hcl
resource "hush_deployment" "multi_oidc" {
  name     = "multi-oidc-deployment"
  env_type = "dev"
  kind     = "k8s"

  oidc_provider {
    issuer           = "https://oidc.eks.eu-central-1.amazonaws.com/id/AAAA1111BBBB2222CCCC3333DDDD4444"
    audience         = "https://kubernetes.default.svc"
    allowed_subjects = ["system:serviceaccount:hush-security:*"]
  }

  oidc_provider {
    issuer           = "https://oidc.eks.eu-central-1.amazonaws.com/id/EEEE5555FFFF6666AAAA7777BBBB8888"
    audience         = "https://kubernetes.default.svc"
    allowed_subjects = ["system:serviceaccount:hush-security:*"]
  }
}
```

## [1.21.0] - 2026-08-04

### Added

* **Redis access credentials**: new `azure_managed_redis` engine for `hush_redis_access_credential`, alongside `redis`, `elasticache`, and `aiven`. Provisions per-credential Entra ID service principals for an Azure Managed Redis cluster via the Azure APIs. Set `engine = "azure_managed_redis"` with `tenant_id`, `subscription_id`, `resource_group`, and `cluster_name`. Hush resolves the host/port from ARM, so the connection fields (`host`, `port`, `username`, `password`, `database`, `tls`, `tls_ca`), the AWS/ElastiCache fields, and the Aiven fields must not be set. `client_id` with `client_secret` (or the write-only `client_secret_wo`/`client_secret_wo_version`) selects the Azure application Hush authenticates as; omit both to fall back to the access-manager's default Azure credentials (managed identity / workload identity). Re-pointing `client_id` or `tenant_id` requires a fresh secret, which is checked at plan time.

```hcl
resource "hush_redis_access_credential" "azure_managed_redis_example" {
  name                     = "prod-azure-managed-redis"
  deployment_ids           = ["dep-xxxxxxxxxxxxxxxx"]
  engine                   = "azure_managed_redis"
  tenant_id                = "00000000-0000-0000-0000-000000000000"
  subscription_id          = "11111111-1111-1111-1111-111111111111"
  resource_group           = "my-resource-group"
  cluster_name             = "my-redis-cluster"
  client_id                = "22222222-2222-2222-2222-222222222222"
  client_secret_wo         = var.azure_client_secret
  client_secret_wo_version = "1"
}
```

The engine requires an access-manager at v0.18.0 or later on the target deployment, and Azure-side setup on the identity it authenticates as: the `Application.ReadWrite.OwnedBy` Microsoft Graph permission, five `Microsoft.Cache/redisEnterprise` ARM actions on the cluster, egress to the Entra/Graph/ARM endpoints, and a subscription that can serve the `2026-05-01-preview` API version. An unsatisfied requirement fails permanently and the credential must be recreated after fixing it. See the [resource documentation](docs/resources/redis_access_credential.md#azure-managed-redis-requirements) for the full list.

### Fixed

* **Redis access credentials**: importing a `hush_redis_access_credential` on the `aiven` engine and applying no longer fails with ``field(s) not valid for engine 'aiven': port``. The read skips the connection fields for that engine, so after `terraform import` they were absent from state and the next plan filled `port` from its schema default and sent it, which the API rejects. Pinning `port` in the configuration did not help either, since the engine forbids it at plan time. Updates now carry only the fields belonging to the credential's own engine.
* **Redis access credentials**: `secret_access_key_wo` is now usable with the `elasticache` engine. Pairing it with `access_key_id` was rejected with ``"access_key_id": all of `access_key_id,secret_access_key` must be specified``, leaving the plain `secret_access_key` (which is stored in state) as the only option. Supplying it without `access_key_id` was not caught until the API rejected the apply. The pair is now validated at plan time and either the plain or the write-only secret satisfies it.

## [1.20.1] - 2026-07-21

### Fixed

* **Plaintext and KV access credentials**: rotating the secret is now an in-place update instead of a destroy-and-recreate. Changing `secret` (or `secret_wo`/`secret_wo_version`) on `hush_plaintext_access_credential`, or `items` on `hush_kv_access_credential`, no longer forces replacement, so the credential keeps its id.
* **Data-source lookups by name**: the `hush_*_integration`, `hush_deployment`, `hush_notification_channel`, and `hush_notification_configuration` data sources now read all pages when resolving by `name` (or `trigger`), returning the complete set of matches instead of only the first page.

## [1.20.0] - 2026-07-19

### Added

* **Secret stores**: new `hush_secret_store` resource and data source. A secret store describes where the access-manager materializes secrets for a set of deployments -- AWS Secrets Manager (`aws_sm`), AWS SSM Parameter Store (`aws_ssm`), GCP Secret Manager (`gcp_sm`), or Kubernetes Secrets (`k8s_secrets`). The backend configuration is immutable, so changing it replaces the store; `name`, `description`, and `deployment_ids` can be updated in place.

```hcl
resource "hush_secret_store" "aws" {
  name           = "prod-aws"
  deployment_ids = ["dep-xxxxxxxxxxxxxxxx"]

  aws_sm {
    prefix     = "hush"
    region     = "eu-west-1"
    kms_key_id = "arn:aws:kms:eu-west-1:123456789012:key/abcd1234-..." # optional
  }
}
```

* **Access credentials**: optional `secret_store_id` argument on every access credential resource, pointing the credential at a `hush_secret_store` where its secret is saved. Changing it re-points the credential to a different store.

```hcl
resource "hush_postgres_access_credential" "example" {
  name           = "my-db"
  deployment_ids = ["dep-xxxxxxxxxxxxxxxx"]
  # ...
  secret_store_id = hush_secret_store.aws.id
}
```

## [1.19.0] - 2026-07-14

### Added

* **Redis access credentials**: new `aiven` engine for `hush_redis_access_credential`, alongside `redis` and `elasticache`. Provisions ephemeral users on an Aiven-managed Valkey service via the Aiven API. Set `engine = "aiven"` with `project`, `service_name`, and an Aiven API token (`token` or the write-only `token_wo`/`token_wo_version`). Hush resolves the host/port from the service, so the connection fields (`host`, `port`, `username`, `database`, `tls`, `tls_ca`) and the AWS/ElastiCache fields must not be set; `cache_engine` is not used (Hush resolves the variant from the live service). `engine` is now immutable (changing it forces replacement), and per-engine field requirements are validated at plan time.

```hcl
resource "hush_redis_access_credential" "aiven_example" {
  name             = "prod-aiven-valkey"
  deployment_ids   = ["dep-xxxxxxxxxxxxxxxx"]
  engine           = "aiven"
  project          = "my-aiven-project"
  service_name     = "my-valkey-service"
  token_wo         = var.aiven_token
  token_wo_version = "1"
}
```

### Fixed

* **Kafka access credentials**: plan-time engine-field validation no longer rejects a required field whose value is unknown at plan time (e.g. `password = random_password.x.result`); such values are validated by the backend at apply.
* **MongoDB Atlas, AWS access key and Azure app access credentials**: plan-time auth-method validation no longer rejects a secret whose value is unknown at plan time (e.g. `client_secret = data.vault_kv_secret_v2.x.data["secret"]`); such values are validated by the backend at apply.

## [1.18.0] - 2026-07-02

### Added

* **RabbitMQ access credentials**: new `auto_rotate_root` argument (Boolean, default `false`). When enabled, Hush periodically rotates the root credential itself (the configured `username`/`password`), not just the ephemeral per-workload users.

```hcl
resource "hush_rabbitmq_access_credential" "example" {
  name             = "prod-rabbitmq"
  deployment_ids   = ["dep-xxxxxxxxxxxxxxxx"]
  host             = "rabbitmq.example.com"
  username         = "admin"
  password_wo      = var.rabbitmq_password
  auto_rotate_root = true
}
```

## [1.17.0] - 2026-06-30

### Changed

* **Access credentials and policies**: `deployment_ids` is now limited to a single deployment. A configuration that lists more than one deployment fails at plan time.

```hcl
resource "hush_postgres_access_credential" "example" {
  name = "my-db"
  # ...

  deployment_ids = ["dep-xxxxxxxxxxxxxxxx"] # exactly one deployment
}
```

## [1.16.1] - 2026-06-24

### Changed

* **Docs**: the `hush_deployment` `oidc_provider` example uses a more realistic `allowed_subjects` value (`system:serviceaccount:hush-security:*`)

## [1.16.0] - 2026-06-24

### Added

* **Deployment OIDC**: optional `oidc_provider` block on `hush_deployment` for passwordless token exchange, letting the agent present a signed OIDC token (such as a Kubernetes service account token) instead of the deployment password

```hcl
resource "hush_deployment" "k8s" {
  name = "prod-cluster"
  kind = "k8s"

  oidc_provider {
    issuer           = "https://oidc.eks.us-east-1.amazonaws.com/id/D4E5F6A7B8C9D0E1F2A3B4C5D6E7F8A9"
    audience         = "https://kubernetes.default.svc"
    allowed_subjects = ["system:serviceaccount:hush-security:*"]
  }
}
```

## [1.15.0] - 2026-06-22

### Added

* **Kafka**: `hush_kafka_access_credential` and `hush_kafka_access_privilege` resources and data sources. The credential supports both the `native` (self-managed cluster) and `aiven` (Aiven-managed service) engines. Requires a Hush platform with Kafka support (HUSH-5803).

## [1.14.0] - 2026-06-09

### Added

* **Bitbucket Integration**: `hush_bitbucket_integration` resource and data source
* **Infisical Integration**: `hush_infisical_integration` resource and data source
* **Sonatype Integration**: `hush_sonatype_integration` resource and data source
* **Artifactory Integration**: `hush_artifactory_integration` resource and data source

## [1.13.0] - 2026-06-02

### Added

* **Azure WIF delivery configuration** on `hush_access_policy` for just-in-time credential delivery
* **SDK Delivery**: New delivery mode for `hush_access_policy` that publishes credentials as named items under an SDK secret name, for consumption via the Hush SDK

## [1.12.0] - 2026-06-01

### Added

* **AWS Integration**: `hush_aws_integration` resource and data source

## [1.11.0] - 2026-05-30

### Added

* **Temporal Cloud**: `hush_temporal_cloud_access_credential` and `hush_temporal_cloud_access_privilege` resources and data sources
* **MongoDB Atlas**: `hush_mongodb_atlas_access_credential` and `hush_mongodb_atlas_access_privilege` resources and data sources
* **Azure Workload Identity Federation**: Issue short-lived Azure credentials through WIF, without managing long-lived client secrets
  * `hush_azure_wif_access_credential` resource and data source
* **GCP Integration**: `hush_gcp_integration` resource and data source

### Changed

* **On-prem integrations**: Remove `onprem_deployment_id` from `hush_confluence_integration`, `hush_jira_integration`, and `hush_gitlab_integration`, and drop unused computed fields

### Fixed

* **Write-only secrets across all credential resources and integrations**: Fix Create silently sending an empty secret, and rotation via `_wo_version` overwriting the stored secret with an empty value. All `*_wo` attributes are now read from raw config via a shared helper.
* **`deployment_ids` on credential resources**: Changes after creation now error at plan time for credential types whose API does not support updating `deployment_ids` (every type except `aws_wif`, `azure_wif`, `gcp_wif`). Previously such changes were either silently no-op'd or rejected by the API mid-apply.

## [1.10.0] - 2026-05-25

### Added

* **Jira Integration**: `hush_jira_integration` resource and data source
* **Confluence Integration**: `hush_confluence_integration` resource and data source

### Changed

* **On-prem deployments**: Wait for the access bridge to become available before completing apply, so policies that depend on on-prem deployments do not race the bridge setup

## [1.9.0] - 2026-05-24

### Added

* **GitLab Integration**: `hush_gitlab_integration` resource and data source
* **`hush_aws_access_key_access_credential`**: Add `permission_boundary` attribute to control whether the issued IAM access key is subject to a permission boundary

## [1.8.0] - 2026-05-04

### Added

* **Sendgrid**: `hush_sendgrid_access_credential` and `hush_sendgrid_access_privilege` resources and data sources
* **Salesforce**: `hush_salesforce_access_credential` and `hush_salesforce_access_privilege` resources and data sources
* **Datadog**: `hush_datadog_access_credential` and `hush_datadog_access_privilege` resources and data sources
* **`hush_redis_access_credential`**: Support AWS ElastiCache via new attributes `engine`, `cache_engine`, `region`, `user_group_id`, `access_key_id`, `secret_access_key`

### Changed

* Bump `terraform-plugin-sdk/v2` (provider built against the newer SDK)

### Fixed

* **`hush_twilio_access_credential`, `hush_gitlab_access_credential`**: Allow changing `deployment_ids` without forcing resource replacement

## [1.7.0] - 2026-04-13

### Added

* **GCP Workload Identity Federation**: Issue short-lived GCP credentials through WIF, without managing long-lived service account keys
  * `hush_gcp_wif_access_credential` resource and data source
  * GCP WIF delivery configuration on `hush_access_policy` for just-in-time credential delivery
* **GitLab**: `hush_gitlab_access_credential` and `hush_gitlab_access_privilege` resources and data sources

## [1.6.0] - 2026-04-10

### Added

* **AWS Workload Identity Federation**: Issue short-lived AWS credentials through WIF, without managing long-lived IAM access keys
  * `hush_aws_wif_access_credential` resource and data source
  * AWS WIF delivery configuration on `hush_access_policy` for just-in-time credential delivery

## [1.5.0] - 2026-04-10

### Added

* **Volume Delivery**: New delivery mode for `hush_access_policy` that writes credentials to a mounted volume instead of environment variables, enabling file-based consumption of secrets

## [1.4.0] - 2026-04-09

### Added

* **Snowflake**: `hush_snowflake_access_credential` and `hush_snowflake_access_privilege` resources and data sources

### Changed

* Build provider binary with the Go 1.25 toolchain (previously Go 1.24)

## [1.3.4] - 2026-03-18

### Added

* **Twilio**: `hush_twilio_access_credential` and `hush_twilio_access_privilege` resources and data sources
* **AWS Access Keys**: `hush_aws_access_key_access_credential` and `hush_aws_access_key_access_privilege` resources and data sources
* **Azure App**: `hush_azure_app_access_credential` and `hush_azure_app_access_privilege` resources and data sources
* **GCP Service Account**: `hush_gcp_sa_access_credential` and `hush_gcp_sa_access_privilege` resources and data sources
* **RabbitMQ**: `hush_rabbitmq_access_credential` and `hush_rabbitmq_access_privilege` resources and data sources

## [1.3.3] - 2026-03-14

### Added

* **Elasticsearch**: `hush_elasticsearch_access_credential` and `hush_elasticsearch_access_privilege` resources and data sources
* **Apigee**: `hush_apigee_access_credential` and `hush_apigee_access_privilege` resources and data sources
* **Bedrock**: `hush_bedrock_access_credential` resource and data source
* **Redis**: `hush_redis_access_credential` and `hush_redis_access_privilege` resources and data sources
* **Grok**: `hush_grok_access_credential` and `hush_grok_access_privilege` resources and data sources

### Fixed

* **Dynamic access credentials**: Stop sending `deployment_ids` on update to match API behavior (the field is not updatable server-side)
* **Resource `hush_access_policy`**: Persist resource ID to state when creation fails partway through, so the next apply can recover instead of orphaning the resource
* `HUSH_REALM` environment variable handling

## [1.3.2] - 2026-02-18

### Changed

* Update provider documentation to reflect the flattened `env_delivery_config` schema introduced in v1.3.1

## [1.3.1] - 2026-02-17

### Changed

* **Resource `hush_access_policy`**: Flatten `env_delivery_config` schema by removing the nested `item` block for a simpler configuration
* List documentation under the standard Terraform Registry "Resources" and "Data Sources" groupings (remove subcategory)

## [1.3.0] - 2026-02-17

### Added

* **Static Credential Providers**: Long-lived credentials assigned to workloads via access policies, for systems that do not support dynamic credential issuance
  * `hush_plaintext_access_credential` resource and data source for managing single secret values
  * `hush_kv_access_credential` resource and data source for managing key-value secret pairs

* **Dynamic Credential Providers**: Short-lived credentials issued on demand and activated exclusively through access policies, enabling just-in-time access with automatic expiration and safe revocation
  * `hush_postgres_access_credential` resource and data source for PostgreSQL
  * `hush_mongodb_access_credential` resource and data source for MongoDB
  * `hush_mysql_access_credential` resource and data source for MySQL
  * `hush_mariadb_access_credential` resource and data source for MariaDB
  * `hush_openai_access_credential` resource and data source for OpenAI
  * `hush_gemini_access_credential` resource and data source for Google Gemini

* **Access Privileges**: Reusable permission sets that define what actions are granted, decoupled from workloads and credential providers
  * `hush_postgres_access_privilege` resource with column-level and schema-wide grant support
  * `hush_mongodb_access_privilege` resource with database and collection-level grants
  * `hush_mysql_access_privilege` resource with database and table-level grants
  * `hush_openai_access_privilege` resource with role-based and restricted permission support

* **Access Policies**: Define when access is allowed and how it is issued by combining attestation conditions, a credential provider, and a privilege — evaluated automatically at runtime
  * `hush_access_policy` resource for binding credentials, privileges, and deployments
  * Kubernetes attestation criteria support
  * Environment variable delivery configuration with key mapping and template-based delivery

### Changed

* Rename delivery item schema field `value` to `name` to match API
* Mark `api_key_secret` provider attribute as sensitive
* Remove `created_at`/`modified_at` from existing service resources

## [1.2.0] - 2025-09-10

### Added

* **Notification Channels**: Support for email, webhook, and Slack notification channels
  * `hush_notification_channel` resource for managing notification delivery channels
  * `hush_notification_channel` data source for importing existing channels
  * Multiple email address support for team notifications

* **Notification Configurations**: Automated security alert management  
  * `hush_notification_configuration` resource for predefined security workflows
  * `hush_notification_configuration` data source with lookup by name, ID, or trigger type
  * Support for "New Secret At Risk" and "Secrets at Risk Digest" configurations

## [1.1.0] - 2025-08-20

### Added

* **Deployment Data Source**: Add support for looking up deployments by `name` in addition to `id`

## [1.0.3] - 2025-08-13

### Changed

* **Error Handling**: Improve error handling throughout the provider for better user experience
  * Centralize error handling with new `APIError` struct providing clear, actionable error messages
  * Simplify error propagation with clean type assertion patterns
  * Improve 404 handling for graceful resource state management

### Removed

* **Logging**: Eliminate tflog imports and verbose error logging in provider layer
  * Streamline operations for cleaner, more reliable execution

## [1.0.2] - 2025-08-11

### Fixed

* **Resource `hush_deployment`**: Fix `kind` field validation to accept lowercase values
  * Accept `k8s`, `ecs`, `serverless` (lowercase) to match API requirements
  * Previously required uppercase values (`K8S`, `ECS`, `SERVERLESS`) which caused API errors
* **Resource `hush_deployment`**: Add validation for `env_type` field
  * Accept only `dev` or `prod` values as required by the API
  * Catch invalid values at plan time to prevent runtime errors

## [1.0.1] - 2025-08-10

### Added

* **Resource `hush_deployment`**: Add support for `kind` field
  * New required `kind` field with validation for values: `K8S`, `ECS`, `SERVERLESS`
  * Supports both create and update operations for deployment kind

## [1.0.0] - 2025-07-27

### Added

* **Initial Release**: First public release of the `hushsecurity/hush` Terraform provider
* **Authentication**: OAuth2 client credentials flow with automatic token refresh and thread-safe implementation
* **Resource `hush_deployment`**: Create, read, update, and delete Hush sensor deployments
  * Supports `name`, `description`, and `env_type` fields
  * Automatically fetches deployment credentials (token and password) after creation
  * Full CRUD operations with proper state management
* **Data Source `hush_deployment`**: Read existing Hush deployments by ID
* **Comprehensive Examples**: Complete example configurations for both resources and data sources
  * Resource examples in `examples/resources/hush_deployment/`
  * Data source examples in `examples/data-sources/hush_deployment/`
  * Each example includes main.tf, variables.tf, terraform.tfvars.example, and README.md
* **Auto-generated Documentation**: Provider documentation generated from schema definitions using tfplugindocs
* **Structured Logging**: Enhanced logging using terraform-plugin-log/tflog for better debugging and troubleshooting
* **Modular Architecture**: Organize provider code into modular structure following Terraform best practices
* **Enhanced HTTP Client**: Proper error handling, token lifecycle management, and response body closure
* **Go 1.24 Support**: Built with latest Go toolchain for optimal performance and security

[1.34.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.33.1...v1.34.0
[1.33.1]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.33.0...v1.33.1
[1.33.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.32.0...v1.33.0
[1.32.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.31.0...v1.32.0
[1.31.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.30.0...v1.31.0
[1.30.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.29.0...v1.30.0
[1.29.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.28.0...v1.29.0
[1.28.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.27.0...v1.28.0
[1.27.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.26.0...v1.27.0
[1.26.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.25.0...v1.26.0
[1.25.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.24.0...v1.25.0
[1.24.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.23.0...v1.24.0
[1.23.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.22.3...v1.23.0
[1.22.3]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.22.2...v1.22.3
[1.22.2]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.22.1...v1.22.2
[1.22.1]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.22.0...v1.22.1
[1.22.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.21.0...v1.22.0
[1.21.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.20.1...v1.21.0
[1.20.1]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.20.0...v1.20.1
[1.20.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.19.0...v1.20.0
[1.19.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.18.0...v1.19.0
[1.18.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.17.0...v1.18.0
[1.17.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.16.1...v1.17.0
[1.16.1]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.16.0...v1.16.1
[1.16.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.15.0...v1.16.0
[1.15.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.14.0...v1.15.0
[1.14.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.13.0...v1.14.0
[1.13.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.12.0...v1.13.0
[1.12.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.11.0...v1.12.0
[1.11.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.10.0...v1.11.0
[1.10.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.9.0...v1.10.0
[1.9.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.8.0...v1.9.0
[1.8.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.7.0...v1.8.0
[1.7.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.4.0...v1.5.0
[1.4.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.3.4...v1.4.0
[1.3.4]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.3.3...v1.3.4
[1.3.3]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.3.2...v1.3.3
[1.3.2]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.3.1...v1.3.2
[1.3.1]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.0.3...v1.1.0
[1.0.3]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/hushsecurity/terraform-provider-hush/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/hushsecurity/terraform-provider-hush/releases/tag/v1.0.0
