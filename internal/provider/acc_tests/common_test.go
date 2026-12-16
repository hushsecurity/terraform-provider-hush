package acc_tests

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	p "github.com/hushsecurity/terraform-provider-hush/internal/provider"
	"github.com/hushsecurity/terraform-provider-hush/internal/testutil"
)

const (
	envHushAPIKeyID     = "HUSH_API_KEY_ID"
	envHushAPIKeySecret = "HUSH_API_KEY_SECRET"
	envHushRealm        = "HUSH_REALM"
	envHushDevBaseURL   = "HUSH_DEV_BASE_URL"

	// Mock values used directly in HCL config strings (compile-time concatenation)
	mockDeploymentID  = "dep-mock-1234"
	mockDeploymentID2 = "dep-mock-5678"
	mockSecretStoreID = "sst-mock-store-1"
)

var provider *schema.Provider
var mockServer *testutil.MockServer

// mockSetupFuncs collects resource-specific mock setup functions registered
// via init() in each test file. TestMain calls them after creating the mock server.
var mockSetupFuncs []func(ms *testutil.MockServer)

// registerMockSetup queues a function to run after the mock server is created.
// Call from init() in test files to register hooks, seeds, etc.
func registerMockSetup(fn func(ms *testutil.MockServer)) {
	mockSetupFuncs = append(mockSetupFuncs, fn)
}

// providerFactories are used to instantiate a provider during acceptance testing.
// The factory function will be invoked for every Terraform CLI command executed
// to create a provider server to which the CLI can reattach.
var providerFactories = map[string]func() (*schema.Provider, error){
	"hush": func() (*schema.Provider, error) {
		if provider == nil {
			provider = p.New("dev")()
		}
		return provider, nil
	},
}

// TestMain sets up the mock server for all acceptance tests.
func TestMain(m *testing.M) {
	setEnv("TF_ACC", "1")

	fixtures, err := testutil.LoadFixtures()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load fixtures: %v\n", err)
		os.Exit(1)
	}

	mockServer = testutil.NewMockServer(fixtures)

	// Configure provider to use mock server
	setEnv(envHushDevBaseURL, mockServer.URL())
	setEnv(envHushAPIKeyID, "mock-key-id")
	setEnv(envHushAPIKeySecret, "mock-key-secret")
	setEnv(envHushRealm, "US")

	// Apply resource-specific mock setups registered via init() in test files
	for _, fn := range mockSetupFuncs {
		fn(mockServer)
	}

	code := m.Run()

	mockServer.Close()
	os.Exit(code)
}

// setEnv is a helper that panics on error (acceptable in test setup).
func setEnv(key, value string) {
	if err := os.Setenv(key, value); err != nil {
		panic(fmt.Sprintf("failed to set env %s: %v", key, err))
	}
}

// checkSecretStoreID asserts that a credential's secret_store_id round-trips.
func checkSecretStoreID(resourceName string) resource.TestCheckFunc {
	return resource.TestCheckResourceAttr(resourceName, "secret_store_id", mockSecretStoreID)
}

// recordID captures a resource's id so a later step can assert it was not recreated.
func recordID(resourceName string, target *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		*target = rs.Primary.ID
		return nil
	}
}

// checkIDUnchanged asserts the resource still has the id captured by recordID,
// i.e. it was updated in place rather than destroyed and recreated.
func checkIDUnchanged(resourceName string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		if rs.Primary.ID != *previous {
			return fmt.Errorf("%s was recreated: id changed %s -> %s", resourceName, *previous, rs.Primary.ID)
		}
		return nil
	}
}

// checkIDChanged asserts the resource was replaced, not updated in place.
func checkIDChanged(resourceName string, previous *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource not found: %s", resourceName)
		}
		if rs.Primary.ID == *previous {
			return fmt.Errorf("%s was updated in place: id is still %s, expected a replacement", resourceName, *previous)
		}
		return nil
	}
}

