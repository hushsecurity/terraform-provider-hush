package provider

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/access_policy"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/agent_authorization_server"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/agw_consent_methods"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/apigee_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/apigee_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/artifactory_integration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/aws_access_key_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/aws_access_key_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/aws_integration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/aws_wif_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/azure_app_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/azure_app_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/azure_wif_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/bedrock_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/bitbucket_integration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/cedar_policy"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/cloudflare_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/cloudflare_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/confluence_integration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/coralogix_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/coralogix_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/custom_mcp_application"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/datadog_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/datadog_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/deployment"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/elasticsearch_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/elasticsearch_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/gcp_integration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/gcp_sa_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/gcp_sa_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/gcp_wif_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/gemini_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/github_app_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/github_app_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/gitlab_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/gitlab_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/gitlab_integration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/grok_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/grok_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/image_pull_credentials"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/infisical_integration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/jira_integration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/kafka_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/kafka_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/kv_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/mariadb_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/mcp_application"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/mcp_catalog_entry"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/mongodb_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/mongodb_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/mongodb_atlas_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/mongodb_atlas_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/mysql_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/mysql_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/notification_channel"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/notification_configuration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/oidc_provider"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/openai_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/openai_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/pinot_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/pinot_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/plaintext_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/postgres_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/postgres_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/rabbitmq_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/rabbitmq_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/redis_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/redis_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/resource_server"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/salesforce_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/salesforce_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/scan_engine"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/secret_store"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/sendgrid_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/sendgrid_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/service_agent"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/service_agent_client_secret"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/skill"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/snowflake_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/snowflake_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/sonatype_integration"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/statsig_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/statsig_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/temporal_cloud_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/temporal_cloud_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/twilio_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/twilio_access_privilege"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/unit_access_credential"
	"github.com/hushsecurity/terraform-provider-hush/internal/provider/unit_access_privilege"
)

const (
	envHushAPIKeyID     = "HUSH_API_KEY_ID"
	envHushAPIKeySecret = "HUSH_API_KEY_SECRET"
	envHushRealm        = "HUSH_REALM"
	envHushDevBaseURL   = "HUSH_DEV_BASE_URL"
)

