package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const accessPrivilegesEndpoint = "/v1/access_privileges"

type AccessPrivilege struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func GetAccessPrivilege(ctx context.Context, c *Client, id string) (*AccessPrivilege, error) {
	var resp AccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("%s/%s", accessPrivilegesEndpoint, id), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Postgres

type PostgresGrant struct {
	Privileges  []string `json:"privileges"`
	ObjectType  string   `json:"object_type"`
	ObjectNames []string `json:"object_names,omitempty"`
	ColumnNames []string `json:"column_names,omitempty"`
	AllInSchema bool     `json:"all_in_schema,omitempty"`
}

type PostgresAccessPrivilege struct {
	ID          string          `json:"id,omitempty"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Type        string          `json:"type,omitempty"`
	Grants      []PostgresGrant `json:"grants"`
}

type CreatePostgresAccessPrivilegeInput struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Grants      []PostgresGrant `json:"grants"`
}

type UpdatePostgresAccessPrivilegeInput struct {
	Name        *string          `json:"name,omitempty"`
	Description *string          `json:"description,omitempty"`
	Grants      *[]PostgresGrant `json:"grants,omitempty"`
}

func CreatePostgresAccessPrivilege(ctx context.Context, c *Client, input *CreatePostgresAccessPrivilegeInput) (*PostgresAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/postgres"
	var resp PostgresAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetPostgresAccessPrivilege(ctx context.Context, c *Client, id string) (*PostgresAccessPrivilege, error) {
	path := fmt.Sprintf("%s/postgres/%s", accessPrivilegesEndpoint, id)
	var resp PostgresAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdatePostgresAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdatePostgresAccessPrivilegeInput) (*PostgresAccessPrivilege, error) {
	path := fmt.Sprintf("%s/postgres/%s", accessPrivilegesEndpoint, id)
	var resp PostgresAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MongoDB

type MongoDBGrant struct {
	Privileges    []string `json:"privileges"`
	ResourceType  string   `json:"resource_type"`
	ResourceNames []string `json:"resource_names,omitempty"`
	AllDatabases  bool     `json:"all_databases,omitempty"`
}

type MongoDBAccessPrivilege struct {
	ID          string         `json:"id,omitempty"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Type        string         `json:"type,omitempty"`
	Grants      []MongoDBGrant `json:"grants"`
}

type CreateMongoDBAccessPrivilegeInput struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Grants      []MongoDBGrant `json:"grants"`
}

type UpdateMongoDBAccessPrivilegeInput struct {
	Name        *string         `json:"name,omitempty"`
	Description *string         `json:"description,omitempty"`
	Grants      *[]MongoDBGrant `json:"grants,omitempty"`
}

