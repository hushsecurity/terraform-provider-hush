package client

import (
	"context"
	"fmt"
	"net/http"
)

const accessPoliciesEndpoint = "/v1/access_policies"

type AttestationCriterionType string

const (
	AttestationCriterionTypeK8sNamespace      AttestationCriterionType = "k8s:ns"
	AttestationCriterionTypeK8sServiceAccount AttestationCriterionType = "k8s:sa"
	AttestationCriterionTypeK8sPodLabel       AttestationCriterionType = "k8s:pod-label"
	AttestationCriterionTypeK8sPodName        AttestationCriterionType = "k8s:pod-name"
	AttestationCriterionTypeK8sContainerName  AttestationCriterionType = "k8s:container-name"

	// A fixed claim of the AWS token of a workload on an EC2 instance, verified
	// by the policy's OIDC provider of type aws.
	AttestationCriterionTypeAwsEc2Role    AttestationCriterionType = "aws-ec2:role"
	AttestationCriterionTypeAwsEc2Region  AttestationCriterionType = "aws-ec2:region"
	AttestationCriterionTypeAwsEc2Vpc     AttestationCriterionType = "aws-ec2:vpc"
	AttestationCriterionTypeAwsEc2RoleTag AttestationCriterionType = "aws-ec2:role-tag"
)

var K8sAttestationCriterionTypes = []AttestationCriterionType{
	AttestationCriterionTypeK8sNamespace,
	AttestationCriterionTypeK8sServiceAccount,
	AttestationCriterionTypeK8sPodLabel,
	AttestationCriterionTypeK8sPodName,
	AttestationCriterionTypeK8sContainerName,
}

var AwsEc2AttestationCriterionTypes = []AttestationCriterionType{
	AttestationCriterionTypeAwsEc2Role,
	AttestationCriterionTypeAwsEc2Region,
	AttestationCriterionTypeAwsEc2Vpc,
	AttestationCriterionTypeAwsEc2RoleTag,
}

type AttestationCriterion struct {
	Type  AttestationCriterionType `json:"type"`
	Key   string                   `json:"key,omitempty"`
	Value string                   `json:"value"`
}

type DeliveryType string

const (
	DeliveryTypeEnv       DeliveryType = "env"
	DeliveryTypeVolume    DeliveryType = "volume"
	DeliveryTypeAwsWif    DeliveryType = "aws_wif"
	DeliveryTypeGcpWif    DeliveryType = "gcp_wif"
	DeliveryTypeAzureWif  DeliveryType = "azure_wif"
	DeliveryTypeSdk       DeliveryType = "sdk"
	DeliveryTypeGithubApp DeliveryType = "github_app"
)

type WifSubjectKind string

const (
	WifSubjectKindHushSubject    WifSubjectKind = "hush_subject"
	WifSubjectKindServiceAccount WifSubjectKind = "service_account"
)

type DeliveryMappingType string

const (
	DeliveryMappingTypeKey      DeliveryMappingType = "key"
	DeliveryMappingTypeTemplate DeliveryMappingType = "template"
)

type EnvDeliveryItem struct {
	Name string              `json:"name"`
	Key  string              `json:"key,omitempty"`
	Type DeliveryMappingType `json:"type,omitempty"`
}

type VolumeDeliveryItem struct {
	Path string              `json:"path"`
	Key  string              `json:"key,omitempty"`
	Type DeliveryMappingType `json:"type,omitempty"`
}

type VolumeDeliveryConfig struct {
	Type       DeliveryType         `json:"type"`
	MountPoint string               `json:"mount_point"`
	Items      []VolumeDeliveryItem `json:"items"`
}

type EnvDeliveryConfig struct {
	Type  DeliveryType      `json:"type"`
	Items []EnvDeliveryItem `json:"items"`
}

type AwsWifDeliveryConfig struct {
	Type        DeliveryType   `json:"type"`
	RoleArn     string         `json:"role_arn"`
	SubjectKind WifSubjectKind `json:"subject_kind"`
	Subject     string         `json:"subject,omitempty"`
}

type GcpWifDeliveryConfig struct {
	Type                        DeliveryType   `json:"type"`
	SubjectKind                 WifSubjectKind `json:"subject_kind"`
	Subject                     string         `json:"subject,omitempty"`
	ServiceAccount              string         `json:"service_account,omitempty"`
	ServiceAccountTokenLifetime int            `json:"service_account_token_lifetime,omitempty"`
}

type GithubAppDeliveryConfig struct {
	Type                DeliveryType `json:"type"`
	GitCredentialHelper bool         `json:"git_credential_helper"`
}