func New(version string) func() *schema.Provider {
	return func() *schema.Provider {
		p := &schema.Provider{
			Schema: map[string]*schema.Schema{
				"api_key_id": {
					Type:        schema.TypeString,
					Required:    true,
					DefaultFunc: schema.EnvDefaultFunc(envHushAPIKeyID, nil),
				},
				"api_key_secret": {
					Type:        schema.TypeString,
					Required:    true,
					Sensitive:   true,
					DefaultFunc: schema.EnvDefaultFunc(envHushAPIKeySecret, nil),
				},
				"realm": {
					Type:         schema.TypeString,
					Optional:     true,
					DefaultFunc:  schema.EnvDefaultFunc(envHushRealm, "US"),
					Description:  "The Hush realm",
					ValidateFunc: validation.StringInSlice([]string{"US", "EU"}, false),
				},
			},
			ResourcesMap: map[string]*schema.Resource{
				"hush_deployment":                       deployment.Resource(),
				"hush_agw_consent_methods":              agw_consent_methods.Resource(),
				"hush_custom_mcp_application":           custom_mcp_application.Resource(),
				"hush_custom_api_application":           custom_mcp_application.APIResource(),
				"hush_api_application":                  mcp_application.APIResource(),
				"hush_mcp_application":                  mcp_application.Resource(),
				"hush_resource_application":             mcp_application.ResourceApp(),
				"hush_resource_server":                  resource_server.Resource(),
				"hush_lua_scan_engine":                  scan_engine.Lua(),
				"hush_google_dlp_scan_engine":           scan_engine.GoogleDLP(),
				"hush_microsoft_purview_scan_engine":    scan_engine.MicrosoftPurview(),
				"hush_cedar_policy":                     cedar_policy.Resource(),
				"hush_service_agent":                    service_agent.Resource(),
				"hush_service_agent_client_secret":      service_agent_client_secret.Resource(),
				"hush_skill":                            skill.Resource(),
				"hush_notification_channel":             notification_channel.Resource(),
				"hush_notification_configuration":       notification_configuration.Resource(),
				"hush_plaintext_access_credential":      plaintext_access_credential.Resource(),
				"hush_kv_access_credential":             kv_access_credential.Resource(),
				"hush_access_policy":                    access_policy.Resource(),
				"hush_postgres_access_credential":       postgres_access_credential.Resource(),
				"hush_postgres_access_privilege":        postgres_access_privilege.Resource(),
				"hush_mongodb_access_credential":        mongodb_access_credential.Resource(),
				"hush_mongodb_access_privilege":         mongodb_access_privilege.Resource(),
				"hush_mongodb_atlas_access_credential":  mongodb_atlas_access_credential.Resource(),
				"hush_mongodb_atlas_access_privilege":   mongodb_atlas_access_privilege.Resource(),
				"hush_mysql_access_credential":          mysql_access_credential.Resource(),
				"hush_mysql_access_privilege":           mysql_access_privilege.Resource(),
				"hush_openai_access_credential":         openai_access_credential.Resource(),
				"hush_openai_access_privilege":          openai_access_privilege.Resource(),
				"hush_mariadb_access_credential":        mariadb_access_credential.Resource(),
				"hush_gemini_access_credential":         gemini_access_credential.Resource(),
				"hush_grok_access_credential":           grok_access_credential.Resource(),
				"hush_grok_access_privilege":            grok_access_privilege.Resource(),
				"hush_redis_access_credential":          redis_access_credential.Resource(),
				"hush_redis_access_privilege":           redis_access_privilege.Resource(),
				"hush_snowflake_access_credential":      snowflake_access_credential.Resource(),
				"hush_snowflake_access_privilege":       snowflake_access_privilege.Resource(),
				"hush_temporal_cloud_access_credential": temporal_cloud_access_credential.Resource(),
				"hush_temporal_cloud_access_privilege":  temporal_cloud_access_privilege.Resource(),
				"hush_bedrock_access_credential":        bedrock_access_credential.Resource(),
				"hush_apigee_access_credential":         apigee_access_credential.Resource(),
				"hush_apigee_access_privilege":          apigee_access_privilege.Resource(),
				"hush_elasticsearch_access_credential":  elasticsearch_access_credential.Resource(),
				"hush_elasticsearch_access_privilege":   elasticsearch_access_privilege.Resource(),
				"hush_rabbitmq_access_credential":       rabbitmq_access_credential.Resource(),
				"hush_rabbitmq_access_privilege":        rabbitmq_access_privilege.Resource(),
				"hush_gcp_sa_access_credential":         gcp_sa_access_credential.Resource(),
				"hush_gcp_sa_access_privilege":          gcp_sa_access_privilege.Resource(),
				"hush_azure_app_access_credential":      azure_app_access_credential.Resource(),
				"hush_azure_app_access_privilege":       azure_app_access_privilege.Resource(),
				"hush_aws_access_key_access_credential": aws_access_key_access_credential.Resource(),
				"hush_aws_access_key_access_privilege":  aws_access_key_access_privilege.Resource(),
				"hush_twilio_access_credential":         twilio_access_credential.Resource(),
				"hush_twilio_access_privilege":          twilio_access_privilege.Resource(),
				"hush_aws_wif_access_credential":        aws_wif_access_credential.Resource(),
				"hush_azure_wif_access_credential":      azure_wif_access_credential.Resource(),
				"hush_gcp_wif_access_credential":        gcp_wif_access_credential.Resource(),
				"hush_github_app_access_credential":     github_app_access_credential.Resource(),
				"hush_github_app_access_privilege":      github_app_access_privilege.Resource(),
				"hush_gitlab_access_credential":         gitlab_access_credential.Resource(),
				"hush_gitlab_access_privilege":          gitlab_access_privilege.Resource(),
				"hush_gitlab_integration":               gitlab_integration.Resource(),
				"hush_confluence_integration":           confluence_integration.Resource(),
				"hush_jira_integration":                 jira_integration.Resource(),
				"hush_gcp_integration":                  gcp_integration.Resource(),
				"hush_aws_integration":                  aws_integration.Resource(),
				"hush_bitbucket_integration":            bitbucket_integration.Resource(),
				"hush_infisical_integration":            infisical_integration.Resource(),
				"hush_artifactory_integration":          artifactory_integration.Resource(),
				"hush_datadog_access_credential":        datadog_access_credential.Resource(),
				"hush_datadog_access_privilege":         datadog_access_privilege.Resource(),
				"hush_salesforce_access_credential":     salesforce_access_credential.Resource(),
				"hush_salesforce_access_privilege":      salesforce_access_privilege.Resource(),
				"hush_sendgrid_access_credential":       sendgrid_access_credential.Resource(),
				"hush_sendgrid_access_privilege":        sendgrid_access_privilege.Resource(),
				"hush_statsig_access_credential":        statsig_access_credential.Resource(),
				"hush_statsig_access_privilege":         statsig_access_privilege.Resource(),
				"hush_unit_access_credential":           unit_access_credential.Resource(),
				"hush_unit_access_privilege":            unit_access_privilege.Resource(),
				"hush_sonatype_integration":             sonatype_integration.Resource(),
				"hush_oidc_provider":                    oidc_provider.Resource(),
				"hush_secret_store":                     secret_store.Resource(),
				"hush_kafka_access_credential":          kafka_access_credential.Resource(),
				"hush_kafka_access_privilege":           kafka_access_privilege.Resource(),
				"hush_pinot_access_credential":          pinot_access_credential.Resource(),
				"hush_pinot_access_privilege":           pinot_access_privilege.Resource(),
				"hush_cloudflare_access_credential":     cloudflare_access_credential.Resource(),
				"hush_cloudflare_access_privilege":      cloudflare_access_privilege.Resource(),
				"hush_coralogix_access_credential":      coralogix_access_credential.Resource(),
				"hush_coralogix_access_privilege":       coralogix_access_privilege.Resource(),
			},
			DataSourcesMap: map[string]*schema.Resource{
				"hush_deployment":                       deployment.DataSource(),
				"hush_agw_consent_methods":              agw_consent_methods.DataSource(),
				"hush_agent_authorization_server":       agent_authorization_server.DataSource(),
				"hush_mcp_catalog_entry":                mcp_catalog_entry.DataSource(),
				"hush_custom_mcp_application":           custom_mcp_application.DataSource(),
				"hush_custom_api_application":           custom_mcp_application.APIDataSource(),
				"hush_mcp_application":                  mcp_application.DataSource(),
				"hush_scan_engine":                      scan_engine.DataSource(),
				"hush_service_agent":                    service_agent.DataSource(),
				"hush_cedar_policy":                     cedar_policy.DataSource(),
				"hush_image_pull_credentials":           image_pull_credentials.DataSource(),
				"hush_notification_channel":             notification_channel.DataSource(),
				"hush_notification_configuration":       notification_configuration.DataSource(),
				"hush_plaintext_access_credential":      plaintext_access_credential.DataSource(),
				"hush_kv_access_credential":             kv_access_credential.DataSource(),
				"hush_access_policy":                    access_policy.DataSource(),
				"hush_postgres_access_credential":       postgres_access_credential.DataSource(),
				"hush_postgres_access_privilege":        postgres_access_privilege.DataSource(),
				"hush_mongodb_access_credential":        mongodb_access_credential.DataSource(),
				"hush_mongodb_access_privilege":         mongodb_access_privilege.DataSource(),
				"hush_mongodb_atlas_access_credential":  mongodb_atlas_access_credential.DataSource(),
				"hush_mongodb_atlas_access_privilege":   mongodb_atlas_access_privilege.DataSource(),
				"hush_mysql_access_credential":          mysql_access_credential.DataSource(),
				"hush_mysql_access_privilege":           mysql_access_privilege.DataSource(),
				"hush_openai_access_credential":         openai_access_credential.DataSource(),
				"hush_openai_access_privilege":          openai_access_privilege.DataSource(),
				"hush_mariadb_access_credential":        mariadb_access_credential.DataSource(),
				"hush_gemini_access_credential":         gemini_access_credential.DataSource(),
				"hush_grok_access_credential":           grok_access_credential.DataSource(),
				"hush_grok_access_privilege":            grok_access_privilege.DataSource(),
				"hush_redis_access_credential":          redis_access_credential.DataSource(),
				"hush_redis_access_privilege":           redis_access_privilege.DataSource(),
				"hush_snowflake_access_credential":      snowflake_access_credential.DataSource(),
				"hush_snowflake_access_privilege":       snowflake_access_privilege.DataSource(),
				"hush_temporal_cloud_access_credential": temporal_cloud_access_credential.DataSource(),
				"hush_temporal_cloud_access_privilege":  temporal_cloud_access_privilege.DataSource(),
				"hush_bedrock_access_credential":        bedrock_access_credential.DataSource(),
				"hush_apigee_access_credential":         apigee_access_credential.DataSource(),
				"hush_apigee_access_privilege":          apigee_access_privilege.DataSource(),
				"hush_elasticsearch_access_credential":  elasticsearch_access_credential.DataSource(),
				"hush_elasticsearch_access_privilege":   elasticsearch_access_privilege.DataSource(),
				"hush_rabbitmq_access_credential":       rabbitmq_access_credential.DataSource(),
				"hush_rabbitmq_access_privilege":        rabbitmq_access_privilege.DataSource(),
				"hush_gcp_sa_access_credential":         gcp_sa_access_credential.DataSource(),
				"hush_gcp_sa_access_privilege":          gcp_sa_access_privilege.DataSource(),
				"hush_azure_app_access_credential":      azure_app_access_credential.DataSource(),
				"hush_azure_app_access_privilege":       azure_app_access_privilege.DataSource(),
				"hush_aws_access_key_access_credential": aws_access_key_access_credential.DataSource(),
				"hush_aws_access_key_access_privilege":  aws_access_key_access_privilege.DataSource(),
				"hush_twilio_access_credential":         twilio_access_credential.DataSource(),
				"hush_twilio_access_privilege":          twilio_access_privilege.DataSource(),
				"hush_aws_wif_access_credential":        aws_wif_access_credential.DataSource(),
				"hush_azure_wif_access_credential":      azure_wif_access_credential.DataSource(),
				"hush_gcp_wif_access_credential":        gcp_wif_access_credential.DataSource(),
				"hush_github_app_access_credential":     github_app_access_credential.DataSource(),
				"hush_github_app_access_privilege":      github_app_access_privilege.DataSource(),
				"hush_gitlab_access_credential":         gitlab_access_credential.DataSource(),
				"hush_gitlab_access_privilege":          gitlab_access_privilege.DataSource(),
				"hush_gitlab_integration":               gitlab_integration.DataSource(),
				"hush_confluence_integration":           confluence_integration.DataSource(),
				"hush_jira_integration":                 jira_integration.DataSource(),
				"hush_gcp_integration":                  gcp_integration.DataSource(),
				"hush_aws_integration":                  aws_integration.DataSource(),
				"hush_bitbucket_integration":            bitbucket_integration.DataSource(),
				"hush_infisical_integration":            infisical_integration.DataSource(),
				"hush_artifactory_integration":          artifactory_integration.DataSource(),
				"hush_datadog_access_credential":        datadog_access_credential.DataSource(),
				"hush_datadog_access_privilege":         datadog_access_privilege.DataSource(),
				"hush_salesforce_access_credential":     salesforce_access_credential.DataSource(),
				"hush_salesforce_access_privilege":      salesforce_access_privilege.DataSource(),
				"hush_sendgrid_access_credential":       sendgrid_access_credential.DataSource(),
				"hush_sendgrid_access_privilege":        sendgrid_access_privilege.DataSource(),
				"hush_statsig_access_credential":        statsig_access_credential.DataSource(),
				"hush_statsig_access_privilege":         statsig_access_privilege.DataSource(),
				"hush_unit_access_credential":           unit_access_credential.DataSource(),
				"hush_unit_access_privilege":            unit_access_privilege.DataSource(),
				"hush_sonatype_integration":             sonatype_integration.DataSource(),
				"hush_oidc_provider":                    oidc_provider.DataSource(),
				"hush_secret_store":                     secret_store.DataSource(),
				"hush_kafka_access_credential":          kafka_access_credential.DataSource(),
				"hush_kafka_access_privilege":           kafka_access_privilege.DataSource(),
				"hush_pinot_access_credential":          pinot_access_credential.DataSource(),
				"hush_pinot_access_privilege":           pinot_access_privilege.DataSource(),
				"hush_cloudflare_access_credential":     cloudflare_access_credential.DataSource(),
				"hush_cloudflare_access_privilege":      cloudflare_access_privilege.DataSource(),
				"hush_coralogix_access_credential":      coralogix_access_credential.DataSource(),
				"hush_coralogix_access_privilege":       coralogix_access_privilege.DataSource(),
			},
		}
		p.ConfigureContextFunc = configure(version, p)
		return p
	}
}

func configure(version string, p *schema.Provider) func(context.Context, *schema.ResourceData) (any, diag.Diagnostics) {
	return func(ctx context.Context, d *schema.ResourceData) (any, diag.Diagnostics) {
		userAgent := p.UserAgent("terraform-provider-hush", version)

		apiKeyID := d.Get("api_key_id").(string)
		apiKeySecret := d.Get("api_key_secret").(string)
		realm := strings.ToLower(d.Get("realm").(string))

		var baseURL string

		// Check for development override (for internal development only)
		if devURL := os.Getenv(envHushDevBaseURL); devURL != "" {
			baseURL = devURL
		} else {
			// Production realm mapping - build URL dynamically
			baseURL = fmt.Sprintf("https://api.%s.hush-security.com", realm)
		}

		// TODO: Update client.NewClient to accept userAgent parameter
		_ = userAgent // Suppress unused variable warning until client supports it
		c, err := client.NewClient(ctx, apiKeyID, apiKeySecret, baseURL)
		if err != nil {
			return nil, diag.FromErr(err)
		}

		return c, nil
	}
}