func CreateMongoDBAccessPrivilege(ctx context.Context, c *Client, input *CreateMongoDBAccessPrivilegeInput) (*MongoDBAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/mongodb"
	var resp MongoDBAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetMongoDBAccessPrivilege(ctx context.Context, c *Client, id string) (*MongoDBAccessPrivilege, error) {
	path := fmt.Sprintf("%s/mongodb/%s", accessPrivilegesEndpoint, id)
	var resp MongoDBAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateMongoDBAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateMongoDBAccessPrivilegeInput) (*MongoDBAccessPrivilege, error) {
	path := fmt.Sprintf("%s/mongodb/%s", accessPrivilegesEndpoint, id)
	var resp MongoDBAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MySQL

type MySQLGrant struct {
	Privileges    []string `json:"privileges"`
	ResourceType  string   `json:"resource_type"`
	ResourceNames []string `json:"resource_names,omitempty"`
}

type MySQLAccessPrivilege struct {
	ID          string       `json:"id,omitempty"`
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Type        string       `json:"type,omitempty"`
	Grants      []MySQLGrant `json:"grants"`
}

type CreateMySQLAccessPrivilegeInput struct {
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Grants      []MySQLGrant `json:"grants"`
}

type UpdateMySQLAccessPrivilegeInput struct {
	Name        *string       `json:"name,omitempty"`
	Description *string       `json:"description,omitempty"`
	Grants      *[]MySQLGrant `json:"grants,omitempty"`
}

func CreateMySQLAccessPrivilege(ctx context.Context, c *Client, input *CreateMySQLAccessPrivilegeInput) (*MySQLAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/mysql"
	var resp MySQLAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetMySQLAccessPrivilege(ctx context.Context, c *Client, id string) (*MySQLAccessPrivilege, error) {
	path := fmt.Sprintf("%s/mysql/%s", accessPrivilegesEndpoint, id)
	var resp MySQLAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateMySQLAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateMySQLAccessPrivilegeInput) (*MySQLAccessPrivilege, error) {
	path := fmt.Sprintf("%s/mysql/%s", accessPrivilegesEndpoint, id)
	var resp MySQLAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// OpenAI

type OpenAIPermission struct {
	Name  string `json:"name"`
	Level string `json:"level"`
}

type OpenAIAccessPrivilege struct {
	ID             string             `json:"id,omitempty"`
	Name           string             `json:"name"`
	Description    string             `json:"description,omitempty"`
	Type           string             `json:"type,omitempty"`
	PermissionType string             `json:"permission_type"`
	Permissions    []OpenAIPermission `json:"permissions,omitempty"`
}

type CreateOpenAIAccessPrivilegeInput struct {
	Name           string             `json:"name"`
	Description    string             `json:"description,omitempty"`
	PermissionType string             `json:"permission_type"`
	Permissions    []OpenAIPermission `json:"permissions,omitempty"`
}

type UpdateOpenAIAccessPrivilegeInput struct {
	Name           *string             `json:"name,omitempty"`
	Description    *string             `json:"description,omitempty"`
	PermissionType *string             `json:"permission_type,omitempty"`
	Permissions    *[]OpenAIPermission `json:"permissions,omitempty"`
}

func CreateOpenAIAccessPrivilege(ctx context.Context, c *Client, input *CreateOpenAIAccessPrivilegeInput) (*OpenAIAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/openai"
	var resp OpenAIAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetOpenAIAccessPrivilege(ctx context.Context, c *Client, id string) (*OpenAIAccessPrivilege, error) {
	path := fmt.Sprintf("%s/openai/%s", accessPrivilegesEndpoint, id)
	var resp OpenAIAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateOpenAIAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateOpenAIAccessPrivilegeInput) (*OpenAIAccessPrivilege, error) {
	path := fmt.Sprintf("%s/openai/%s", accessPrivilegesEndpoint, id)
	var resp OpenAIAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Grok

type GrokAccessPrivilege struct {
	ID          string   `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	Endpoints   []string `json:"endpoints,omitempty"`
	Models      []string `json:"models,omitempty"`
}

type CreateGrokAccessPrivilegeInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Endpoints   []string `json:"endpoints,omitempty"`
	Models      []string `json:"models,omitempty"`
}

type UpdateGrokAccessPrivilegeInput struct {
	Name        *string   `json:"name,omitempty"`
	Description *string   `json:"description,omitempty"`
	Endpoints   *[]string `json:"endpoints,omitempty"`
	Models      *[]string `json:"models,omitempty"`
}

func CreateGrokAccessPrivilege(ctx context.Context, c *Client, input *CreateGrokAccessPrivilegeInput) (*GrokAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/grok"
	var resp GrokAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGrokAccessPrivilege(ctx context.Context, c *Client, id string) (*GrokAccessPrivilege, error) {
	path := fmt.Sprintf("%s/grok/%s", accessPrivilegesEndpoint, id)
	var resp GrokAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGrokAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateGrokAccessPrivilegeInput) (*GrokAccessPrivilege, error) {
	path := fmt.Sprintf("%s/grok/%s", accessPrivilegesEndpoint, id)
	var resp GrokAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Redis

type RedisGrant struct {
	Type   string `json:"type"`
	Action string `json:"action"`
	Name   string `json:"name"`
}

type RedisAccessPrivilege struct {
	ID          string       `json:"id,omitempty"`
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Type        string       `json:"type,omitempty"`
	Grants      []RedisGrant `json:"grants"`
	Keys        []string     `json:"keys"`
	Channels    []string     `json:"channels,omitempty"`
}

type CreateRedisAccessPrivilegeInput struct {
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Grants      []RedisGrant `json:"grants"`
	Keys        []string     `json:"keys"`
	Channels    []string     `json:"channels,omitempty"`
}

type UpdateRedisAccessPrivilegeInput struct {
	Name        *string       `json:"name,omitempty"`
	Description *string       `json:"description,omitempty"`
	Grants      *[]RedisGrant `json:"grants,omitempty"`
	Keys        *[]string     `json:"keys,omitempty"`
	Channels    *[]string     `json:"channels,omitempty"`
}

func CreateRedisAccessPrivilege(ctx context.Context, c *Client, input *CreateRedisAccessPrivilegeInput) (*RedisAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/redis"
	var resp RedisAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetRedisAccessPrivilege(ctx context.Context, c *Client, id string) (*RedisAccessPrivilege, error) {
	path := fmt.Sprintf("%s/redis/%s", accessPrivilegesEndpoint, id)
	var resp RedisAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateRedisAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateRedisAccessPrivilegeInput) (*RedisAccessPrivilege, error) {
	path := fmt.Sprintf("%s/redis/%s", accessPrivilegesEndpoint, id)
	var resp RedisAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Apigee

type ApigeeAppConfig struct {
	DisplayName string `json:"display_name"`
}

type ApigeeAccessPrivilege struct {
	ID             string           `json:"id,omitempty"`
	Name           string           `json:"name"`
	Description    string           `json:"description,omitempty"`
	Type           string           `json:"type"`
	DeveloperEmail string           `json:"developer_email"`
	ProjectID      string           `json:"project_id"`
	APIProducts    []string         `json:"api_products"`
	AppName        *string          `json:"app_name,omitempty"`
	AppConfig      *ApigeeAppConfig `json:"app_config,omitempty"`
}

type CreateApigeeAccessPrivilegeInput struct {
	Name           string           `json:"name"`
	Description    string           `json:"description,omitempty"`
	DeveloperEmail string           `json:"developer_email"`
	ProjectID      string           `json:"project_id"`
	APIProducts    []string         `json:"api_products"`
	AppName        *string          `json:"app_name,omitempty"`
	AppConfig      *ApigeeAppConfig `json:"app_config,omitempty"`
}

type UpdateApigeeAccessPrivilegeInput struct {
	Name           *string          `json:"name,omitempty"`
	Description    *string          `json:"description,omitempty"`
	DeveloperEmail *string          `json:"developer_email,omitempty"`
	ProjectID      *string          `json:"project_id,omitempty"`
	APIProducts    *[]string        `json:"api_products,omitempty"`
	AppName        *string          `json:"app_name,omitempty"`
	AppConfig      *ApigeeAppConfig `json:"app_config,omitempty"`
}

func CreateApigeeAccessPrivilege(ctx context.Context, c *Client, input *CreateApigeeAccessPrivilegeInput) (*ApigeeAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/apigee"
	var resp ApigeeAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetApigeeAccessPrivilege(ctx context.Context, c *Client, id string) (*ApigeeAccessPrivilege, error) {
	path := fmt.Sprintf("%s/apigee/%s", accessPrivilegesEndpoint, id)
	var resp ApigeeAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateApigeeAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateApigeeAccessPrivilegeInput) (*ApigeeAccessPrivilege, error) {
	path := fmt.Sprintf("%s/apigee/%s", accessPrivilegesEndpoint, id)
	var resp ApigeeAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Elasticsearch

type ElasticsearchIndexPrivilege struct {
	Names      []string `json:"names"`
	Privileges []string `json:"privileges"`
}

type ElasticsearchGrant struct {
	Cluster []string                      `json:"cluster,omitempty"`
	Indices []ElasticsearchIndexPrivilege `json:"indices,omitempty"`
}

type ElasticsearchAccessPrivilege struct {
	ID          string             `json:"id,omitempty"`
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Type        string             `json:"type,omitempty"`
	Grant       ElasticsearchGrant `json:"grant"`
}

type CreateElasticsearchAccessPrivilegeInput struct {
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Grant       ElasticsearchGrant `json:"grant"`
}

type UpdateElasticsearchAccessPrivilegeInput struct {
	Name        *string             `json:"name,omitempty"`
	Description *string             `json:"description,omitempty"`
	Grant       *ElasticsearchGrant `json:"grant,omitempty"`
}

func CreateElasticsearchAccessPrivilege(ctx context.Context, c *Client, input *CreateElasticsearchAccessPrivilegeInput) (*ElasticsearchAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/elasticsearch"
	var resp ElasticsearchAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetElasticsearchAccessPrivilege(ctx context.Context, c *Client, id string) (*ElasticsearchAccessPrivilege, error) {
	path := fmt.Sprintf("%s/elasticsearch/%s", accessPrivilegesEndpoint, id)
	var resp ElasticsearchAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateElasticsearchAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateElasticsearchAccessPrivilegeInput) (*ElasticsearchAccessPrivilege, error) {
	path := fmt.Sprintf("%s/elasticsearch/%s", accessPrivilegesEndpoint, id)
	var resp ElasticsearchAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RabbitMQ

type RabbitmqPermissionEntry struct {
	Vhost     string `json:"vhost"`
	Configure string `json:"configure"`
	Write     string `json:"write"`
	Read      string `json:"read"`
}

type RabbitmqAccessPrivilege struct {
	ID          string                    `json:"id,omitempty"`
	Name        string                    `json:"name"`
	Description string                    `json:"description,omitempty"`
	Type        string                    `json:"type,omitempty"`
	Permissions []RabbitmqPermissionEntry `json:"permissions"`
	Tags        []string                  `json:"tags,omitempty"`
}

type CreateRabbitmqAccessPrivilegeInput struct {
	Name        string                    `json:"name"`
	Description string                    `json:"description,omitempty"`
	Permissions []RabbitmqPermissionEntry `json:"permissions"`
	Tags        []string                  `json:"tags,omitempty"`
}

type UpdateRabbitmqAccessPrivilegeInput struct {
	Name        *string                    `json:"name,omitempty"`
	Description *string                    `json:"description,omitempty"`
	Permissions *[]RabbitmqPermissionEntry `json:"permissions,omitempty"`
	Tags        *[]string                  `json:"tags,omitempty"`
}

func CreateRabbitmqAccessPrivilege(ctx context.Context, c *Client, input *CreateRabbitmqAccessPrivilegeInput) (*RabbitmqAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/rabbitmq"
	var resp RabbitmqAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetRabbitmqAccessPrivilege(ctx context.Context, c *Client, id string) (*RabbitmqAccessPrivilege, error) {
	path := fmt.Sprintf("%s/rabbitmq/%s", accessPrivilegesEndpoint, id)
	var resp RabbitmqAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateRabbitmqAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateRabbitmqAccessPrivilegeInput) (*RabbitmqAccessPrivilege, error) {
	path := fmt.Sprintf("%s/rabbitmq/%s", accessPrivilegesEndpoint, id)
	var resp RabbitmqAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GCP SA

type GCPSaConf struct {
	DisplayName string   `json:"display_name"`
	Roles       []string `json:"roles"`
}

type GCPSAAccessPrivilege struct {
	ID          string     `json:"id,omitempty"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Type        string     `json:"type,omitempty"`
	ProjectID   string     `json:"project_id,omitempty"`
	SaEmail     string     `json:"sa_email,omitempty"`
	SaConf      *GCPSaConf `json:"sa_conf,omitempty"`
}

type CreateGCPSAAccessPrivilegeInput struct {
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	ProjectID   string     `json:"project_id"`
	SaEmail     string     `json:"sa_email,omitempty"`
	SaConf      *GCPSaConf `json:"sa_conf,omitempty"`
}

type UpdateGCPSAAccessPrivilegeInput struct {
	Name        *string    `json:"name,omitempty"`
	Description *string    `json:"description,omitempty"`
	ProjectID   *string    `json:"project_id,omitempty"`
	SaEmail     *string    `json:"sa_email,omitempty"`
	SaConf      *GCPSaConf `json:"sa_conf,omitempty"`
}

func CreateGCPSAAccessPrivilege(ctx context.Context, c *Client, input *CreateGCPSAAccessPrivilegeInput) (*GCPSAAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/gcp_sa"
	var resp GCPSAAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGCPSAAccessPrivilege(ctx context.Context, c *Client, id string) (*GCPSAAccessPrivilege, error) {
	path := fmt.Sprintf("%s/gcp_sa/%s", accessPrivilegesEndpoint, id)
	var resp GCPSAAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGCPSAAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateGCPSAAccessPrivilegeInput) (*GCPSAAccessPrivilege, error) {
	path := fmt.Sprintf("%s/gcp_sa/%s", accessPrivilegesEndpoint, id)
	var resp GCPSAAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Azure App

type AzureAppRole struct {
	Name  string `json:"name"`
	Scope string `json:"scope"`
}

type AzureAppConfig struct {
	DisplayName string         `json:"display_name"`
	Roles       []AzureAppRole `json:"roles,omitempty"`
}

type AzureAppAccessPrivilege struct {
	ID          string          `json:"id,omitempty"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Type        string          `json:"type,omitempty"`
	AppID       string          `json:"app_id,omitempty"`
	AppConfig   *AzureAppConfig `json:"app_config,omitempty"`
}

type CreateAzureAppAccessPrivilegeInput struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	AppID       string          `json:"app_id,omitempty"`
	AppConfig   *AzureAppConfig `json:"app_config,omitempty"`
}

type UpdateAzureAppAccessPrivilegeInput struct {
	Name        *string         `json:"name,omitempty"`
	Description *string         `json:"description,omitempty"`
	AppID       *string         `json:"app_id,omitempty"`
	AppConfig   *AzureAppConfig `json:"app_config,omitempty"`
}

func CreateAzureAppAccessPrivilege(ctx context.Context, c *Client, input *CreateAzureAppAccessPrivilegeInput) (*AzureAppAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/azure_app"
	var resp AzureAppAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetAzureAppAccessPrivilege(ctx context.Context, c *Client, id string) (*AzureAppAccessPrivilege, error) {
	path := fmt.Sprintf("%s/azure_app/%s", accessPrivilegesEndpoint, id)
	var resp AzureAppAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateAzureAppAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateAzureAppAccessPrivilegeInput) (*AzureAppAccessPrivilege, error) {
	path := fmt.Sprintf("%s/azure_app/%s", accessPrivilegesEndpoint, id)
	var resp AzureAppAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// AWS Access Key

type AWSAccessKeyAccessPrivilege struct {
	ID          string   `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	Policies    []string `json:"policies"`
}

type CreateAWSAccessKeyAccessPrivilegeInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Policies    []string `json:"policies"`
}

type UpdateAWSAccessKeyAccessPrivilegeInput struct {
	Name        *string   `json:"name,omitempty"`
	Description *string   `json:"description,omitempty"`
	Policies    *[]string `json:"policies,omitempty"`
}

func CreateAWSAccessKeyAccessPrivilege(ctx context.Context, c *Client, input *CreateAWSAccessKeyAccessPrivilegeInput) (*AWSAccessKeyAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/aws_access_key"
	var resp AWSAccessKeyAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetAWSAccessKeyAccessPrivilege(ctx context.Context, c *Client, id string) (*AWSAccessKeyAccessPrivilege, error) {
	path := fmt.Sprintf("%s/aws_access_key/%s", accessPrivilegesEndpoint, id)
	var resp AWSAccessKeyAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateAWSAccessKeyAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateAWSAccessKeyAccessPrivilegeInput) (*AWSAccessKeyAccessPrivilege, error) {
	path := fmt.Sprintf("%s/aws_access_key/%s", accessPrivilegesEndpoint, id)
	var resp AWSAccessKeyAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Twilio

type TwilioAccessPrivilege struct {
	ID             string   `json:"id,omitempty"`
	Name           string   `json:"name"`
	Description    string   `json:"description,omitempty"`
	Type           string   `json:"type,omitempty"`
	PermissionType string   `json:"permission_type"`
	Permissions    []string `json:"permissions,omitempty"`
}

type CreateTwilioAccessPrivilegeInput struct {
	Name           string   `json:"name"`
	Description    string   `json:"description,omitempty"`
	PermissionType string   `json:"permission_type"`
	Permissions    []string `json:"permissions,omitempty"`
}

type UpdateTwilioAccessPrivilegeInput struct {
	Name           *string   `json:"name,omitempty"`
	Description    *string   `json:"description,omitempty"`
	PermissionType *string   `json:"permission_type,omitempty"`
	Permissions    *[]string `json:"permissions,omitempty"`
}

func CreateTwilioAccessPrivilege(ctx context.Context, c *Client, input *CreateTwilioAccessPrivilegeInput) (*TwilioAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/twilio"
	var resp TwilioAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetTwilioAccessPrivilege(ctx context.Context, c *Client, id string) (*TwilioAccessPrivilege, error) {
	path := fmt.Sprintf("%s/twilio/%s", accessPrivilegesEndpoint, id)
	var resp TwilioAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateTwilioAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateTwilioAccessPrivilegeInput) (*TwilioAccessPrivilege, error) {
	path := fmt.Sprintf("%s/twilio/%s", accessPrivilegesEndpoint, id)
	var resp TwilioAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Datadog

type DatadogAccessPrivilege struct {
	ID          string   `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	KeyType     string   `json:"key_type"`
	Scopes      []string `json:"scopes,omitempty"`
}

type CreateDatadogAccessPrivilegeInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	KeyType     string   `json:"key_type"`
	Scopes      []string `json:"scopes,omitempty"`
}

type UpdateDatadogAccessPrivilegeInput struct {
	Name        *string   `json:"name,omitempty"`
	Description *string   `json:"description,omitempty"`
	KeyType     *string   `json:"key_type,omitempty"`
	Scopes      *[]string `json:"scopes,omitempty"`
}

func CreateDatadogAccessPrivilege(ctx context.Context, c *Client, input *CreateDatadogAccessPrivilegeInput) (*DatadogAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/datadog"
	var resp DatadogAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetDatadogAccessPrivilege(ctx context.Context, c *Client, id string) (*DatadogAccessPrivilege, error) {
	path := fmt.Sprintf("%s/datadog/%s", accessPrivilegesEndpoint, id)
	var resp DatadogAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateDatadogAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateDatadogAccessPrivilegeInput) (*DatadogAccessPrivilege, error) {
	path := fmt.Sprintf("%s/datadog/%s", accessPrivilegesEndpoint, id)
	var resp DatadogAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Snowflake

type SnowflakeGrant struct {
	Privileges    []string `json:"privileges"`
	ResourceType  string   `json:"resource_type"`
	ResourceNames []string `json:"resource_names,omitempty"`
}

type SnowflakeAccessPrivilege struct {
	ID          string           `json:"id,omitempty"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Type        string           `json:"type,omitempty"`
	Grants      []SnowflakeGrant `json:"grants"`
}

type CreateSnowflakeAccessPrivilegeInput struct {
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Grants      []SnowflakeGrant `json:"grants"`
}

type UpdateSnowflakeAccessPrivilegeInput struct {
	Name        *string           `json:"name,omitempty"`
	Description *string           `json:"description,omitempty"`
	Grants      *[]SnowflakeGrant `json:"grants,omitempty"`
}

func CreateSnowflakeAccessPrivilege(ctx context.Context, c *Client, input *CreateSnowflakeAccessPrivilegeInput) (*SnowflakeAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/snowflake"
	var resp SnowflakeAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetSnowflakeAccessPrivilege(ctx context.Context, c *Client, id string) (*SnowflakeAccessPrivilege, error) {
	path := fmt.Sprintf("%s/snowflake/%s", accessPrivilegesEndpoint, id)
	var resp SnowflakeAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateSnowflakeAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateSnowflakeAccessPrivilegeInput) (*SnowflakeAccessPrivilege, error) {
	path := fmt.Sprintf("%s/snowflake/%s", accessPrivilegesEndpoint, id)
	var resp SnowflakeAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Gitlab

type GitlabAccessPrivilege struct {
	ID          string   `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	Scopes      []string `json:"scopes"`
	AccessLevel string   `json:"access_level"`
}

type CreateGitlabAccessPrivilegeInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Scopes      []string `json:"scopes"`
	AccessLevel string   `json:"access_level"`
}

type UpdateGitlabAccessPrivilegeInput struct {
	Name        *string   `json:"name,omitempty"`
	Description *string   `json:"description,omitempty"`
	Scopes      *[]string `json:"scopes,omitempty"`
	AccessLevel *string   `json:"access_level,omitempty"`
}

func CreateGitlabAccessPrivilege(ctx context.Context, c *Client, input *CreateGitlabAccessPrivilegeInput) (*GitlabAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/gitlab"
	var resp GitlabAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGitlabAccessPrivilege(ctx context.Context, c *Client, id string) (*GitlabAccessPrivilege, error) {
	path := fmt.Sprintf("%s/gitlab/%s", accessPrivilegesEndpoint, id)
	var resp GitlabAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGitlabAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateGitlabAccessPrivilegeInput) (*GitlabAccessPrivilege, error) {
	path := fmt.Sprintf("%s/gitlab/%s", accessPrivilegesEndpoint, id)
	var resp GitlabAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Salesforce

type SalesforceAccessPrivilege struct {
	ID          string   `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	RunAsUser   string   `json:"run_as_user"`
	Scopes      []string `json:"scopes"`
}

type CreateSalesforceAccessPrivilegeInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	RunAsUser   string   `json:"run_as_user"`
	Scopes      []string `json:"scopes"`
}

type UpdateSalesforceAccessPrivilegeInput struct {
	Name        *string   `json:"name,omitempty"`
	Description *string   `json:"description,omitempty"`
	RunAsUser   *string   `json:"run_as_user,omitempty"`
	Scopes      *[]string `json:"scopes,omitempty"`
}

func CreateSalesforceAccessPrivilege(ctx context.Context, c *Client, input *CreateSalesforceAccessPrivilegeInput) (*SalesforceAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/salesforce"
	var resp SalesforceAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetSalesforceAccessPrivilege(ctx context.Context, c *Client, id string) (*SalesforceAccessPrivilege, error) {
	path := fmt.Sprintf("%s/salesforce/%s", accessPrivilegesEndpoint, id)
	var resp SalesforceAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateSalesforceAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateSalesforceAccessPrivilegeInput) (*SalesforceAccessPrivilege, error) {
	path := fmt.Sprintf("%s/salesforce/%s", accessPrivilegesEndpoint, id)
	var resp SalesforceAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SendGrid

type SendGridAccessPrivilege struct {
	ID          string   `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	Scopes      []string `json:"scopes"`
}

type CreateSendGridAccessPrivilegeInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Scopes      []string `json:"scopes"`
}

type UpdateSendGridAccessPrivilegeInput struct {
	Name        *string   `json:"name,omitempty"`
	Description *string   `json:"description,omitempty"`
	Scopes      *[]string `json:"scopes,omitempty"`
}

func CreateSendGridAccessPrivilege(ctx context.Context, c *Client, input *CreateSendGridAccessPrivilegeInput) (*SendGridAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/sendgrid"
	var resp SendGridAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetSendGridAccessPrivilege(ctx context.Context, c *Client, id string) (*SendGridAccessPrivilege, error) {
	path := fmt.Sprintf("%s/sendgrid/%s", accessPrivilegesEndpoint, id)
	var resp SendGridAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateSendGridAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateSendGridAccessPrivilegeInput) (*SendGridAccessPrivilege, error) {
	path := fmt.Sprintf("%s/sendgrid/%s", accessPrivilegesEndpoint, id)
	var resp SendGridAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Statsig

// StatsigKey is the key a privilege mints. An empty list or ID means every
// environment or target app, which midgard takes as null.
type StatsigKey struct {
	KeyType               string
	Environments          []string
	TargetAppID           string
	SecondaryTargetAppIDs []string
}

func (k StatsigKey) fields() map[string]any {
	return map[string]any{
		"key_type":                 k.KeyType,
		"environments":             nilIfEmpty(k.Environments),
		"target_app_id":            nilIfEmptyString(k.TargetAppID),
		"secondary_target_app_ids": nilIfEmpty(k.SecondaryTargetAppIDs),
	}
}

func nilIfEmpty(v []string) any {
	if len(v) == 0 {
		return nil
	}
	return v
}

func nilIfEmptyString(v string) any {
	if v == "" {
		return nil
	}
	return v
}

type StatsigAccessPrivilege struct {
	ID                    string   `json:"id,omitempty"`
	Name                  string   `json:"name"`
	Description           string   `json:"description,omitempty"`
	Type                  string   `json:"type,omitempty"`
	KeyType               string   `json:"key_type"`
	Environments          []string `json:"environments"`
	TargetAppID           string   `json:"target_app_id"`
	SecondaryTargetAppIDs []string `json:"secondary_target_app_ids"`
}

type CreateStatsigAccessPrivilegeInput struct {
	Name        string
	Description string
	Key         StatsigKey
}

func (in CreateStatsigAccessPrivilegeInput) MarshalJSON() ([]byte, error) {
	m := in.Key.fields()
	m["name"] = in.Name
	if in.Description != "" {
		m["description"] = in.Description
	}
	return json.Marshal(m)
}

// UpdateStatsigAccessPrivilegeInput sends every key field when Key is set,
// so a field left out of the configuration is cleared.
type UpdateStatsigAccessPrivilegeInput struct {
	Name        *string
	Description *string
	Key         *StatsigKey
}

func (in UpdateStatsigAccessPrivilegeInput) MarshalJSON() ([]byte, error) {
	m := map[string]any{}
	if in.Key != nil {
		m = in.Key.fields()
	}
	if in.Name != nil {
		m["name"] = *in.Name
	}
	if in.Description != nil {
		m["description"] = *in.Description
	}
	return json.Marshal(m)
}

func CreateStatsigAccessPrivilege(ctx context.Context, c *Client, input *CreateStatsigAccessPrivilegeInput) (*StatsigAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/statsig"
	var resp StatsigAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetStatsigAccessPrivilege(ctx context.Context, c *Client, id string) (*StatsigAccessPrivilege, error) {
	path := fmt.Sprintf("%s/statsig/%s", accessPrivilegesEndpoint, id)
	var resp StatsigAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateStatsigAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateStatsigAccessPrivilegeInput) (*StatsigAccessPrivilege, error) {
	path := fmt.Sprintf("%s/statsig/%s", accessPrivilegesEndpoint, id)
	var resp StatsigAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Unit

// UnitGrant is the token a privilege mints: its scopes, the source IPs it
// works from, or every address when AllSourceIPs is set, and the accounts or
// cards it reaches, or every one when Resources is empty.
type UnitGrant struct {
	Scopes       []string
	SourceIPs    []string
	AllSourceIPs bool
	Resources    []UnitResource
}

// UnitResource restricts the token to some accounts or cards.
type UnitResource struct {
	Type string   `json:"type"`
	Ids  []string `json:"ids"`
}

// fields sends the flags for every address and every resource, as the Hush
// API never reads a null list as every one.
func (g UnitGrant) fields() map[string]any {
	m := map[string]any{"scopes": g.Scopes}
	if g.AllSourceIPs {
		m["all_source_ips"] = true
		m["source_ips"] = nil
	} else {
		m["source_ips"] = g.SourceIPs
	}
	if len(g.Resources) == 0 {
		m["all_resources"] = true
		m["resources"] = nil
	} else {
		m["resources"] = g.Resources
	}
	return m
}

type UnitAccessPrivilege struct {
	ID           string         `json:"id,omitempty"`
	Name         string         `json:"name"`
	Description  string         `json:"description,omitempty"`
	Type         string         `json:"type,omitempty"`
	Scopes       []string       `json:"scopes"`
	SourceIPs    []string       `json:"source_ips"`
	AllSourceIPs bool           `json:"all_source_ips"`
	Resources    []UnitResource `json:"resources"`
	AllResources bool           `json:"all_resources"`
}

type CreateUnitAccessPrivilegeInput struct {
	Name        string
	Description string
	Grant       UnitGrant
}

func (in CreateUnitAccessPrivilegeInput) MarshalJSON() ([]byte, error) {
	m := in.Grant.fields()
	m["name"] = in.Name
	if in.Description != "" {
		m["description"] = in.Description
	}
	return json.Marshal(m)
}

// UpdateUnitAccessPrivilegeInput sends every grant field when Grant is set, so
// a switch between source_ips and all_source_ips lands in one request.
type UpdateUnitAccessPrivilegeInput struct {
	Name        *string
	Description *string
	Grant       *UnitGrant
}

func (in UpdateUnitAccessPrivilegeInput) MarshalJSON() ([]byte, error) {
	m := map[string]any{}
	if in.Grant != nil {
		m = in.Grant.fields()
	}
	if in.Name != nil {
		m["name"] = *in.Name
	}
	if in.Description != nil {
		m["description"] = *in.Description
	}
	return json.Marshal(m)
}

func CreateUnitAccessPrivilege(ctx context.Context, c *Client, input *CreateUnitAccessPrivilegeInput) (*UnitAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/unit"
	var resp UnitAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetUnitAccessPrivilege(ctx context.Context, c *Client, id string) (*UnitAccessPrivilege, error) {
	path := fmt.Sprintf("%s/unit/%s", accessPrivilegesEndpoint, id)
	var resp UnitAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateUnitAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateUnitAccessPrivilegeInput) (*UnitAccessPrivilege, error) {
	path := fmt.Sprintf("%s/unit/%s", accessPrivilegesEndpoint, id)
	var resp UnitAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Coralogix

// CoralogixGrant is what a minted key holds: Coralogix presets, permissions or
// both.
type CoralogixGrant struct {
	Presets     []string
	Permissions []string
}

// fields sends an empty list as null, which clears it: a field left out keeps
// what the Hush API stored. Both go together, so a switch between presets and
// permissions lands in one request and never leaves the privilege empty.
func (g CoralogixGrant) fields() map[string]any {
	m := map[string]any{"presets": nil, "permissions": nil}
	if len(g.Presets) > 0 {
		m["presets"] = g.Presets
	}
	if len(g.Permissions) > 0 {
		m["permissions"] = g.Permissions
	}
	return m
}

type CoralogixAccessPrivilege struct {
	ID          string   `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	Presets     []string `json:"presets"`
	Permissions []string `json:"permissions"`
}

type CreateCoralogixAccessPrivilegeInput struct {
	Name        string
	Description string
	Grant       CoralogixGrant
}

func (in CreateCoralogixAccessPrivilegeInput) MarshalJSON() ([]byte, error) {
	m := in.Grant.fields()
	m["name"] = in.Name
	if in.Description != "" {
		m["description"] = in.Description
	}
	return json.Marshal(m)
}

// UpdateCoralogixAccessPrivilegeInput sends both lists when Grant is set.
type UpdateCoralogixAccessPrivilegeInput struct {
	Name        *string
	Description *string
	Grant       *CoralogixGrant
}

func (in UpdateCoralogixAccessPrivilegeInput) MarshalJSON() ([]byte, error) {
	m := map[string]any{}
	if in.Grant != nil {
		m = in.Grant.fields()
	}
	if in.Name != nil {
		m["name"] = *in.Name
	}
	if in.Description != nil {
		m["description"] = *in.Description
	}
	return json.Marshal(m)
}

func CreateCoralogixAccessPrivilege(ctx context.Context, c *Client, input *CreateCoralogixAccessPrivilegeInput) (*CoralogixAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/coralogix"
	var resp CoralogixAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetCoralogixAccessPrivilege(ctx context.Context, c *Client, id string) (*CoralogixAccessPrivilege, error) {
	path := fmt.Sprintf("%s/coralogix/%s", accessPrivilegesEndpoint, id)
	var resp CoralogixAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateCoralogixAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateCoralogixAccessPrivilegeInput) (*CoralogixAccessPrivilege, error) {
	path := fmt.Sprintf("%s/coralogix/%s", accessPrivilegesEndpoint, id)
	var resp CoralogixAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Temporal Cloud

type TemporalCloudGrant struct {
	Namespace  string `json:"namespace"`
	Permission string `json:"permission"`
}

type TemporalCloudAccessPrivilege struct {
	ID          string               `json:"id,omitempty"`
	Name        string               `json:"name"`
	Description string               `json:"description,omitempty"`
	Type        string               `json:"type,omitempty"`
	Grants      []TemporalCloudGrant `json:"grants"`
}

type CreateTemporalCloudAccessPrivilegeInput struct {
	Name        string               `json:"name"`
	Description string               `json:"description,omitempty"`
	Grants      []TemporalCloudGrant `json:"grants"`
}

type UpdateTemporalCloudAccessPrivilegeInput struct {
	Name        *string               `json:"name,omitempty"`
	Description *string               `json:"description,omitempty"`
	Grants      *[]TemporalCloudGrant `json:"grants,omitempty"`
}

func CreateTemporalCloudAccessPrivilege(ctx context.Context, c *Client, input *CreateTemporalCloudAccessPrivilegeInput) (*TemporalCloudAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/temporal_cloud"
	var resp TemporalCloudAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetTemporalCloudAccessPrivilege(ctx context.Context, c *Client, id string) (*TemporalCloudAccessPrivilege, error) {
	path := fmt.Sprintf("%s/temporal_cloud/%s", accessPrivilegesEndpoint, id)
	var resp TemporalCloudAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateTemporalCloudAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateTemporalCloudAccessPrivilegeInput) (*TemporalCloudAccessPrivilege, error) {
	path := fmt.Sprintf("%s/temporal_cloud/%s", accessPrivilegesEndpoint, id)
	var resp TemporalCloudAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// MongoDB Atlas

type MongoDBAtlasGrant struct {
	Privileges    []string `json:"privileges"`
	ResourceType  string   `json:"resource_type"`
	ResourceNames []string `json:"resource_names,omitempty"`
	Db            string   `json:"db,omitempty"`
}

type MongoDBAtlasAccessPrivilege struct {
	ID           string              `json:"id,omitempty"`
	Name         string              `json:"name"`
	Description  string              `json:"description,omitempty"`
	Type         string              `json:"type,omitempty"`
	Grants       []MongoDBAtlasGrant `json:"grants"`
	BuiltinRoles []string            `json:"builtin_roles"`
}

type CreateMongoDBAtlasAccessPrivilegeInput struct {
	Name         string              `json:"name"`
	Description  string              `json:"description,omitempty"`
	Grants       []MongoDBAtlasGrant `json:"grants"`
	BuiltinRoles []string            `json:"builtin_roles,omitempty"`
}

type UpdateMongoDBAtlasAccessPrivilegeInput struct {
	Name         *string              `json:"name,omitempty"`
	Description  *string              `json:"description,omitempty"`
	Grants       *[]MongoDBAtlasGrant `json:"grants,omitempty"`
	BuiltinRoles *[]string            `json:"builtin_roles,omitempty"`
}

func CreateMongoDBAtlasAccessPrivilege(ctx context.Context, c *Client, input *CreateMongoDBAtlasAccessPrivilegeInput) (*MongoDBAtlasAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/mongodb_atlas"
	var resp MongoDBAtlasAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetMongoDBAtlasAccessPrivilege(ctx context.Context, c *Client, id string) (*MongoDBAtlasAccessPrivilege, error) {
	path := fmt.Sprintf("%s/mongodb_atlas/%s", accessPrivilegesEndpoint, id)
	var resp MongoDBAtlasAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateMongoDBAtlasAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateMongoDBAtlasAccessPrivilegeInput) (*MongoDBAtlasAccessPrivilege, error) {
	path := fmt.Sprintf("%s/mongodb_atlas/%s", accessPrivilegesEndpoint, id)
	var resp MongoDBAtlasAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Kafka

type KafkaAclEntry struct {
	ResourceType   string `json:"resource_type"`
	ResourceName   string `json:"resource_name"`
	PatternType    string `json:"pattern_type"`
	Operation      string `json:"operation"`
	PermissionType string `json:"permission_type"`
	Host           string `json:"host,omitempty"`
}

type KafkaAccessPrivilege struct {
	ID          string          `json:"id,omitempty"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Type        string          `json:"type,omitempty"`
	Acls        []KafkaAclEntry `json:"acls"`
}

type CreateKafkaAccessPrivilegeInput struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Acls        []KafkaAclEntry `json:"acls"`
}

type UpdateKafkaAccessPrivilegeInput struct {
	Name        *string          `json:"name,omitempty"`
	Description *string          `json:"description,omitempty"`
	Acls        *[]KafkaAclEntry `json:"acls,omitempty"`
}

func CreateKafkaAccessPrivilege(ctx context.Context, c *Client, input *CreateKafkaAccessPrivilegeInput) (*KafkaAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/kafka"
	var resp KafkaAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetKafkaAccessPrivilege(ctx context.Context, c *Client, id string) (*KafkaAccessPrivilege, error) {
	path := fmt.Sprintf("%s/kafka/%s", accessPrivilegesEndpoint, id)
	var resp KafkaAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateKafkaAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateKafkaAccessPrivilegeInput) (*KafkaAccessPrivilege, error) {
	path := fmt.Sprintf("%s/kafka/%s", accessPrivilegesEndpoint, id)
	var resp KafkaAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Shared delete function for all access privileges

func DeleteAccessPrivilege(ctx context.Context, c *Client, id string) error {
	path := fmt.Sprintf("%s/%s", accessPrivilegesEndpoint, id)
	if err := c.doRequest(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return err
	}
	return nil
}

// Pinot

// PinotGrant leaves out an empty list: midgard reads absent tables as all
// tables.
type PinotGrant struct {
	Tables        []string `json:"tables,omitempty"`
	ExcludeTables []string `json:"exclude_tables,omitempty"`
}

type PinotAccessPrivilege struct {
	ID          string     `json:"id,omitempty"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Type        string     `json:"type,omitempty"`
	Grant       PinotGrant `json:"grant"`
}

type CreatePinotAccessPrivilegeInput struct {
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	Grant       PinotGrant `json:"grant"`
}

type UpdatePinotAccessPrivilegeInput struct {
	Name        *string     `json:"name,omitempty"`
	Description *string     `json:"description,omitempty"`
	Grant       *PinotGrant `json:"grant,omitempty"`
}

func CreatePinotAccessPrivilege(ctx context.Context, c *Client, input *CreatePinotAccessPrivilegeInput) (*PinotAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/pinot"
	var resp PinotAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetPinotAccessPrivilege(ctx context.Context, c *Client, id string) (*PinotAccessPrivilege, error) {
	path := fmt.Sprintf("%s/pinot/%s", accessPrivilegesEndpoint, id)
	var resp PinotAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdatePinotAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdatePinotAccessPrivilegeInput) (*PinotAccessPrivilege, error) {
	path := fmt.Sprintf("%s/pinot/%s", accessPrivilegesEndpoint, id)
	var resp PinotAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GitHub App

type GithubAppAccessPrivilege struct {
	ID           string            `json:"id,omitempty"`
	Name         string            `json:"name"`
	Description  string            `json:"description,omitempty"`
	Type         string            `json:"type,omitempty"`
	Repositories []string          `json:"repositories"`
	Permissions  map[string]string `json:"permissions"`
}

type CreateGithubAppAccessPrivilegeInput struct {
	Name         string            `json:"name"`
	Description  string            `json:"description,omitempty"`
	Repositories []string          `json:"repositories"`
	Permissions  map[string]string `json:"permissions"`
}

type UpdateGithubAppAccessPrivilegeInput struct {
	Name         *string            `json:"name,omitempty"`
	Description  *string            `json:"description,omitempty"`
	Repositories *[]string          `json:"repositories,omitempty"`
	Permissions  *map[string]string `json:"permissions,omitempty"`
}

func CreateGithubAppAccessPrivilege(ctx context.Context, c *Client, input *CreateGithubAppAccessPrivilegeInput) (*GithubAppAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/github_app"
	var resp GithubAppAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetGithubAppAccessPrivilege(ctx context.Context, c *Client, id string) (*GithubAppAccessPrivilege, error) {
	path := fmt.Sprintf("%s/github_app/%s", accessPrivilegesEndpoint, id)
	var resp GithubAppAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateGithubAppAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateGithubAppAccessPrivilegeInput) (*GithubAppAccessPrivilege, error) {
	path := fmt.Sprintf("%s/github_app/%s", accessPrivilegesEndpoint, id)
	var resp GithubAppAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Cloudflare

// CloudflareResources holds the fields of every resource type. Callers fill
// only resources.type's own: the Hush API refuses a field of another type
// even as false or empty, so omitempty keeps the rest out of a request.
type CloudflareResources struct {
	Type         string   `json:"type"`
	Zones        []string `json:"zones,omitempty"`
	AllZones     bool     `json:"all_zones,omitempty"`
	Buckets      []string `json:"buckets,omitempty"`
	AllBuckets   bool     `json:"all_buckets,omitempty"`
	Jurisdiction string   `json:"jurisdiction,omitempty"`
	Scripts      []string `json:"scripts,omitempty"`
	AllScripts   bool     `json:"all_scripts,omitempty"`
}

type CloudflareGrant struct {
	Effect           string              `json:"effect"`
	PermissionGroups []string            `json:"permission_groups"`
	Resources        CloudflareResources `json:"resources"`
}

// CloudflareClientIP omits an empty not_in, which the Hush API reads as none.
type CloudflareClientIP struct {
	In     []string `json:"in,omitempty"`
	NotIn  []string `json:"not_in,omitempty"`
	AllIPs bool     `json:"all_ips,omitempty"`
}

type CloudflareAccessPrivilege struct {
	ID          string             `json:"id,omitempty"`
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Type        string             `json:"type,omitempty"`
	Grants      []CloudflareGrant  `json:"grants"`
	ClientIP    CloudflareClientIP `json:"client_ip"`
}

type CreateCloudflareAccessPrivilegeInput struct {
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Grants      []CloudflareGrant  `json:"grants"`
	ClientIP    CloudflareClientIP `json:"client_ip"`
}

// UpdateCloudflareAccessPrivilegeInput sends grants and client_ip whole: the
// Hush API replaces each whole and keeps an omitted one, so a removed key is
// just absent and never needs a null.
type UpdateCloudflareAccessPrivilegeInput struct {
	Name        *string             `json:"name,omitempty"`
	Description *string             `json:"description,omitempty"`
	Grants      *[]CloudflareGrant  `json:"grants,omitempty"`
	ClientIP    *CloudflareClientIP `json:"client_ip,omitempty"`
}

func CreateCloudflareAccessPrivilege(ctx context.Context, c *Client, input *CreateCloudflareAccessPrivilegeInput) (*CloudflareAccessPrivilege, error) {
	path := accessPrivilegesEndpoint + "/cloudflare"
	var resp CloudflareAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPost, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func GetCloudflareAccessPrivilege(ctx context.Context, c *Client, id string) (*CloudflareAccessPrivilege, error) {
	path := fmt.Sprintf("%s/cloudflare/%s", accessPrivilegesEndpoint, id)
	var resp CloudflareAccessPrivilege
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func UpdateCloudflareAccessPrivilege(ctx context.Context, c *Client, id string, input *UpdateCloudflareAccessPrivilegeInput) (*CloudflareAccessPrivilege, error) {
	path := fmt.Sprintf("%s/cloudflare/%s", accessPrivilegesEndpoint, id)
	var resp CloudflareAccessPrivilege
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