func validateResourceDestroyed(resource, resourcePath string) func(s *terraform.State) error {
	return func(s *terraform.State) error {
		c := provider.Meta().(*client.Client)
		resourceType := fmt.Sprintf("hush_%s", resource)

		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}
			resourceId := rs.Primary.ID

			var err error
			switch resource {
			case "notification_channel":
				_, err = client.GetNotificationChannel(context.Background(), c, resourceId)
			case "notification_configuration":
				_, err = client.GetNotificationConfiguration(context.Background(), c, resourceId)
			case "deployment":
				_, err = client.GetDeployment(context.Background(), c, resourceId)
			case "access_policy":
				_, err = client.GetAccessPolicy(context.Background(), c, resourceId)
			case "oidc_provider":
				_, err = client.GetOidcProvider(context.Background(), c, resourceId)
			case "postgres_access_credential":
				_, err = client.GetPostgresAccessCredential(context.Background(), c, resourceId)
			case "postgres_access_privilege":
				_, err = client.GetPostgresAccessPrivilege(context.Background(), c, resourceId)
			case "mongodb_access_credential":
				_, err = client.GetMongoDBAccessCredential(context.Background(), c, resourceId)
			case "mongodb_access_privilege":
				_, err = client.GetMongoDBAccessPrivilege(context.Background(), c, resourceId)
			case "mongodb_atlas_access_credential":
				_, err = client.GetMongoDBAtlasAccessCredential(context.Background(), c, resourceId)
			case "mongodb_atlas_access_privilege":
				_, err = client.GetMongoDBAtlasAccessPrivilege(context.Background(), c, resourceId)
			case "mysql_access_credential":
				_, err = client.GetMySQLAccessCredential(context.Background(), c, resourceId)
			case "mysql_access_privilege":
				_, err = client.GetMySQLAccessPrivilege(context.Background(), c, resourceId)
			case "openai_access_credential":
				_, err = client.GetOpenAIAccessCredential(context.Background(), c, resourceId)
			case "openai_access_privilege":
				_, err = client.GetOpenAIAccessPrivilege(context.Background(), c, resourceId)
			case "mariadb_access_credential":
				_, err = client.GetMariaDBAccessCredential(context.Background(), c, resourceId)
			case "gemini_access_credential":
				_, err = client.GetGeminiAccessCredential(context.Background(), c, resourceId)
			case "grok_access_credential":
				_, err = client.GetGrokAccessCredential(context.Background(), c, resourceId)
			case "grok_access_privilege":
				_, err = client.GetGrokAccessPrivilege(context.Background(), c, resourceId)
			case "redis_access_credential":
				_, err = client.GetRedisAccessCredential(context.Background(), c, resourceId)
			case "redis_access_privilege":
				_, err = client.GetRedisAccessPrivilege(context.Background(), c, resourceId)
			case "bedrock_access_credential":
				_, err = client.GetBedrockAccessCredential(context.Background(), c, resourceId)
			case "apigee_access_credential":
				_, err = client.GetApigeeAccessCredential(context.Background(), c, resourceId)
			case "apigee_access_privilege":
				_, err = client.GetApigeeAccessPrivilege(context.Background(), c, resourceId)
			case "elasticsearch_access_credential":
				_, err = client.GetElasticsearchAccessCredential(context.Background(), c, resourceId)
			case "elasticsearch_access_privilege":
				_, err = client.GetElasticsearchAccessPrivilege(context.Background(), c, resourceId)
			case "rabbitmq_access_credential":
				_, err = client.GetRabbitmqAccessCredential(context.Background(), c, resourceId)
			case "rabbitmq_access_privilege":
				_, err = client.GetRabbitmqAccessPrivilege(context.Background(), c, resourceId)
			case "gcp_sa_access_credential":
				_, err = client.GetGCPSAAccessCredential(context.Background(), c, resourceId)
			case "gcp_sa_access_privilege":
				_, err = client.GetGCPSAAccessPrivilege(context.Background(), c, resourceId)
			case "azure_app_access_credential":
				_, err = client.GetAzureAppAccessCredential(context.Background(), c, resourceId)
			case "azure_app_access_privilege":
				_, err = client.GetAzureAppAccessPrivilege(context.Background(), c, resourceId)
			case "aws_access_key_access_credential":
				_, err = client.GetAWSAccessKeyAccessCredential(context.Background(), c, resourceId)
			case "aws_access_key_access_privilege":
				_, err = client.GetAWSAccessKeyAccessPrivilege(context.Background(), c, resourceId)
			case "snowflake_access_credential":
				_, err = client.GetSnowflakeAccessCredential(context.Background(), c, resourceId)
			case "snowflake_access_privilege":
				_, err = client.GetSnowflakeAccessPrivilege(context.Background(), c, resourceId)
			case "aws_wif_access_credential":
				_, err = client.GetAwsWifAccessCredential(context.Background(), c, resourceId)
			case "gcp_wif_access_credential":
				_, err = client.GetGcpWifAccessCredential(context.Background(), c, resourceId)
			case "azure_wif_access_credential":
				_, err = client.GetAzureWifAccessCredential(context.Background(), c, resourceId)
			case "github_app_access_credential":
				_, err = client.GetGithubAppAccessCredential(context.Background(), c, resourceId)
			case "github_app_access_privilege":
				_, err = client.GetGithubAppAccessPrivilege(context.Background(), c, resourceId)
			case "gitlab_access_credential":
				_, err = client.GetGitlabAccessCredential(context.Background(), c, resourceId)
			case "gitlab_access_privilege":
				_, err = client.GetGitlabAccessPrivilege(context.Background(), c, resourceId)
			case "datadog_access_credential":
				_, err = client.GetDatadogAccessCredential(context.Background(), c, resourceId)
			case "datadog_access_privilege":
				_, err = client.GetDatadogAccessPrivilege(context.Background(), c, resourceId)
			case "salesforce_access_credential":
				_, err = client.GetSalesforceAccessCredential(context.Background(), c, resourceId)
			case "salesforce_access_privilege":
				_, err = client.GetSalesforceAccessPrivilege(context.Background(), c, resourceId)
			case "sendgrid_access_credential":
				_, err = client.GetSendGridAccessCredential(context.Background(), c, resourceId)
			case "sendgrid_access_privilege":
				_, err = client.GetSendGridAccessPrivilege(context.Background(), c, resourceId)
			case "statsig_access_credential":
				_, err = client.GetStatsigAccessCredential(context.Background(), c, resourceId)
			case "statsig_access_privilege":
				_, err = client.GetStatsigAccessPrivilege(context.Background(), c, resourceId)
			case "unit_access_credential":
				_, err = client.GetUnitAccessCredential(context.Background(), c, resourceId)
			case "unit_access_privilege":
				_, err = client.GetUnitAccessPrivilege(context.Background(), c, resourceId)
			case "coralogix_access_credential":
				_, err = client.GetCoralogixAccessCredential(context.Background(), c, resourceId)
			case "coralogix_access_privilege":
				_, err = client.GetCoralogixAccessPrivilege(context.Background(), c, resourceId)
			case "gitlab_integration":
				_, err = client.GetGitlabIntegration(context.Background(), c, resourceId)
			case "confluence_integration":
				_, err = client.GetConfluenceIntegration(context.Background(), c, resourceId)
			case "jira_integration":
				_, err = client.GetJiraIntegration(context.Background(), c, resourceId)
			case "secret_store":
				_, err = client.GetSecretStore(context.Background(), c, resourceId)
			case "plaintext_access_credential":
				_, err = client.GetPlaintextAccessCredential(context.Background(), c, resourceId)
			case "kv_access_credential":
				_, err = client.GetKVAccessCredential(context.Background(), c, resourceId)
			case "twilio_access_credential":
				_, err = client.GetTwilioAccessCredential(context.Background(), c, resourceId)
			case "temporal_cloud_access_credential":
				_, err = client.GetTemporalCloudAccessCredential(context.Background(), c, resourceId)
			case "temporal_cloud_access_privilege":
				_, err = client.GetTemporalCloudAccessPrivilege(context.Background(), c, resourceId)
			case "kafka_access_credential":
				_, err = client.GetKafkaAccessCredential(context.Background(), c, resourceId)
			case "kafka_access_privilege":
				_, err = client.GetKafkaAccessPrivilege(context.Background(), c, resourceId)
			case "pinot_access_credential":
				_, err = client.GetPinotAccessCredential(context.Background(), c, resourceId)
			case "pinot_access_privilege":
				_, err = client.GetPinotAccessPrivilege(context.Background(), c, resourceId)
			case "cloudflare_access_credential":
				_, err = client.GetCloudflareAccessCredential(context.Background(), c, resourceId)
			case "cloudflare_access_privilege":
				_, err = client.GetCloudflareAccessPrivilege(context.Background(), c, resourceId)
			default:
				return fmt.Errorf("unknown resource type: %s", resource)
			}

			if err == nil {
				return fmt.Errorf("%s %s still exists", resource, resourceId)
			}
			apiError, ok := err.(*client.APIError)
			if ok && apiError.IsNotFound() {
				return nil
			}
			return fmt.Errorf("failed to verify %s %s was destroyed: %s", resource, resourceId, err)
		}
		return nil
	}
}
