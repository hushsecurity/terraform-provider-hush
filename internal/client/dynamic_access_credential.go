package client

import (
	"context"
	"fmt"
	"net/http"
)

const (
	AccessCredentialTypePostgres      AccessCredentialType = "postgres"
	AccessCredentialTypeMongoDB       AccessCredentialType = "mongodb"
	AccessCredentialTypeMongoDBAtlas  AccessCredentialType = "mongodb_atlas"
	AccessCredentialTypeMySQL         AccessCredentialType = "mysql"
	AccessCredentialTypeMariaDB       AccessCredentialType = "mariadb"
	AccessCredentialTypeOpenAI        AccessCredentialType = "openai"
	AccessCredentialTypeGemini        AccessCredentialType = "gemini"
	AccessCredentialTypeGrok          AccessCredentialType = "grok"
	AccessCredentialTypeRedis         AccessCredentialType = "redis"
	AccessCredentialTypeBedrock       AccessCredentialType = "bedrock"
	AccessCredentialTypeApigee        AccessCredentialType = "apigee"
	AccessCredentialTypeElasticsearch AccessCredentialType = "elasticsearch"
	AccessCredentialTypeRabbitmq      AccessCredentialType = "rabbitmq"
	AccessCredentialTypeGCPSA         AccessCredentialType = "gcp_service_account"
	AccessCredentialTypeAzureApp      AccessCredentialType = "azure_app"
	AccessCredentialTypeAWSAccessKey  AccessCredentialType = "aws_access_key"
	AccessCredentialTypeTwilio        AccessCredentialType = "twilio"
	AccessCredentialTypeSnowflake     AccessCredentialType = "snowflake"
	AccessCredentialTypeAWSWIF        AccessCredentialType = "aws_wif"
	AccessCredentialTypeGCPWIF        AccessCredentialType = "gcp_wif"
	AccessCredentialTypeAzureWIF      AccessCredentialType = "azure_wif"
	AccessCredentialTypeGitlab        AccessCredentialType = "gitlab"
	AccessCredentialTypeDatadog       AccessCredentialType = "datadog"
	AccessCredentialTypeSalesforce    AccessCredentialType = "salesforce"
	AccessCredentialTypeTemporalCloud AccessCredentialType = "temporal_cloud"
	AccessCredentialTypeKafka         AccessCredentialType = "kafka"
	AccessCredentialTypePinot         AccessCredentialType = "pinot"
	AccessCredentialTypeGithubApp     AccessCredentialType = "github_app"
	AccessCredentialTypeCloudflare    AccessCredentialType = "cloudflare"
	AccessCredentialTypeUnit          AccessCredentialType = "unit"
	AccessCredentialTypeCoralogix     AccessCredentialType = "coralogix"
)

// Postgres

type PostgresAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	DBName        string               `json:"db_name,omitempty"`
	Host          string               `json:"host,omitempty"`
	Port          int                  `json:"port,omitempty"`
	SSLMode       string               `json:"ssl_mode,omitempty"`
	SSLCA         string               `json:"ssl_ca,omitempty"`
	Username      string               `json:"username,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreatePostgresAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	DBName        string   `json:"db_name"`
	Host          string   `json:"host"`
	Port          int      `json:"port,omitempty"`
	SSLMode       string   `json:"ssl_mode,omitempty"`
	SSLCA         string   `json:"ssl_ca,omitempty"`
	Username      string   `json:"username"`
	Password      string   `json:"password"`
}

type UpdatePostgresAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	DBName        *string              `json:"db_name,omitempty"`
	Host          *string              `json:"host,omitempty"`
	Port          *int                 `json:"port,omitempty"`
	SSLMode       *string              `json:"ssl_mode,omitempty"`
	SSLCA         *string              `json:"ssl_ca,omitempty"`
	Username      *string              `json:"username,omitempty"`
	Password      *string              `json:"password,omitempty"`
}

func CreatePostgresAccessCredential(ctx context.Context, c *Client, input *CreatePostgresAccessCredentialInput) (*PostgresAccessCredential, error) {
	path := accessCredentialsEndpoint + "/postgres"
	var resp PostgresAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetPostgresAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetPostgresAccessCredential(ctx context.Context, c *Client, id string) (*PostgresAccessCredential, error) {
	path := fmt.Sprintf("%s/postgres/%s", accessCredentialsEndpoint, id)
	var resp PostgresAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdatePostgresAccessCredential(ctx context.Context, c *Client, id string, input *UpdatePostgresAccessCredentialInput) (*PostgresAccessCredential, error) {
	path := fmt.Sprintf("%s/postgres/%s", accessCredentialsEndpoint, id)
	var resp PostgresAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetPostgresAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (p PostgresAccessCredential) statusFields() (string, string) {
	return p.Status, p.StatusDetail
}

// MongoDB

type MongoDBAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	DBName        string               `json:"db_name,omitempty"`
	Host          string               `json:"host,omitempty"`
	Port          int                  `json:"port,omitempty"`
	Username      string               `json:"username,omitempty"`
	AuthSource    string               `json:"auth_source,omitempty"`
	TLS           bool                 `json:"tls,omitempty"`
	TLSCA         string               `json:"tls_ca,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateMongoDBAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	DBName        string   `json:"db_name"`
	Host          string   `json:"host"`
	Port          int      `json:"port,omitempty"`
	Username      string   `json:"username"`
	Password      string   `json:"password"`
	AuthSource    string   `json:"auth_source,omitempty"`
	TLS           bool     `json:"tls,omitempty"`
	TLSCA         string   `json:"tls_ca,omitempty"`
}

type UpdateMongoDBAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	DBName        *string              `json:"db_name,omitempty"`
	Host          *string              `json:"host,omitempty"`
	Port          *int                 `json:"port,omitempty"`
	Username      *string              `json:"username,omitempty"`
	Password      *string              `json:"password,omitempty"`
	AuthSource    *string              `json:"auth_source,omitempty"`
	TLS           *bool                `json:"tls,omitempty"`
	TLSCA         *string              `json:"tls_ca,omitempty"`
}