type AzureWifDeliveryConfig struct {
	Type        DeliveryType   `json:"type"`
	TenantID    string         `json:"tenant_id"`
	ClientID    string         `json:"client_id"`
	SubjectKind WifSubjectKind `json:"subject_kind"`
	Subject     string         `json:"subject,omitempty"`
}

type SdkDeliveryItem struct {
	Name string              `json:"name"`
	Key  string              `json:"key,omitempty"`
	Type DeliveryMappingType `json:"type,omitempty"`
}

type SdkDeliveryConfig struct {
	Type       DeliveryType      `json:"type"`
	SecretName string            `json:"secret_name"`
	Items      []SdkDeliveryItem `json:"items"`
}

type AccessPolicy struct {
	ID                  string                 `json:"id,omitempty"`
	Name                string                 `json:"name"`
	Description         string                 `json:"description,omitempty"`
	Tags                []Tag                  `json:"tags,omitempty"`
	Enabled             bool                   `json:"enabled"`
	Priority            int                    `json:"priority"`
	AccessCredentialID  string                 `json:"access_credential_id"`
	AccessPrivilegeIDs  []string               `json:"access_privilege_ids,omitempty"`
	AttestationCriteria []AttestationCriterion `json:"attestation_criteria"`
	OidcProviderID      string                 `json:"oidc_provider_id,omitempty"`
	DeploymentIDs       []string               `json:"deployment_ids"`
	DeliveryConfig      any                    `json:"delivery_config"`
	Status              string                 `json:"status,omitempty"`
	StatusDetail        string                 `json:"status_detail,omitempty"`
}

type CreateAccessPolicyInput struct {
	Name                string                 `json:"name"`
	Description         string                 `json:"description,omitempty"`
	Tags                []Tag                  `json:"tags,omitempty"`
	Enabled             bool                   `json:"enabled"`
	Priority            int                    `json:"priority"`
	AccessCredentialID  string                 `json:"access_credential_id"`
	AccessPrivilegeIDs  []string               `json:"access_privilege_ids,omitempty"`
	AttestationCriteria []AttestationCriterion `json:"attestation_criteria"`
	OidcProviderID      string                 `json:"oidc_provider_id,omitempty"`
	DeploymentIDs       []string               `json:"deployment_ids"`
	DeliveryConfig      any                    `json:"delivery_config"`
}

type UpdateAccessPolicyInput struct {
	Name                *string                 `json:"name,omitempty"`
	Description         *string                 `json:"description,omitempty"`
	Tags                *[]Tag                  `json:"tags,omitempty"`
	Enabled             *bool                   `json:"enabled,omitempty"`
	Priority            *int                    `json:"priority,omitempty"`
	AccessCredentialID  *string                 `json:"access_credential_id,omitempty"`
	AccessPrivilegeIDs  *[]string               `json:"access_privilege_ids,omitempty"`
	AttestationCriteria *[]AttestationCriterion `json:"attestation_criteria,omitempty"`
	OidcProviderID      *nullableString         `json:"oidc_provider_id,omitempty"`
	DeploymentIDs       *[]string               `json:"deployment_ids,omitempty"`
	DeliveryConfig      any                     `json:"delivery_config,omitempty"`
}

func CreateAccessPolicy(ctx context.Context, c *Client, input *CreateAccessPolicyInput) (*AccessPolicy, error) {
	var result AccessPolicy
	if err := c.doRequest(ctx, http.MethodPost, accessPoliciesEndpoint, input, &result); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, result.ID, GetAccessPolicy); err != nil {
		return &result, err
	}
	return &result, nil
}

func GetAccessPolicy(ctx context.Context, c *Client, id string) (*AccessPolicy, error) {
	path := fmt.Sprintf("%s/%s", accessPoliciesEndpoint, id)
	var policy AccessPolicy
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &policy); err != nil {
		return nil, err
	}
	return &policy, nil
}

func UpdateAccessPolicy(ctx context.Context, c *Client, id string, input *UpdateAccessPolicyInput) (*AccessPolicy, error) {
	path := fmt.Sprintf("%s/%s", accessPoliciesEndpoint, id)
	var result AccessPolicy
	if err := c.doRequest(ctx, http.MethodPatch, path, input, &result); err != nil {
		return nil, err
	}
	if err := waitForResourceStatus(ctx, c, id, GetAccessPolicy); err != nil {
		return nil, err
	}
	return &result, nil
}

func (p AccessPolicy) statusFields() (string, string) {
	return p.Status, p.StatusDetail
}

func DeleteAccessPolicy(ctx context.Context, c *Client, id string) error {
	path := fmt.Sprintf("%s/%s", accessPoliciesEndpoint, id)
	if err := c.doRequest(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return err
	}
	return nil
}