func CreateMongoDBAccessCredential(ctx context.Context, c *Client, input *CreateMongoDBAccessCredentialInput) (*MongoDBAccessCredential, error) {
	path := accessCredentialsEndpoint + "/mongodb"
	var resp MongoDBAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetMongoDBAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetMongoDBAccessCredential(ctx context.Context, c *Client, id string) (*MongoDBAccessCredential, error) {
	path := fmt.Sprintf("%s/mongodb/%s", accessCredentialsEndpoint, id)
	var resp MongoDBAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateMongoDBAccessCredential(ctx context.Context, c *Client, id string, input *UpdateMongoDBAccessCredentialInput) (*MongoDBAccessCredential, error) {
	path := fmt.Sprintf("%s/mongodb/%s", accessCredentialsEndpoint, id)
	var resp MongoDBAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetMongoDBAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (m MongoDBAccessCredential) statusFields() (string, string) {
	return m.Status, m.StatusDetail
}

// MongoDB Atlas

type MongoDBAtlasAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	GroupID       string               `json:"group_id,omitempty"`
	DBName        string               `json:"db_name,omitempty"`
	Host          string               `json:"host,omitempty"`
	ClientID      string               `json:"client_id,omitempty"`
	PublicKey     string               `json:"public_key,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateMongoDBAtlasAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	GroupID       string   `json:"group_id"`
	DBName        string   `json:"db_name"`
	Host          string   `json:"host"`
	ClientID      string   `json:"client_id,omitempty"`
	ClientSecret  string   `json:"client_secret,omitempty"`
	PublicKey     string   `json:"public_key,omitempty"`
	PrivateKey    string   `json:"private_key,omitempty"`
}

type UpdateMongoDBAtlasAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	GroupID       *string              `json:"group_id,omitempty"`
	DBName        *string              `json:"db_name,omitempty"`
	Host          *string              `json:"host,omitempty"`
	ClientID      *string              `json:"client_id,omitempty"`
	ClientSecret  *string              `json:"client_secret,omitempty"`
	PublicKey     *string              `json:"public_key,omitempty"`
	PrivateKey    *string              `json:"private_key,omitempty"`
}

func CreateMongoDBAtlasAccessCredential(ctx context.Context, c *Client, input *CreateMongoDBAtlasAccessCredentialInput) (*MongoDBAtlasAccessCredential, error) {
	path := accessCredentialsEndpoint + "/mongodb_atlas"
	var resp MongoDBAtlasAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetMongoDBAtlasAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetMongoDBAtlasAccessCredential(ctx context.Context, c *Client, id string) (*MongoDBAtlasAccessCredential, error) {
	path := fmt.Sprintf("%s/mongodb_atlas/%s", accessCredentialsEndpoint, id)
	var resp MongoDBAtlasAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateMongoDBAtlasAccessCredential(ctx context.Context, c *Client, id string, input *UpdateMongoDBAtlasAccessCredentialInput) (*MongoDBAtlasAccessCredential, error) {
	path := fmt.Sprintf("%s/mongodb_atlas/%s", accessCredentialsEndpoint, id)
	var resp MongoDBAtlasAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetMongoDBAtlasAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (m MongoDBAtlasAccessCredential) statusFields() (string, string) {
	return m.Status, m.StatusDetail
}

// MySQL

type MySQLAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	DBName        string               `json:"db_name,omitempty"`
	Host          string               `json:"host,omitempty"`
	Port          int                  `json:"port,omitempty"`
	SSLMode       string               `json:"ssl_mode,omitempty"`
	SSLCA         string               `json:"ssl_ca,omitempty"`
	Username      string               `json:"username,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateMySQLAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	DBName        string   `json:"db_name"`
	Host          string   `json:"host"`
	Port          int      `json:"port,omitempty"`
	SSLMode       string   `json:"ssl_mode,omitempty"`
	SSLCA         string   `json:"ssl_ca,omitempty"`
	Username      string   `json:"username"`
	Password      string   `json:"password"`
}

type UpdateMySQLAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	DBName        *string              `json:"db_name,omitempty"`
	Host          *string              `json:"host,omitempty"`
	Port          *int                 `json:"port,omitempty"`
	SSLMode       *string              `json:"ssl_mode,omitempty"`
	SSLCA         *string              `json:"ssl_ca,omitempty"`
	Username      *string              `json:"username,omitempty"`
	Password      *string              `json:"password,omitempty"`
}

func CreateMySQLAccessCredential(ctx context.Context, c *Client, input *CreateMySQLAccessCredentialInput) (*MySQLAccessCredential, error) {
	path := accessCredentialsEndpoint + "/mysql"
	var resp MySQLAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetMySQLAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetMySQLAccessCredential(ctx context.Context, c *Client, id string) (*MySQLAccessCredential, error) {
	path := fmt.Sprintf("%s/mysql/%s", accessCredentialsEndpoint, id)
	var resp MySQLAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateMySQLAccessCredential(ctx context.Context, c *Client, id string, input *UpdateMySQLAccessCredentialInput) (*MySQLAccessCredential, error) {
	path := fmt.Sprintf("%s/mysql/%s", accessCredentialsEndpoint, id)
	var resp MySQLAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetMySQLAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (m MySQLAccessCredential) statusFields() (string, string) {
	return m.Status, m.StatusDetail
}

// MariaDB

type MariaDBAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	DBName        string               `json:"db_name,omitempty"`
	Host          string               `json:"host,omitempty"`
	Port          int                  `json:"port,omitempty"`
	SSLMode       string               `json:"ssl_mode,omitempty"`
	SSLCA         string               `json:"ssl_ca,omitempty"`
	Username      string               `json:"username,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateMariaDBAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	DBName        string   `json:"db_name"`
	Host          string   `json:"host"`
	Port          int      `json:"port,omitempty"`
	SSLMode       string   `json:"ssl_mode,omitempty"`
	SSLCA         string   `json:"ssl_ca,omitempty"`
	Username      string   `json:"username"`
	Password      string   `json:"password"`
}

type UpdateMariaDBAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	DBName        *string              `json:"db_name,omitempty"`
	Host          *string              `json:"host,omitempty"`
	Port          *int                 `json:"port,omitempty"`
	SSLMode       *string              `json:"ssl_mode,omitempty"`
	SSLCA         *string              `json:"ssl_ca,omitempty"`
	Username      *string              `json:"username,omitempty"`
	Password      *string              `json:"password,omitempty"`
}

func CreateMariaDBAccessCredential(ctx context.Context, c *Client, input *CreateMariaDBAccessCredentialInput) (*MariaDBAccessCredential, error) {
	path := accessCredentialsEndpoint + "/mariadb"
	var resp MariaDBAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetMariaDBAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetMariaDBAccessCredential(ctx context.Context, c *Client, id string) (*MariaDBAccessCredential, error) {
	path := fmt.Sprintf("%s/mariadb/%s", accessCredentialsEndpoint, id)
	var resp MariaDBAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateMariaDBAccessCredential(ctx context.Context, c *Client, id string, input *UpdateMariaDBAccessCredentialInput) (*MariaDBAccessCredential, error) {
	path := fmt.Sprintf("%s/mariadb/%s", accessCredentialsEndpoint, id)
	var resp MariaDBAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetMariaDBAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (m MariaDBAccessCredential) statusFields() (string, string) {
	return m.Status, m.StatusDetail
}

// OpenAI

type OpenAIAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	ProjectID     string               `json:"project_id,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateOpenAIAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	APIKey        string   `json:"api_key"`
	ProjectID     string   `json:"project_id,omitempty"`
}

type UpdateOpenAIAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	APIKey        *string              `json:"api_key,omitempty"`
	ProjectID     *string              `json:"project_id,omitempty"`
}

func CreateOpenAIAccessCredential(ctx context.Context, c *Client, input *CreateOpenAIAccessCredentialInput) (*OpenAIAccessCredential, error) {
	path := accessCredentialsEndpoint + "/openai"
	var resp OpenAIAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetOpenAIAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetOpenAIAccessCredential(ctx context.Context, c *Client, id string) (*OpenAIAccessCredential, error) {
	path := fmt.Sprintf("%s/openai/%s", accessCredentialsEndpoint, id)
	var resp OpenAIAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateOpenAIAccessCredential(ctx context.Context, c *Client, id string, input *UpdateOpenAIAccessCredentialInput) (*OpenAIAccessCredential, error) {
	path := fmt.Sprintf("%s/openai/%s", accessCredentialsEndpoint, id)
	var resp OpenAIAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetOpenAIAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (o OpenAIAccessCredential) statusFields() (string, string) {
	return o.Status, o.StatusDetail
}

// Gemini

type GeminiAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	ProjectID     string               `json:"project_id,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateGeminiAccessCredentialInput struct {
	Name              string   `json:"name"`
	Description       string   `json:"description,omitempty"`
	Tags              []Tag    `json:"tags,omitempty"`
	DeploymentIDs     []string `json:"deployment_ids"`
	SecretStoreID     string   `json:"secret_store_id,omitempty"`
	ServiceAccountKey string   `json:"service_account_key,omitempty"`
	ProjectID         string   `json:"project_id"`
}

type UpdateGeminiAccessCredentialInput struct {
	Name              *string              `json:"name,omitempty"`
	Description       *string              `json:"description,omitempty"`
	Tags              *[]Tag               `json:"tags,omitempty"`
	SecretStoreID     *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	ServiceAccountKey *string              `json:"service_account_key,omitempty"`
	ProjectID         *string              `json:"project_id,omitempty"`
}

func CreateGeminiAccessCredential(ctx context.Context, c *Client, input *CreateGeminiAccessCredentialInput) (*GeminiAccessCredential, error) {
	path := accessCredentialsEndpoint + "/gemini"
	var resp GeminiAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetGeminiAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGeminiAccessCredential(ctx context.Context, c *Client, id string) (*GeminiAccessCredential, error) {
	path := fmt.Sprintf("%s/gemini/%s", accessCredentialsEndpoint, id)
	var resp GeminiAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGeminiAccessCredential(ctx context.Context, c *Client, id string, input *UpdateGeminiAccessCredentialInput) (*GeminiAccessCredential, error) {
	path := fmt.Sprintf("%s/gemini/%s", accessCredentialsEndpoint, id)
	var resp GeminiAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetGeminiAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (g GeminiAccessCredential) statusFields() (string, string) {
	return g.Status, g.StatusDetail
}

// Grok

type GrokAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	TeamID        string               `json:"team_id,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateGrokAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	APIKey        string   `json:"api_key"`
	TeamID        string   `json:"team_id"`
}

type UpdateGrokAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	APIKey        *string              `json:"api_key,omitempty"`
	TeamID        *string              `json:"team_id,omitempty"`
}

func CreateGrokAccessCredential(ctx context.Context, c *Client, input *CreateGrokAccessCredentialInput) (*GrokAccessCredential, error) {
	path := accessCredentialsEndpoint + "/grok"
	var resp GrokAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetGrokAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGrokAccessCredential(ctx context.Context, c *Client, id string) (*GrokAccessCredential, error) {
	path := fmt.Sprintf("%s/grok/%s", accessCredentialsEndpoint, id)
	var resp GrokAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGrokAccessCredential(ctx context.Context, c *Client, id string, input *UpdateGrokAccessCredentialInput) (*GrokAccessCredential, error) {
	path := fmt.Sprintf("%s/grok/%s", accessCredentialsEndpoint, id)
	var resp GrokAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetGrokAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (g GrokAccessCredential) statusFields() (string, string) {
	return g.Status, g.StatusDetail
}

// Redis

type RedisAccessCredential struct {
	ID              string               `json:"id,omitempty"`
	Name            string               `json:"name"`
	Description     string               `json:"description,omitempty"`
	Tags            []Tag                `json:"tags,omitempty"`
	Type            AccessCredentialType `json:"type"`
	Kind            string               `json:"kind,omitempty"`
	DeploymentIDs   []string             `json:"deployment_ids"`
	SecretStoreID   string               `json:"secret_store_id,omitempty"`
	Host            string               `json:"host,omitempty"`
	Port            int                  `json:"port,omitempty"`
	Username        string               `json:"username,omitempty"`
	Database        int                  `json:"database"`
	TLS             bool                 `json:"tls,omitempty"`
	TLSCA           string               `json:"tls_ca,omitempty"`
	Engine          string               `json:"engine,omitempty"`
	CacheEngine     string               `json:"cache_engine,omitempty"`
	Region          string               `json:"region,omitempty"`
	UserGroupID     string               `json:"user_group_id,omitempty"`
	AccessKeyID     string               `json:"access_key_id,omitempty"`
	SecretAccessKey string               `json:"secret_access_key,omitempty"`
	// Aiven-engine fields.
	Project     string `json:"project,omitempty"`
	ServiceName string `json:"service_name,omitempty"`
	// Azure Managed Redis engine fields.
	TenantID       string `json:"tenant_id,omitempty"`
	ClientID       string `json:"client_id,omitempty"`
	SubscriptionID string `json:"subscription_id,omitempty"`
	ResourceGroup  string `json:"resource_group,omitempty"`
	ClusterName    string `json:"cluster_name,omitempty"`
	// Redis Cloud engine fields.
	APIKey                   string `json:"api_key,omitempty"`
	RedisCloudSubscriptionID int    `json:"redis_cloud_subscription_id,omitempty"`
	DatabaseID               int    `json:"database_id,omitempty"`

	Status       string `json:"status,omitempty"`
	StatusDetail string `json:"status_detail,omitempty"`
}

type CreateRedisAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	// host carries omitempty so the aiven engine, which resolves the endpoint
	// itself, sends no host (the API rejects connection fields on aiven creds).
	Host            string `json:"host,omitempty"`
	Port            int    `json:"port,omitempty"`
	Username        string `json:"username,omitempty"`
	Password        string `json:"password,omitempty"`
	Database        *int   `json:"database,omitempty"`
	TLS             bool   `json:"tls,omitempty"`
	TLSCA           string `json:"tls_ca,omitempty"`
	Engine          string `json:"engine"`
	CacheEngine     string `json:"cache_engine,omitempty"`
	Region          string `json:"region,omitempty"`
	UserGroupID     string `json:"user_group_id,omitempty"`
	AccessKeyID     string `json:"access_key_id,omitempty"`
	SecretAccessKey string `json:"secret_access_key,omitempty"`
	// Aiven-engine fields.
	Project     string `json:"project,omitempty"`
	ServiceName string `json:"service_name,omitempty"`
	Token       string `json:"token,omitempty"`
	// Azure Managed Redis engine fields. client_id/client_secret are optional:
	// omitting both makes the access-manager use its default Azure credentials.
	TenantID       string `json:"tenant_id,omitempty"`
	ClientID       string `json:"client_id,omitempty"`
	ClientSecret   string `json:"client_secret,omitempty"`
	SubscriptionID string `json:"subscription_id,omitempty"`
	ResourceGroup  string `json:"resource_group,omitempty"`
	ClusterName    string `json:"cluster_name,omitempty"`
	// Redis Cloud engine fields.
	APIKey                   string `json:"api_key,omitempty"`
	APISecretKey             string `json:"api_secret_key,omitempty"`
	RedisCloudSubscriptionID int    `json:"redis_cloud_subscription_id,omitempty"`
	DatabaseID               int    `json:"database_id,omitempty"`
}

// UpdateRedisAccessCredentialInput omits engine: it is immutable and ignored by
// the API on update.
type UpdateRedisAccessCredentialInput struct {
	Name            *string              `json:"name,omitempty"`
	Description     *string              `json:"description,omitempty"`
	Tags            *[]Tag               `json:"tags,omitempty"`
	SecretStoreID   *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Host            *string              `json:"host,omitempty"`
	Port            *int                 `json:"port,omitempty"`
	Username        *string              `json:"username,omitempty"`
	Password        *string              `json:"password,omitempty"`
	Database        *int                 `json:"database,omitempty"`
	TLS             *bool                `json:"tls,omitempty"`
	TLSCA           *string              `json:"tls_ca,omitempty"`
	CacheEngine     *string              `json:"cache_engine,omitempty"`
	Region          *string              `json:"region,omitempty"`
	UserGroupID     *string              `json:"user_group_id,omitempty"`
	AccessKeyID     *string              `json:"access_key_id,omitempty"`
	SecretAccessKey *string              `json:"secret_access_key,omitempty"`
	// Aiven-engine fields.
	Project     *string `json:"project,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
	Token       *string `json:"token,omitempty"`
	// Azure Managed Redis engine fields. The app credentials are nullable: the
	// pair can be dropped to fall back to the access-manager's default Azure
	// credentials, and the API rejects an empty string for either half.
	TenantID       *string         `json:"tenant_id,omitempty"`
	ClientID       *nullableString `json:"client_id,omitempty"`
	ClientSecret   *nullableString `json:"client_secret,omitempty"`
	SubscriptionID *string         `json:"subscription_id,omitempty"`
	ResourceGroup  *string         `json:"resource_group,omitempty"`
	ClusterName    *string         `json:"cluster_name,omitempty"`
	// Redis Cloud engine fields.
	APIKey                   *string `json:"api_key,omitempty"`
	APISecretKey             *string `json:"api_secret_key,omitempty"`
	RedisCloudSubscriptionID *int    `json:"redis_cloud_subscription_id,omitempty"`
	DatabaseID               *int    `json:"database_id,omitempty"`
}

func CreateRedisAccessCredential(ctx context.Context, c *Client, input *CreateRedisAccessCredentialInput) (*RedisAccessCredential, error) {
	path := accessCredentialsEndpoint + "/redis"
	var resp RedisAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetRedisAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetRedisAccessCredential(ctx context.Context, c *Client, id string) (*RedisAccessCredential, error) {
	path := fmt.Sprintf("%s/redis/%s", accessCredentialsEndpoint, id)
	var resp RedisAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateRedisAccessCredential(ctx context.Context, c *Client, id string, input *UpdateRedisAccessCredentialInput) (*RedisAccessCredential, error) {
	path := fmt.Sprintf("%s/redis/%s", accessCredentialsEndpoint, id)
	var resp RedisAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetRedisAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r RedisAccessCredential) statusFields() (string, string) {
	return r.Status, r.StatusDetail
}

// Bedrock

type BedrockAccessCredential struct {
	ID                     string               `json:"id,omitempty"`
	Name                   string               `json:"name"`
	Description            string               `json:"description,omitempty"`
	Tags                   []Tag                `json:"tags,omitempty"`
	Type                   AccessCredentialType `json:"type"`
	Kind                   string               `json:"kind,omitempty"`
	DeploymentIDs          []string             `json:"deployment_ids"`
	SecretStoreID          string               `json:"secret_store_id,omitempty"`
	Region                 string               `json:"region"`
	AccessKeyID            *string              `json:"access_key_id,omitempty"`
	HasProviderCredentials bool                 `json:"has_provider_credentials"`
	Status                 string               `json:"status,omitempty"`
	StatusDetail           string               `json:"status_detail,omitempty"`
}

type CreateBedrockAccessCredentialInput struct {
	Name            string   `json:"name"`
	Description     string   `json:"description,omitempty"`
	Tags            []Tag    `json:"tags,omitempty"`
	DeploymentIDs   []string `json:"deployment_ids"`
	SecretStoreID   string   `json:"secret_store_id,omitempty"`
	Region          string   `json:"region"`
	AccessKeyID     *string  `json:"access_key_id,omitempty"`
	SecretAccessKey *string  `json:"secret_access_key,omitempty"`
}

type UpdateBedrockAccessCredentialInput struct {
	Name            *string              `json:"name,omitempty"`
	Description     *string              `json:"description,omitempty"`
	Tags            *[]Tag               `json:"tags,omitempty"`
	SecretStoreID   *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Region          *string              `json:"region,omitempty"`
	AccessKeyID     *string              `json:"access_key_id,omitempty"`
	SecretAccessKey *string              `json:"secret_access_key,omitempty"`
}

func CreateBedrockAccessCredential(ctx context.Context, c *Client, input *CreateBedrockAccessCredentialInput) (*BedrockAccessCredential, error) {
	path := accessCredentialsEndpoint + "/bedrock"
	var resp BedrockAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetBedrockAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetBedrockAccessCredential(ctx context.Context, c *Client, id string) (*BedrockAccessCredential, error) {
	path := fmt.Sprintf("%s/bedrock/%s", accessCredentialsEndpoint, id)
	var resp BedrockAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateBedrockAccessCredential(ctx context.Context, c *Client, id string, input *UpdateBedrockAccessCredentialInput) (*BedrockAccessCredential, error) {
	path := fmt.Sprintf("%s/bedrock/%s", accessCredentialsEndpoint, id)
	var resp BedrockAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetBedrockAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (b BedrockAccessCredential) statusFields() (string, string) {
	return b.Status, b.StatusDetail
}

// Apigee

type ApigeeAccessCredential struct {
	ID                     string               `json:"id,omitempty"`
	Name                   string               `json:"name"`
	Description            string               `json:"description,omitempty"`
	Tags                   []Tag                `json:"tags,omitempty"`
	Type                   AccessCredentialType `json:"type"`
	Kind                   string               `json:"kind,omitempty"`
	DeploymentIDs          []string             `json:"deployment_ids"`
	SecretStoreID          string               `json:"secret_store_id,omitempty"`
	HasProviderCredentials bool                 `json:"has_provider_credentials"`
	Status                 string               `json:"status,omitempty"`
	StatusDetail           string               `json:"status_detail,omitempty"`
}

type CreateApigeeAccessCredentialInput struct {
	Name              string   `json:"name"`
	Description       string   `json:"description,omitempty"`
	Tags              []Tag    `json:"tags,omitempty"`
	DeploymentIDs     []string `json:"deployment_ids"`
	SecretStoreID     string   `json:"secret_store_id,omitempty"`
	ServiceAccountKey *string  `json:"service_account_key,omitempty"`
}

type UpdateApigeeAccessCredentialInput struct {
	Name              *string              `json:"name,omitempty"`
	Description       *string              `json:"description,omitempty"`
	Tags              *[]Tag               `json:"tags,omitempty"`
	SecretStoreID     *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	ServiceAccountKey *string              `json:"service_account_key,omitempty"`
}

func CreateApigeeAccessCredential(ctx context.Context, c *Client, input *CreateApigeeAccessCredentialInput) (*ApigeeAccessCredential, error) {
	path := accessCredentialsEndpoint + "/apigee"
	var resp ApigeeAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetApigeeAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetApigeeAccessCredential(ctx context.Context, c *Client, id string) (*ApigeeAccessCredential, error) {
	path := fmt.Sprintf("%s/apigee/%s", accessCredentialsEndpoint, id)
	var resp ApigeeAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateApigeeAccessCredential(ctx context.Context, c *Client, id string, input *UpdateApigeeAccessCredentialInput) (*ApigeeAccessCredential, error) {
	path := fmt.Sprintf("%s/apigee/%s", accessCredentialsEndpoint, id)
	var resp ApigeeAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetApigeeAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (a ApigeeAccessCredential) statusFields() (string, string) {
	return a.Status, a.StatusDetail
}

// Elasticsearch

type ElasticsearchAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Host          string               `json:"host,omitempty"`
	Port          int                  `json:"port,omitempty"`
	Username      string               `json:"username,omitempty"`
	TLS           bool                 `json:"tls,omitempty"`
	TLSCA         string               `json:"tls_ca,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateElasticsearchAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	Host          string   `json:"host"`
	Port          int      `json:"port,omitempty"`
	Username      string   `json:"username"`
	Password      string   `json:"password"`
	TLS           bool     `json:"tls,omitempty"`
	TLSCA         string   `json:"tls_ca,omitempty"`
}

type UpdateElasticsearchAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Host          *string              `json:"host,omitempty"`
	Port          *int                 `json:"port,omitempty"`
	Username      *string              `json:"username,omitempty"`
	Password      *string              `json:"password,omitempty"`
	TLS           *bool                `json:"tls,omitempty"`
	TLSCA         *string              `json:"tls_ca,omitempty"`
}

func CreateElasticsearchAccessCredential(ctx context.Context, c *Client, input *CreateElasticsearchAccessCredentialInput) (*ElasticsearchAccessCredential, error) {
	path := accessCredentialsEndpoint + "/elasticsearch"
	var resp ElasticsearchAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetElasticsearchAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetElasticsearchAccessCredential(ctx context.Context, c *Client, id string) (*ElasticsearchAccessCredential, error) {
	path := fmt.Sprintf("%s/elasticsearch/%s", accessCredentialsEndpoint, id)
	var resp ElasticsearchAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateElasticsearchAccessCredential(ctx context.Context, c *Client, id string, input *UpdateElasticsearchAccessCredentialInput) (*ElasticsearchAccessCredential, error) {
	path := fmt.Sprintf("%s/elasticsearch/%s", accessCredentialsEndpoint, id)
	var resp ElasticsearchAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetElasticsearchAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (e ElasticsearchAccessCredential) statusFields() (string, string) {
	return e.Status, e.StatusDetail
}

// RabbitMQ

type RabbitmqAccessCredential struct {
	ID             string               `json:"id,omitempty"`
	Name           string               `json:"name"`
	Description    string               `json:"description,omitempty"`
	Tags           []Tag                `json:"tags,omitempty"`
	Type           AccessCredentialType `json:"type"`
	Kind           string               `json:"kind,omitempty"`
	DeploymentIDs  []string             `json:"deployment_ids"`
	SecretStoreID  string               `json:"secret_store_id,omitempty"`
	Host           string               `json:"host,omitempty"`
	Port           int                  `json:"port,omitempty"`
	ManagementPort int                  `json:"management_port,omitempty"`
	Username       string               `json:"username,omitempty"`
	Vhost          string               `json:"vhost,omitempty"`
	TLS            bool                 `json:"tls,omitempty"`
	TLSCA          string               `json:"tls_ca,omitempty"`
	AutoRotateRoot bool                 `json:"auto_rotate_root"`
	Status         string               `json:"status,omitempty"`
	StatusDetail   string               `json:"status_detail,omitempty"`
}

type CreateRabbitmqAccessCredentialInput struct {
	Name           string   `json:"name"`
	Description    string   `json:"description,omitempty"`
	Tags           []Tag    `json:"tags,omitempty"`
	DeploymentIDs  []string `json:"deployment_ids"`
	SecretStoreID  string   `json:"secret_store_id,omitempty"`
	Host           string   `json:"host"`
	Port           int      `json:"port,omitempty"`
	ManagementPort int      `json:"management_port,omitempty"`
	Username       string   `json:"username,omitempty"`
	Password       string   `json:"password"`
	Vhost          string   `json:"vhost,omitempty"`
	TLS            bool     `json:"tls,omitempty"`
	TLSCA          string   `json:"tls_ca,omitempty"`
	AutoRotateRoot bool     `json:"auto_rotate_root"`
}

type UpdateRabbitmqAccessCredentialInput struct {
	Name           *string              `json:"name,omitempty"`
	Description    *string              `json:"description,omitempty"`
	Tags           *[]Tag               `json:"tags,omitempty"`
	SecretStoreID  *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Host           *string              `json:"host,omitempty"`
	Port           *int                 `json:"port,omitempty"`
	ManagementPort *int                 `json:"management_port,omitempty"`
	Username       *string              `json:"username,omitempty"`
	Password       *string              `json:"password,omitempty"`
	Vhost          *string              `json:"vhost,omitempty"`
	TLS            *bool                `json:"tls,omitempty"`
	TLSCA          *string              `json:"tls_ca,omitempty"`
	AutoRotateRoot *bool                `json:"auto_rotate_root,omitempty"`
}

func CreateRabbitmqAccessCredential(ctx context.Context, c *Client, input *CreateRabbitmqAccessCredentialInput) (*RabbitmqAccessCredential, error) {
	path := accessCredentialsEndpoint + "/rabbitmq"
	var resp RabbitmqAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetRabbitmqAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetRabbitmqAccessCredential(ctx context.Context, c *Client, id string) (*RabbitmqAccessCredential, error) {
	path := fmt.Sprintf("%s/rabbitmq/%s", accessCredentialsEndpoint, id)
	var resp RabbitmqAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateRabbitmqAccessCredential(ctx context.Context, c *Client, id string, input *UpdateRabbitmqAccessCredentialInput) (*RabbitmqAccessCredential, error) {
	path := fmt.Sprintf("%s/rabbitmq/%s", accessCredentialsEndpoint, id)
	var resp RabbitmqAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetRabbitmqAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r RabbitmqAccessCredential) statusFields() (string, string) {
	return r.Status, r.StatusDetail
}

// GCP SA

type GCPSAAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateGCPSAAccessCredentialInput struct {
	Name              string   `json:"name"`
	Description       string   `json:"description,omitempty"`
	Tags              []Tag    `json:"tags,omitempty"`
	DeploymentIDs     []string `json:"deployment_ids"`
	SecretStoreID     string   `json:"secret_store_id,omitempty"`
	ServiceAccountKey string   `json:"service_account_key,omitempty"`
}

type UpdateGCPSAAccessCredentialInput struct {
	Name              *string              `json:"name,omitempty"`
	Description       *string              `json:"description,omitempty"`
	Tags              *[]Tag               `json:"tags,omitempty"`
	SecretStoreID     *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	ServiceAccountKey *string              `json:"service_account_key,omitempty"`
}

func CreateGCPSAAccessCredential(ctx context.Context, c *Client, input *CreateGCPSAAccessCredentialInput) (*GCPSAAccessCredential, error) {
	path := accessCredentialsEndpoint + "/gcp_sa"
	var resp GCPSAAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetGCPSAAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGCPSAAccessCredential(ctx context.Context, c *Client, id string) (*GCPSAAccessCredential, error) {
	path := fmt.Sprintf("%s/gcp_sa/%s", accessCredentialsEndpoint, id)
	var resp GCPSAAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGCPSAAccessCredential(ctx context.Context, c *Client, id string, input *UpdateGCPSAAccessCredentialInput) (*GCPSAAccessCredential, error) {
	path := fmt.Sprintf("%s/gcp_sa/%s", accessCredentialsEndpoint, id)
	var resp GCPSAAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetGCPSAAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (g GCPSAAccessCredential) statusFields() (string, string) {
	return g.Status, g.StatusDetail
}

// Azure App

type AzureAppAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	TenantID      string               `json:"tenant_id,omitempty"`
	ClientID      string               `json:"client_id,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateAzureAppAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	TenantID      string   `json:"tenant_id"`
	ClientID      string   `json:"client_id"`
	ClientSecret  string   `json:"client_secret"`
}

type UpdateAzureAppAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	TenantID      *string              `json:"tenant_id,omitempty"`
	ClientID      *string              `json:"client_id,omitempty"`
	ClientSecret  *string              `json:"client_secret,omitempty"`
}

func CreateAzureAppAccessCredential(ctx context.Context, c *Client, input *CreateAzureAppAccessCredentialInput) (*AzureAppAccessCredential, error) {
	path := accessCredentialsEndpoint + "/azure_app"
	var resp AzureAppAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetAzureAppAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetAzureAppAccessCredential(ctx context.Context, c *Client, id string) (*AzureAppAccessCredential, error) {
	path := fmt.Sprintf("%s/azure_app/%s", accessCredentialsEndpoint, id)
	var resp AzureAppAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateAzureAppAccessCredential(ctx context.Context, c *Client, id string, input *UpdateAzureAppAccessCredentialInput) (*AzureAppAccessCredential, error) {
	path := fmt.Sprintf("%s/azure_app/%s", accessCredentialsEndpoint, id)
	var resp AzureAppAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetAzureAppAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (a AzureAppAccessCredential) statusFields() (string, string) {
	return a.Status, a.StatusDetail
}

// AWS Access Key

type AWSAccessKeyAccessCredential struct {
	ID                 string               `json:"id,omitempty"`
	Name               string               `json:"name"`
	Description        string               `json:"description,omitempty"`
	Tags               []Tag                `json:"tags,omitempty"`
	Type               AccessCredentialType `json:"type"`
	Kind               string               `json:"kind,omitempty"`
	DeploymentIDs      []string             `json:"deployment_ids"`
	SecretStoreID      string               `json:"secret_store_id,omitempty"`
	AccessKeyID        string               `json:"access_key_id,omitempty"`
	PermissionBoundary bool                 `json:"permission_boundary,omitempty"`
	Status             string               `json:"status,omitempty"`
	StatusDetail       string               `json:"status_detail,omitempty"`
}

type CreateAWSAccessKeyAccessCredentialInput struct {
	Name               string   `json:"name"`
	Description        string   `json:"description,omitempty"`
	Tags               []Tag    `json:"tags,omitempty"`
	DeploymentIDs      []string `json:"deployment_ids"`
	SecretStoreID      string   `json:"secret_store_id,omitempty"`
	AccessKeyID        string   `json:"access_key_id"`
	SecretAccessKey    string   `json:"secret_access_key"`
	PermissionBoundary bool     `json:"permission_boundary,omitempty"`
}

type UpdateAWSAccessKeyAccessCredentialInput struct {
	Name               *string              `json:"name,omitempty"`
	Description        *string              `json:"description,omitempty"`
	Tags               *[]Tag               `json:"tags,omitempty"`
	SecretStoreID      *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	AccessKeyID        *string              `json:"access_key_id,omitempty"`
	SecretAccessKey    *string              `json:"secret_access_key,omitempty"`
	PermissionBoundary *bool                `json:"permission_boundary,omitempty"`
}

func CreateAWSAccessKeyAccessCredential(ctx context.Context, c *Client, input *CreateAWSAccessKeyAccessCredentialInput) (*AWSAccessKeyAccessCredential, error) {
	path := accessCredentialsEndpoint + "/aws_access_key"
	var resp AWSAccessKeyAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetAWSAccessKeyAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetAWSAccessKeyAccessCredential(ctx context.Context, c *Client, id string) (*AWSAccessKeyAccessCredential, error) {
	path := fmt.Sprintf("%s/aws_access_key/%s", accessCredentialsEndpoint, id)
	var resp AWSAccessKeyAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateAWSAccessKeyAccessCredential(ctx context.Context, c *Client, id string, input *UpdateAWSAccessKeyAccessCredentialInput) (*AWSAccessKeyAccessCredential, error) {
	path := fmt.Sprintf("%s/aws_access_key/%s", accessCredentialsEndpoint, id)
	var resp AWSAccessKeyAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetAWSAccessKeyAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (a AWSAccessKeyAccessCredential) statusFields() (string, string) {
	return a.Status, a.StatusDetail
}

// Twilio

type TwilioAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	AccountSID    string               `json:"account_sid"`
	APIKeySID     string               `json:"api_key_sid"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateTwilioAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	AccountSID    string   `json:"account_sid"`
	APIKeySID     string   `json:"api_key_sid"`
	APIKeySecret  string   `json:"api_key_secret"`
}

type UpdateTwilioAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	AccountSID    *string              `json:"account_sid,omitempty"`
	APIKeySID     *string              `json:"api_key_sid,omitempty"`
	APIKeySecret  *string              `json:"api_key_secret,omitempty"`
}

func CreateTwilioAccessCredential(ctx context.Context, c *Client, input *CreateTwilioAccessCredentialInput) (*TwilioAccessCredential, error) {
	path := accessCredentialsEndpoint + "/twilio"
	var resp TwilioAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetTwilioAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetTwilioAccessCredential(ctx context.Context, c *Client, id string) (*TwilioAccessCredential, error) {
	path := fmt.Sprintf("%s/twilio/%s", accessCredentialsEndpoint, id)
	var resp TwilioAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateTwilioAccessCredential(ctx context.Context, c *Client, id string, input *UpdateTwilioAccessCredentialInput) (*TwilioAccessCredential, error) {
	path := fmt.Sprintf("%s/twilio/%s", accessCredentialsEndpoint, id)
	var resp TwilioAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetTwilioAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (t TwilioAccessCredential) statusFields() (string, string) {
	return t.Status, t.StatusDetail
}

// Snowflake

type SnowflakeAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Account       string               `json:"account,omitempty"`
	Warehouse     string               `json:"warehouse,omitempty"`
	Database      string               `json:"database,omitempty"`
	Schema        string               `json:"schema,omitempty"`
	Role          string               `json:"role,omitempty"`
	Username      string               `json:"username,omitempty"`
	AuthMethod    string               `json:"auth_method,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateSnowflakeAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	Account       string   `json:"account"`
	Warehouse     string   `json:"warehouse"`
	Database      string   `json:"database"`
	Schema        string   `json:"schema,omitempty"`
	Role          string   `json:"role,omitempty"`
	Username      string   `json:"username"`
	Password      string   `json:"password,omitempty"`
	PrivateKey    string   `json:"private_key,omitempty"`
	AuthMethod    string   `json:"auth_method"`
}

type UpdateSnowflakeAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Account       *string              `json:"account,omitempty"`
	Warehouse     *string              `json:"warehouse,omitempty"`
	Database      *string              `json:"database,omitempty"`
	Schema        *string              `json:"schema,omitempty"`
	Role          *string              `json:"role,omitempty"`
	Username      *string              `json:"username,omitempty"`
	Password      *string              `json:"password,omitempty"`
	PrivateKey    *string              `json:"private_key,omitempty"`
	AuthMethod    *string              `json:"auth_method,omitempty"`
}

func CreateSnowflakeAccessCredential(ctx context.Context, c *Client, input *CreateSnowflakeAccessCredentialInput) (*SnowflakeAccessCredential, error) {
	path := accessCredentialsEndpoint + "/snowflake"
	var resp SnowflakeAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetSnowflakeAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetSnowflakeAccessCredential(ctx context.Context, c *Client, id string) (*SnowflakeAccessCredential, error) {
	path := fmt.Sprintf("%s/snowflake/%s", accessCredentialsEndpoint, id)
	var resp SnowflakeAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateSnowflakeAccessCredential(ctx context.Context, c *Client, id string, input *UpdateSnowflakeAccessCredentialInput) (*SnowflakeAccessCredential, error) {
	path := fmt.Sprintf("%s/snowflake/%s", accessCredentialsEndpoint, id)
	var resp SnowflakeAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetSnowflakeAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s SnowflakeAccessCredential) statusFields() (string, string) {
	return s.Status, s.StatusDetail
}

// AWS WIF

type AwsWifAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Audience      string               `json:"audience,omitempty"`
	IssuerURL     string               `json:"issuer_url,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateAwsWifAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
}

type UpdateAwsWifAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids,omitempty"`
}

func CreateAwsWifAccessCredential(ctx context.Context, c *Client, input *CreateAwsWifAccessCredentialInput) (*AwsWifAccessCredential, error) {
	path := accessCredentialsEndpoint + "/aws_wif"
	var resp AwsWifAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetAwsWifAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetAwsWifAccessCredential(ctx context.Context, c *Client, id string) (*AwsWifAccessCredential, error) {
	path := fmt.Sprintf("%s/aws_wif/%s", accessCredentialsEndpoint, id)
	var resp AwsWifAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateAwsWifAccessCredential(ctx context.Context, c *Client, id string, input *UpdateAwsWifAccessCredentialInput) (*AwsWifAccessCredential, error) {
	path := fmt.Sprintf("%s/aws_wif/%s", accessCredentialsEndpoint, id)
	var resp AwsWifAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetAwsWifAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (a AwsWifAccessCredential) statusFields() (string, string) {
	return a.Status, a.StatusDetail
}

// Gitlab

type GitlabAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	BaseURL       string               `json:"base_url"`
	ResourceType  string               `json:"resource_type"`
	ResourceID    string               `json:"resource_id"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateGitlabAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	Token         string   `json:"token"`
	BaseURL       string   `json:"base_url"`
	ResourceType  string   `json:"resource_type"`
	ResourceID    string   `json:"resource_id"`
}

type UpdateGitlabAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Token         *string              `json:"token,omitempty"`
	BaseURL       *string              `json:"base_url,omitempty"`
	ResourceType  *string              `json:"resource_type,omitempty"`
	ResourceID    *string              `json:"resource_id,omitempty"`
}

func CreateGitlabAccessCredential(ctx context.Context, c *Client, input *CreateGitlabAccessCredentialInput) (*GitlabAccessCredential, error) {
	path := accessCredentialsEndpoint + "/gitlab"
	var resp GitlabAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetGitlabAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGitlabAccessCredential(ctx context.Context, c *Client, id string) (*GitlabAccessCredential, error) {
	path := fmt.Sprintf("%s/gitlab/%s", accessCredentialsEndpoint, id)
	var resp GitlabAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGitlabAccessCredential(ctx context.Context, c *Client, id string, input *UpdateGitlabAccessCredentialInput) (*GitlabAccessCredential, error) {
	path := fmt.Sprintf("%s/gitlab/%s", accessCredentialsEndpoint, id)
	var resp GitlabAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetGitlabAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (g GitlabAccessCredential) statusFields() (string, string) {
	return g.Status, g.StatusDetail
}

// GCP WIF

type GcpWifAccessCredential struct {
	ID                 string               `json:"id,omitempty"`
	Name               string               `json:"name"`
	Description        string               `json:"description,omitempty"`
	Tags               []Tag                `json:"tags,omitempty"`
	Type               AccessCredentialType `json:"type"`
	Kind               string               `json:"kind,omitempty"`
	DeploymentIDs      []string             `json:"deployment_ids"`
	SecretStoreID      string               `json:"secret_store_id,omitempty"`
	ProjectNumber      string               `json:"project_number,omitempty"`
	PoolID             string               `json:"pool_id,omitempty"`
	WorkloadProviderID string               `json:"workload_provider_id,omitempty"`
	Audience           string               `json:"audience,omitempty"`
	IssuerURL          string               `json:"issuer_url,omitempty"`
	Status             string               `json:"status,omitempty"`
	StatusDetail       string               `json:"status_detail,omitempty"`
}

type CreateGcpWifAccessCredentialInput struct {
	Name               string   `json:"name"`
	Description        string   `json:"description,omitempty"`
	Tags               []Tag    `json:"tags,omitempty"`
	DeploymentIDs      []string `json:"deployment_ids"`
	SecretStoreID      string   `json:"secret_store_id,omitempty"`
	ProjectNumber      string   `json:"project_number"`
	PoolID             string   `json:"pool_id"`
	WorkloadProviderID string   `json:"workload_provider_id"`
	Audience           string   `json:"audience,omitempty"`
}

type UpdateGcpWifAccessCredentialInput struct {
	Name               *string              `json:"name,omitempty"`
	Description        *string              `json:"description,omitempty"`
	Tags               *[]Tag               `json:"tags,omitempty"`
	SecretStoreID      *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	DeploymentIDs      []string             `json:"deployment_ids,omitempty"`
	ProjectNumber      *string              `json:"project_number,omitempty"`
	PoolID             *string              `json:"pool_id,omitempty"`
	WorkloadProviderID *string              `json:"workload_provider_id,omitempty"`
	Audience           *string              `json:"audience,omitempty"`
}

func CreateGcpWifAccessCredential(ctx context.Context, c *Client, input *CreateGcpWifAccessCredentialInput) (*GcpWifAccessCredential, error) {
	path := accessCredentialsEndpoint + "/gcp_wif"
	var resp GcpWifAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetGcpWifAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGcpWifAccessCredential(ctx context.Context, c *Client, id string) (*GcpWifAccessCredential, error) {
	path := fmt.Sprintf("%s/gcp_wif/%s", accessCredentialsEndpoint, id)
	var resp GcpWifAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGcpWifAccessCredential(ctx context.Context, c *Client, id string, input *UpdateGcpWifAccessCredentialInput) (*GcpWifAccessCredential, error) {
	path := fmt.Sprintf("%s/gcp_wif/%s", accessCredentialsEndpoint, id)
	var resp GcpWifAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetGcpWifAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (g GcpWifAccessCredential) statusFields() (string, string) {
	return g.Status, g.StatusDetail
}

// Azure WIF

type AzureWifAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Audience      string               `json:"audience,omitempty"`
	IssuerURL     string               `json:"issuer_url,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateAzureWifAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
}

type UpdateAzureWifAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids,omitempty"`
}

func CreateAzureWifAccessCredential(ctx context.Context, c *Client, input *CreateAzureWifAccessCredentialInput) (*AzureWifAccessCredential, error) {
	path := accessCredentialsEndpoint + "/azure_wif"
	var resp AzureWifAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetAzureWifAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetAzureWifAccessCredential(ctx context.Context, c *Client, id string) (*AzureWifAccessCredential, error) {
	path := fmt.Sprintf("%s/azure_wif/%s", accessCredentialsEndpoint, id)
	var resp AzureWifAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateAzureWifAccessCredential(ctx context.Context, c *Client, id string, input *UpdateAzureWifAccessCredentialInput) (*AzureWifAccessCredential, error) {
	path := fmt.Sprintf("%s/azure_wif/%s", accessCredentialsEndpoint, id)
	var resp AzureWifAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetAzureWifAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (a AzureWifAccessCredential) statusFields() (string, string) {
	return a.Status, a.StatusDetail
}

// Datadog

type DatadogAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Site          string               `json:"site,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateDatadogAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	APIKey        string   `json:"api_key"`
	AppKey        string   `json:"app_key,omitempty"`
	Site          string   `json:"site,omitempty"`
}

type UpdateDatadogAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	APIKey        *string              `json:"api_key,omitempty"`
	AppKey        *string              `json:"app_key,omitempty"`
	Site          *string              `json:"site,omitempty"`
}

func CreateDatadogAccessCredential(ctx context.Context, c *Client, input *CreateDatadogAccessCredentialInput) (*DatadogAccessCredential, error) {
	path := accessCredentialsEndpoint + "/datadog"
	var resp DatadogAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetDatadogAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetDatadogAccessCredential(ctx context.Context, c *Client, id string) (*DatadogAccessCredential, error) {
	path := fmt.Sprintf("%s/datadog/%s", accessCredentialsEndpoint, id)
	var resp DatadogAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateDatadogAccessCredential(ctx context.Context, c *Client, id string, input *UpdateDatadogAccessCredentialInput) (*DatadogAccessCredential, error) {
	path := fmt.Sprintf("%s/datadog/%s", accessCredentialsEndpoint, id)
	var resp DatadogAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetDatadogAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (d DatadogAccessCredential) statusFields() (string, string) {
	return d.Status, d.StatusDetail
}

// Salesforce

type SalesforceAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	InstanceURL   string               `json:"instance_url"`
	ClientID      string               `json:"client_id"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateSalesforceAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	InstanceURL   string   `json:"instance_url"`
	ClientID      string   `json:"client_id"`
	ClientSecret  string   `json:"client_secret"`
}

type UpdateSalesforceAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	InstanceURL   *string              `json:"instance_url,omitempty"`
	ClientID      *string              `json:"client_id,omitempty"`
	ClientSecret  *string              `json:"client_secret,omitempty"`
}

func CreateSalesforceAccessCredential(ctx context.Context, c *Client, input *CreateSalesforceAccessCredentialInput) (*SalesforceAccessCredential, error) {
	path := accessCredentialsEndpoint + "/salesforce"
	var resp SalesforceAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetSalesforceAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetSalesforceAccessCredential(ctx context.Context, c *Client, id string) (*SalesforceAccessCredential, error) {
	path := fmt.Sprintf("%s/salesforce/%s", accessCredentialsEndpoint, id)
	var resp SalesforceAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateSalesforceAccessCredential(ctx context.Context, c *Client, id string, input *UpdateSalesforceAccessCredentialInput) (*SalesforceAccessCredential, error) {
	path := fmt.Sprintf("%s/salesforce/%s", accessCredentialsEndpoint, id)
	var resp SalesforceAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetSalesforceAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s SalesforceAccessCredential) statusFields() (string, string) {
	return s.Status, s.StatusDetail
}

// SendGrid

type SendGridAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateSendGridAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	APIKey        string   `json:"api_key"`
}

type UpdateSendGridAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	APIKey        *string              `json:"api_key,omitempty"`
}

func CreateSendGridAccessCredential(ctx context.Context, c *Client, input *CreateSendGridAccessCredentialInput) (*SendGridAccessCredential, error) {
	path := accessCredentialsEndpoint + "/sendgrid"
	var resp SendGridAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetSendGridAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetSendGridAccessCredential(ctx context.Context, c *Client, id string) (*SendGridAccessCredential, error) {
	path := fmt.Sprintf("%s/sendgrid/%s", accessCredentialsEndpoint, id)
	var resp SendGridAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateSendGridAccessCredential(ctx context.Context, c *Client, id string, input *UpdateSendGridAccessCredentialInput) (*SendGridAccessCredential, error) {
	path := fmt.Sprintf("%s/sendgrid/%s", accessCredentialsEndpoint, id)
	var resp SendGridAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetSendGridAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s SendGridAccessCredential) statusFields() (string, string) {
	return s.Status, s.StatusDetail
}

// Statsig

type StatsigAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateStatsigAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	APIKey        string   `json:"api_key"`
}

type UpdateStatsigAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	APIKey        *string              `json:"api_key,omitempty"`
}

func CreateStatsigAccessCredential(ctx context.Context, c *Client, input *CreateStatsigAccessCredentialInput) (*StatsigAccessCredential, error) {
	path := accessCredentialsEndpoint + "/statsig"
	var resp StatsigAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetStatsigAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetStatsigAccessCredential(ctx context.Context, c *Client, id string) (*StatsigAccessCredential, error) {
	path := fmt.Sprintf("%s/statsig/%s", accessCredentialsEndpoint, id)
	var resp StatsigAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateStatsigAccessCredential(ctx context.Context, c *Client, id string, input *UpdateStatsigAccessCredentialInput) (*StatsigAccessCredential, error) {
	path := fmt.Sprintf("%s/statsig/%s", accessCredentialsEndpoint, id)
	var resp StatsigAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetStatsigAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (s StatsigAccessCredential) statusFields() (string, string) {
	return s.Status, s.StatusDetail
}

// Temporal Cloud

type TemporalCloudAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateTemporalCloudAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	APIKey        string   `json:"api_key"`
}

type UpdateTemporalCloudAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	APIKey        *string              `json:"api_key,omitempty"`
}

func CreateTemporalCloudAccessCredential(ctx context.Context, c *Client, input *CreateTemporalCloudAccessCredentialInput) (*TemporalCloudAccessCredential, error) {
	path := accessCredentialsEndpoint + "/temporal_cloud"
	var resp TemporalCloudAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetTemporalCloudAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetTemporalCloudAccessCredential(ctx context.Context, c *Client, id string) (*TemporalCloudAccessCredential, error) {
	path := fmt.Sprintf("%s/temporal_cloud/%s", accessCredentialsEndpoint, id)
	var resp TemporalCloudAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateTemporalCloudAccessCredential(ctx context.Context, c *Client, id string, input *UpdateTemporalCloudAccessCredentialInput) (*TemporalCloudAccessCredential, error) {
	path := fmt.Sprintf("%s/temporal_cloud/%s", accessCredentialsEndpoint, id)
	var resp TemporalCloudAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetTemporalCloudAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (t TemporalCloudAccessCredential) statusFields() (string, string) {
	return t.Status, t.StatusDetail
}

// Kafka

type KafkaAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Engine        string               `json:"engine,omitempty"`
	// Native-engine fields.
	BootstrapServers string `json:"bootstrap_servers,omitempty"`
	Username         string `json:"username,omitempty"`
	SaslMechanism    string `json:"sasl_mechanism,omitempty"`
	TLS              bool   `json:"tls,omitempty"`
	TLSCA            string `json:"tls_ca,omitempty"`
	// Aiven-engine fields.
	Project      string `json:"project,omitempty"`
	ServiceName  string `json:"service_name,omitempty"`
	Status       string `json:"status,omitempty"`
	StatusDetail string `json:"status_detail,omitempty"`
}

type CreateKafkaAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	Engine        string   `json:"engine"`
	// Native-engine fields.
	BootstrapServers string `json:"bootstrap_servers,omitempty"`
	Username         string `json:"username,omitempty"`
	SaslMechanism    string `json:"sasl_mechanism,omitempty"`
	TLS              bool   `json:"tls,omitempty"`
	TLSCA            string `json:"tls_ca,omitempty"`
	Password         string `json:"password,omitempty"`
	// Aiven-engine fields.
	Project     string `json:"project,omitempty"`
	ServiceName string `json:"service_name,omitempty"`
	Token       string `json:"token,omitempty"`
}

// UpdateKafkaAccessCredentialInput omits engine: it is immutable and ignored by
// the API on update.
type UpdateKafkaAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	// Native-engine fields.
	BootstrapServers *string `json:"bootstrap_servers,omitempty"`
	Username         *string `json:"username,omitempty"`
	SaslMechanism    *string `json:"sasl_mechanism,omitempty"`
	TLS              *bool   `json:"tls,omitempty"`
	TLSCA            *string `json:"tls_ca,omitempty"`
	Password         *string `json:"password,omitempty"`
	// Aiven-engine fields.
	Project     *string `json:"project,omitempty"`
	ServiceName *string `json:"service_name,omitempty"`
	Token       *string `json:"token,omitempty"`
}

func CreateKafkaAccessCredential(ctx context.Context, c *Client, input *CreateKafkaAccessCredentialInput) (*KafkaAccessCredential, error) {
	path := accessCredentialsEndpoint + "/kafka"
	var resp KafkaAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetKafkaAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetKafkaAccessCredential(ctx context.Context, c *Client, id string) (*KafkaAccessCredential, error) {
	path := fmt.Sprintf("%s/kafka/%s", accessCredentialsEndpoint, id)
	var resp KafkaAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateKafkaAccessCredential(ctx context.Context, c *Client, id string, input *UpdateKafkaAccessCredentialInput) (*KafkaAccessCredential, error) {
	path := fmt.Sprintf("%s/kafka/%s", accessCredentialsEndpoint, id)
	var resp KafkaAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetKafkaAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (k KafkaAccessCredential) statusFields() (string, string) {
	return k.Status, k.StatusDetail
}

// Pinot

type PinotAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Host          string               `json:"host,omitempty"`
	Port          int                  `json:"port,omitempty"`
	Username      string               `json:"username,omitempty"`
	TLS           bool                 `json:"tls,omitempty"`
	TLSCA         string               `json:"tls_ca,omitempty"`
	BrokerURL     string               `json:"broker_url,omitempty"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreatePinotAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	Host          string   `json:"host"`
	Port          int      `json:"port,omitempty"`
	Username      string   `json:"username"`
	Password      string   `json:"password"`
	TLS           bool     `json:"tls,omitempty"`
	TLSCA         string   `json:"tls_ca,omitempty"`
	BrokerURL     string   `json:"broker_url,omitempty"`
}

// BrokerURL is sent as null to unset it: midgard refuses an empty URL.
type UpdatePinotAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Host          *string              `json:"host,omitempty"`
	Port          *int                 `json:"port,omitempty"`
	Username      *string              `json:"username,omitempty"`
	Password      *string              `json:"password,omitempty"`
	TLS           *bool                `json:"tls,omitempty"`
	TLSCA         *string              `json:"tls_ca,omitempty"`
	BrokerURL     *nullableString      `json:"broker_url,omitempty"`
}

func CreatePinotAccessCredential(ctx context.Context, c *Client, input *CreatePinotAccessCredentialInput) (*PinotAccessCredential, error) {
	path := accessCredentialsEndpoint + "/pinot"
	var resp PinotAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetPinotAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetPinotAccessCredential(ctx context.Context, c *Client, id string) (*PinotAccessCredential, error) {
	path := fmt.Sprintf("%s/pinot/%s", accessCredentialsEndpoint, id)
	var resp PinotAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdatePinotAccessCredential(ctx context.Context, c *Client, id string, input *UpdatePinotAccessCredentialInput) (*PinotAccessCredential, error) {
	path := fmt.Sprintf("%s/pinot/%s", accessCredentialsEndpoint, id)
	var resp PinotAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetPinotAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (p PinotAccessCredential) statusFields() (string, string) {
	return p.Status, p.StatusDetail
}

// GitHub App

type GithubAppAccessCredential struct {
	ID             string               `json:"id,omitempty"`
	Name           string               `json:"name"`
	Description    string               `json:"description,omitempty"`
	Tags           []Tag                `json:"tags,omitempty"`
	Type           AccessCredentialType `json:"type"`
	Kind           string               `json:"kind,omitempty"`
	DeploymentIDs  []string             `json:"deployment_ids"`
	SecretStoreID  string               `json:"secret_store_id,omitempty"`
	ClientID       string               `json:"client_id"`
	InstallationID string               `json:"installation_id"`
	Status         string               `json:"status,omitempty"`
	StatusDetail   string               `json:"status_detail,omitempty"`
}

type CreateGithubAppAccessCredentialInput struct {
	Name           string   `json:"name"`
	Description    string   `json:"description,omitempty"`
	Tags           []Tag    `json:"tags,omitempty"`
	DeploymentIDs  []string `json:"deployment_ids"`
	SecretStoreID  string   `json:"secret_store_id,omitempty"`
	ClientID       string   `json:"client_id"`
	InstallationID string   `json:"installation_id"`
	PrivateKey     string   `json:"private_key"`
}

type UpdateGithubAppAccessCredentialInput struct {
	Name           *string              `json:"name,omitempty"`
	Description    *string              `json:"description,omitempty"`
	Tags           *[]Tag               `json:"tags,omitempty"`
	SecretStoreID  *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	ClientID       *string              `json:"client_id,omitempty"`
	InstallationID *string              `json:"installation_id,omitempty"`
	PrivateKey     *string              `json:"private_key,omitempty"`
}

func CreateGithubAppAccessCredential(ctx context.Context, c *Client, input *CreateGithubAppAccessCredentialInput) (*GithubAppAccessCredential, error) {
	path := accessCredentialsEndpoint + "/github_app"
	var resp GithubAppAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetGithubAppAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGithubAppAccessCredential(ctx context.Context, c *Client, id string) (*GithubAppAccessCredential, error) {
	path := fmt.Sprintf("%s/github_app/%s", accessCredentialsEndpoint, id)
	var resp GithubAppAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGithubAppAccessCredential(ctx context.Context, c *Client, id string, input *UpdateGithubAppAccessCredentialInput) (*GithubAppAccessCredential, error) {
	path := fmt.Sprintf("%s/github_app/%s", accessCredentialsEndpoint, id)
	var resp GithubAppAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetGithubAppAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (g GithubAppAccessCredential) statusFields() (string, string) {
	return g.Status, g.StatusDetail
}

// Cloudflare

type CloudflareAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	AccountID     string               `json:"account_id"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateCloudflareAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	AccountID     string   `json:"account_id"`
	APIToken      string   `json:"api_token"`
}

// UpdateCloudflareAccessCredentialInput never sends null for account_id or
// api_token: the Hush API rejects it.
type UpdateCloudflareAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	AccountID     *string              `json:"account_id,omitempty"`
	APIToken      *string              `json:"api_token,omitempty"`
}

func CreateCloudflareAccessCredential(ctx context.Context, c *Client, input *CreateCloudflareAccessCredentialInput) (*CloudflareAccessCredential, error) {
	path := accessCredentialsEndpoint + "/cloudflare"
	var resp CloudflareAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetCloudflareAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetCloudflareAccessCredential(ctx context.Context, c *Client, id string) (*CloudflareAccessCredential, error) {
	path := fmt.Sprintf("%s/cloudflare/%s", accessCredentialsEndpoint, id)
	var resp CloudflareAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateCloudflareAccessCredential(ctx context.Context, c *Client, id string, input *UpdateCloudflareAccessCredentialInput) (*CloudflareAccessCredential, error) {
	path := fmt.Sprintf("%s/cloudflare/%s", accessCredentialsEndpoint, id)
	var resp CloudflareAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetCloudflareAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r CloudflareAccessCredential) statusFields() (string, string) {
	return r.Status, r.StatusDetail
}

// Unit

type UnitAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Environment   string               `json:"environment"`
	UserID        string               `json:"user_id"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateUnitAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	Environment   string   `json:"environment"`
	APIToken      string   `json:"api_token"`
}

// UpdateUnitAccessCredentialInput never sends null for environment or
// api_token: the Hush API rejects it.
type UpdateUnitAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Environment   *string              `json:"environment,omitempty"`
	APIToken      *string              `json:"api_token,omitempty"`
}

func CreateUnitAccessCredential(ctx context.Context, c *Client, input *CreateUnitAccessCredentialInput) (*UnitAccessCredential, error) {
	path := accessCredentialsEndpoint + "/unit"
	var resp UnitAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetUnitAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetUnitAccessCredential(ctx context.Context, c *Client, id string) (*UnitAccessCredential, error) {
	path := fmt.Sprintf("%s/unit/%s", accessCredentialsEndpoint, id)
	var resp UnitAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateUnitAccessCredential(ctx context.Context, c *Client, id string, input *UpdateUnitAccessCredentialInput) (*UnitAccessCredential, error) {
	path := fmt.Sprintf("%s/unit/%s", accessCredentialsEndpoint, id)
	var resp UnitAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetUnitAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (u UnitAccessCredential) statusFields() (string, string) {
	return u.Status, u.StatusDetail
}

// Coralogix

type CoralogixAccessCredential struct {
	ID            string               `json:"id,omitempty"`
	Name          string               `json:"name"`
	Description   string               `json:"description,omitempty"`
	Tags          []Tag                `json:"tags,omitempty"`
	Type          AccessCredentialType `json:"type"`
	Kind          string               `json:"kind,omitempty"`
	DeploymentIDs []string             `json:"deployment_ids"`
	SecretStoreID string               `json:"secret_store_id,omitempty"`
	Region        string               `json:"region"`
	TeamID        string               `json:"team_id"`
	Status        string               `json:"status,omitempty"`
	StatusDetail  string               `json:"status_detail,omitempty"`
}

type CreateCoralogixAccessCredentialInput struct {
	Name          string   `json:"name"`
	Description   string   `json:"description,omitempty"`
	Tags          []Tag    `json:"tags,omitempty"`
	DeploymentIDs []string `json:"deployment_ids"`
	SecretStoreID string   `json:"secret_store_id,omitempty"`
	Region        string   `json:"region"`
	TeamID        string   `json:"team_id"`
	APIKey        string   `json:"api_key"`
}

// UpdateCoralogixAccessCredentialInput never sends null for region, team_id or
// api_key: the Hush API rejects it.
type UpdateCoralogixAccessCredentialInput struct {
	Name          *string              `json:"name,omitempty"`
	Description   *string              `json:"description,omitempty"`
	Tags          *[]Tag               `json:"tags,omitempty"`
	SecretStoreID *secretStoreIDUpdate `json:"secret_store_id,omitempty"`
	Region        *string              `json:"region,omitempty"`
	TeamID        *string              `json:"team_id,omitempty"`
	APIKey        *string              `json:"api_key,omitempty"`
}

func CreateCoralogixAccessCredential(ctx context.Context, c *Client, input *CreateCoralogixAccessCredentialInput) (*CoralogixAccessCredential, error) {
	path := accessCredentialsEndpoint + "/coralogix"
	var resp CoralogixAccessCredential
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, resp.ID, GetCoralogixAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetCoralogixAccessCredential(ctx context.Context, c *Client, id string) (*CoralogixAccessCredential, error) {
	path := fmt.Sprintf("%s/coralogix/%s", accessCredentialsEndpoint, id)
	var resp CoralogixAccessCredential
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateCoralogixAccessCredential(ctx context.Context, c *Client, id string, input *UpdateCoralogixAccessCredentialInput) (*CoralogixAccessCredential, error) {
	path := fmt.Sprintf("%s/coralogix/%s", accessCredentialsEndpoint, id)
	var resp CoralogixAccessCredential
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetCoralogixAccessCredential); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r CoralogixAccessCredential) statusFields() (string, string) {
	return r.Status, r.StatusDetail
}
