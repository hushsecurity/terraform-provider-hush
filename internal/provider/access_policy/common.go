package access_policy

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/hushsecurity/terraform-provider-hush/internal/accessname"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/resourcetags"
)

const (
	idDesc                  = "The ID of the access policy"
	nameDesc                = "The name of the access policy"
	descriptionDesc         = "The description of the access policy"
	enabledDesc             = "Whether the access policy is enabled"
	priorityDesc            = "The priority of the access policy, from 0 to 1000. When several policies deliver the same environment variable, file or cloud identity to a workload, the one with the higher priority wins"
	accessCredentialIDDesc  = "The ID of the access credential"
	accessPrivilegeIDsDesc  = "The list of access privilege IDs"
	deploymentIDsDesc       = "The list of deployment IDs. Currently limited to a single deployment"
	attestationCriteriaDesc = "The attestation criteria for the access policy: all must match. " +
		"Either `k8s:` criteria, which match a Kubernetes pod by its SPIRE identity, or `aws-ec2:` " +
		"criteria, which match the AWS token a workload on an EC2 instance presents instead, " +
		"for an access manager running on the instance without SPIRE, and need " +
		"`oidc_provider_id`; the two kinds cannot be mixed. A policy with `aws-ec2:` criteria " +
		"takes exactly one `aws-ec2:role`, at most one each of `aws-ec2:region` and " +
		"`aws-ec2:vpc`, and at most one `aws-ec2:role-tag` per tag key. " +
		"The API refuses it at apply for a deployment that is not of kind `systemd`, and " +
		"refuses every policy for a deployment of kind `serverless`"
	criterionTypeDesc = "The type of attestation criterion: `k8s:ns`, `k8s:sa`, `k8s:pod-label`, " +
		"`k8s:pod-name` or `k8s:container-name`, or a claim of the instance's AWS token: " +
		"`aws-ec2:role` (the instance profile's role ARN, `arn:<partition>:iam::<account>:role/<path><name>`, " +
		"in the `aws`, `aws-us-gov` or `aws-cn` partition), `aws-ec2:region` (such as `eu-west-1`), " +
		"`aws-ec2:vpc` (such as `vpc-0a1b2c3d`) or `aws-ec2:role-tag` (a tag of the role). " +
		"`jwt:` criteria are no longer accepted"
	criterionValueDesc = "The value of the attestation criterion. For `aws-ec2:role-tag`, the tag's " +
		"value, at most 256 characters"
	criterionKeyDesc = "The label name for `k8s:pod-label`, or the tag key for `aws-ec2:role-tag`, " +
		"1 to 128 characters, not starting with `aws:`. Not set for other types"
	oidcProviderIDDesc = "The ID of the `hush_oidc_provider` of type `aws` that verifies the AWS " +
		"token a workload exchanges with the access manager for a session token, in place of a " +
		"SPIRE identity. Required with `aws-ec2:` attestation criteria and only valid with them, " +
		"and with `env_delivery_config` or `sdk_delivery_config`. The API refuses at apply a " +
		"provider of another type"
	envDeliveryConfigDesc       = "Environment variable delivery configuration for the access policy"
	volumeDeliveryConfigDesc    = "Volume mount delivery configuration for the access policy"
	awsWifDeliveryConfigDesc    = "AWS WIF delivery configuration for the access policy"
	gcpWifDeliveryConfigDesc    = "GCP WIF delivery configuration for the access policy"
	azureWifDeliveryConfigDesc  = "Azure WIF delivery configuration for the access policy"
	sdkDeliveryConfigDesc       = "SDK delivery configuration for the access policy"
	githubAppDeliveryConfigDesc = "GitHub App delivery configuration for the access policy. " +
		"The access manager mints a GitHub App installation token for the pod, writes it to the " +
		"file named by `HUSH_GITHUB_TOKEN_FILE`, configures `gh` through `GH_CONFIG_DIR` and " +
		"refreshes both before the token expires. Only valid with a `github_app` access credential. " +
		"The API refuses a `k8s:container-name` attestation criterion on such a policy at apply, " +
		"since the token reaches every container of the pod"
	gitCredentialHelperDesc = "Configure git (2.31+) to authenticate to GitHub with the delivered " +
		"token, through `GIT_CONFIG_*` environment variables (default: true). It is skipped, with " +
		"only a warning in the access manager's log, for a container that has an `envFrom` source " +
		"or sets `GIT_CONFIG_COUNT` from `valueFrom` or to a non-number; the token file and `gh` " +
		"still work there"
	statusDesc       = "The status of the access policy (syncing, ok, warning, error, disabled)"
	statusDetailDesc = "The status detail of the access policy"
)

var sdkNameRegex = regexp.MustCompile(`^[a-zA-Z0-9/_+=.@-]+$`)

var deliveryConfigExactlyOneOf = []string{"env_delivery_config", "volume_delivery_config", "aws_wif_delivery_config", "gcp_wif_delivery_config", "azure_wif_delivery_config", "sdk_delivery_config", "github_app_delivery_config"}

func AccessPolicyResourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: idDesc,
		},
		"name": {
			Type:         schema.TypeString,
			Required:     true,
			Description:  nameDesc,
			ValidateFunc: accessname.Validate,
		},
		"description": {
			Type:         schema.TypeString,
			Optional:     true,
			Description:  descriptionDesc,
			ValidateFunc: validation.StringLenBetween(0, 1000),
		},
		"tags": resourcetags.ResourceSchema(),
		"enabled": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
			Description: enabledDesc,
		},
		"priority": {
			Type:         schema.TypeInt,
			Optional:     true,
			Default:      0,
			Description:  priorityDesc,
			ValidateFunc: validation.IntBetween(0, 1000),
		},
		"access_credential_id": {
			Type:        schema.TypeString,
			Required:    true,
			Description: accessCredentialIDDesc,
		},
		"access_privilege_ids": {
			Type:        schema.TypeList,
			Optional:    true,
			MinItems:    1,
			MaxItems:    1,
			Description: accessPrivilegeIDsDesc,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
		},
		"deployment_ids": {
			Type:        schema.TypeList,
			Required:    true,
			MinItems:    1,
			MaxItems:    1,
			Description: deploymentIDsDesc,
			Elem: &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringMatch(regexp.MustCompile(`^dep-`), "deployment_id must start with 'dep-'"),
			},
		},
		"attestation_criteria": {
			Type:        schema.TypeList,
			Required:    true,
			MinItems:    1,
			Description: attestationCriteriaDesc,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"type": {
						Type:         schema.TypeString,
						Required:     true,
						ValidateFunc: validation.StringInSlice(criterionTypeNames(), false),
						Description:  criterionTypeDesc,
					},
					"value": {
						Type:        schema.TypeString,
						Required:    true,
						Description: criterionValueDesc,
					},
					"key": {
						Type:        schema.TypeString,
						Optional:    true,
						Description: criterionKeyDesc,
					},
				},
			},
		},
		"oidc_provider_id": {
			Type:         schema.TypeString,
			Optional:     true,
			Description:  oidcProviderIDDesc,
			ValidateFunc: validation.StringMatch(regexp.MustCompile(`^uca-`), "oidc_provider_id must start with 'uca-'"),
		},
		"env_delivery_config": {
			Type:         schema.TypeList,
			Optional:     true,
			Description:  envDeliveryConfigDesc,
			ExactlyOneOf: deliveryConfigExactlyOneOf,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"key": {
						Type:        schema.TypeString,
						Optional:    true,
						Description: "The credential key or template string for the delivery item",
					},
					"name": {
						Type:        schema.TypeString,
						Required:    true,
						Description: "The environment variable name for the delivery item",
					},
					"type": {
						Type:         schema.TypeString,
						Optional:     true,
						Default:      string(client.DeliveryMappingTypeKey),
						ValidateFunc: validation.StringInSlice([]string{string(client.DeliveryMappingTypeKey), string(client.DeliveryMappingTypeTemplate)}, false),
						Description:  "The type of delivery item mapping (key or template)",
					},
				},
			},
		},
		"volume_delivery_config": {
			Type:         schema.TypeList,
			Optional:     true,
			MaxItems:     1,
			Description:  volumeDeliveryConfigDesc,
			ExactlyOneOf: deliveryConfigExactlyOneOf,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"mount_point": {
						Type:        schema.TypeString,
						Required:    true,
						Description: "The absolute path where the volume will be mounted",
					},
					"item": {
						Type:     schema.TypeList,
						Required: true,
						MinItems: 1,
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"path": {
									Type:        schema.TypeString,
									Required:    true,
									Description: "The relative file path within the mount point",
								},
								"key": {
									Type:        schema.TypeString,
									Optional:    true,
									Description: "The credential key or template string for the delivery item",
								},
								"type": {
									Type:         schema.TypeString,
									Optional:     true,
									Default:      string(client.DeliveryMappingTypeKey),
									ValidateFunc: validation.StringInSlice([]string{string(client.DeliveryMappingTypeKey), string(client.DeliveryMappingTypeTemplate)}, false),
									Description:  "The type of delivery item mapping (key or template)",
								},
							},
						},
					},
				},
			},
		},
		"aws_wif_delivery_config": {
			Type:         schema.TypeList,
			Optional:     true,
			MaxItems:     1,
			Description:  awsWifDeliveryConfigDesc,
			ExactlyOneOf: deliveryConfigExactlyOneOf,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"role_arn": {
						Type:        schema.TypeString,
						Required:    true,
						Description: "The AWS IAM role ARN to assume via WIF",
					},
					"subject_kind": wifSubjectKindResourceSchema(),
					"subject":      wifSubjectResourceSchema(),
				},
			},
		},
		"gcp_wif_delivery_config": {
			Type:         schema.TypeList,
			Optional:     true,
			MaxItems:     1,
			Description:  gcpWifDeliveryConfigDesc,
			ExactlyOneOf: deliveryConfigExactlyOneOf,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"subject_kind": wifSubjectKindResourceSchema(),
					"subject":      wifSubjectResourceSchema(),
					"service_account": {
						Type:        schema.TypeString,
						Optional:    true,
						Description: "The GCP service account email (e.g. my-sa@my-project.iam.gserviceaccount.com)",
					},
					"service_account_token_lifetime": {
						Type:         schema.TypeInt,
						Optional:     true,
						Default:      3600,
						ValidateFunc: validation.IntAtLeast(1),
						Description:  "The token lifetime in seconds (default: 3600)",
					},
				},
			},
		},
		"azure_wif_delivery_config": {
			Type:         schema.TypeList,
			Optional:     true,
			MaxItems:     1,
			Description:  azureWifDeliveryConfigDesc,
			ExactlyOneOf: deliveryConfigExactlyOneOf,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"tenant_id": {
						Type:         schema.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
						Description:  "The Azure tenant (Entra ID directory) ID",
					},
					"client_id": {
						Type:         schema.TypeString,
						Required:     true,
						ValidateFunc: validation.StringIsNotEmpty,
						Description:  "The Azure AD app registration client ID",
					},
					"subject_kind": wifSubjectKindResourceSchema(),
					"subject":      wifSubjectResourceSchema(),
				},
			},
		},
		"github_app_delivery_config": {
			Type:         schema.TypeList,
			Optional:     true,
			MaxItems:     1,
			Description:  githubAppDeliveryConfigDesc,
			ExactlyOneOf: deliveryConfigExactlyOneOf,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"git_credential_helper": {
						Type:        schema.TypeBool,
						Optional:    true,
						Default:     true,
						Description: gitCredentialHelperDesc,
					},
				},
			},
		},
		"sdk_delivery_config": {
			Type:         schema.TypeList,
			Optional:     true,
			MaxItems:     1,
			Description:  sdkDeliveryConfigDesc,
			ExactlyOneOf: deliveryConfigExactlyOneOf,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"secret_name": {
						Type:     schema.TypeString,
						Required: true,
						ValidateFunc: validation.All(
							validation.StringLenBetween(1, 512),
							validation.StringMatch(sdkNameRegex, "must match ^[a-zA-Z0-9/_+=.@-]+$"),
						),
						Description: "The SDK secret name to deliver the credential under",
					},
					"items": {
						Type:        schema.TypeList,
						Required:    true,
						MinItems:    1,
						Description: "The list of items mapped into the delivered secret",
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"name": {
									Type:     schema.TypeString,
									Required: true,
									ValidateFunc: validation.All(
										validation.StringLenBetween(1, 512),
										validation.StringMatch(sdkNameRegex, "must match ^[a-zA-Z0-9/_+=.@-]+$"),
									),
									Description: "The item name within the SDK secret",
								},
								"key": {
									Type:        schema.TypeString,
									Optional:    true,
									Description: "The credential key or template string for the delivery item",
								},
								"type": {
									Type:         schema.TypeString,
									Optional:     true,
									Default:      string(client.DeliveryMappingTypeKey),
									ValidateFunc: validation.StringInSlice([]string{string(client.DeliveryMappingTypeKey), string(client.DeliveryMappingTypeTemplate)}, false),
									Description:  "The type of delivery item mapping (key or template)",
								},
							},
						},
					},
				},
			},
		},
		"status": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: statusDesc,
		},
		"status_detail": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: statusDetailDesc,
		},
	}
}

func AccessPolicyDataSourceSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"id": {
			Type:        schema.TypeString,
			Required:    true,
			Description: idDesc,
		},
		"name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: nameDesc,
		},
		"description": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: descriptionDesc,
		},
		"tags": resourcetags.DataSourceSchema(),
		"enabled": {
			Type:        schema.TypeBool,
			Computed:    true,
			Description: enabledDesc,
		},
		"priority": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: priorityDesc,
		},
		"access_credential_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: accessCredentialIDDesc,
		},
		"access_privilege_ids": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: accessPrivilegeIDsDesc,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
		},
		"deployment_ids": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: deploymentIDsDesc,
			Elem: &schema.Schema{
				Type: schema.TypeString,
			},
		},
		"attestation_criteria": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: attestationCriteriaDesc,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"type": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: criterionTypeDesc,
					},
					"value": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: criterionValueDesc,
					},
					"key": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: criterionKeyDesc,
					},
				},
			},
		},
		"oidc_provider_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: oidcProviderIDDesc,
		},
		"env_delivery_config": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: envDeliveryConfigDesc,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"key": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The credential key or template string for the delivery item",
					},
					"name": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The environment variable name for the delivery item",
					},
					"type": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The type of delivery item mapping (key or template)",
					},
				},
			},
		},
		"volume_delivery_config": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: volumeDeliveryConfigDesc,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"mount_point": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The absolute path where the volume will be mounted",
					},
					"item": {
						Type:     schema.TypeList,
						Computed: true,
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"path": {
									Type:        schema.TypeString,
									Computed:    true,
									Description: "The relative file path within the mount point",
								},
								"key": {
									Type:        schema.TypeString,
									Computed:    true,
									Description: "The credential key or template string for the delivery item",
								},
								"type": {
									Type:        schema.TypeString,
									Computed:    true,
									Description: "The type of delivery item mapping (key or template)",
								},
							},
						},
					},
				},
			},
		},
		"aws_wif_delivery_config": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: awsWifDeliveryConfigDesc,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"role_arn": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The AWS IAM role ARN to assume via WIF",
					},
					"subject_kind": wifSubjectKindDataSourceSchema(),
					"subject":      wifSubjectDataSourceSchema(),
				},
			},
		},
		"gcp_wif_delivery_config": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: gcpWifDeliveryConfigDesc,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"subject_kind": wifSubjectKindDataSourceSchema(),
					"subject":      wifSubjectDataSourceSchema(),
					"service_account": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The GCP service account email",
					},
					"service_account_token_lifetime": {
						Type:        schema.TypeInt,
						Computed:    true,
						Description: "The token lifetime in seconds",
					},
				},
			},
		},
		"azure_wif_delivery_config": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: azureWifDeliveryConfigDesc,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"tenant_id": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The Azure tenant (Entra ID directory) ID",
					},
					"client_id": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The Azure AD app registration client ID",
					},
					"subject_kind": wifSubjectKindDataSourceSchema(),
					"subject":      wifSubjectDataSourceSchema(),
				},
			},
		},
		"github_app_delivery_config": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: githubAppDeliveryConfigDesc,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"git_credential_helper": {
						Type:        schema.TypeBool,
						Computed:    true,
						Description: gitCredentialHelperDesc,
					},
				},
			},
		},
		"sdk_delivery_config": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: sdkDeliveryConfigDesc,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"secret_name": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The SDK secret name to deliver the credential under",
					},
					"items": {
						Type:        schema.TypeList,
						Computed:    true,
						Description: "The list of items mapped into the delivered secret",
						Elem: &schema.Resource{
							Schema: map[string]*schema.Schema{
								"name": {
									Type:        schema.TypeString,
									Computed:    true,
									Description: "The item name within the SDK secret",
								},
								"key": {
									Type:        schema.TypeString,
									Computed:    true,
									Description: "The credential key or template string for the delivery item",
								},
								"type": {
									Type:        schema.TypeString,
									Computed:    true,
									Description: "The type of delivery item mapping",
								},
							},
						},
					},
				},
			},
		},
		"status": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: statusDesc,
		},
		"status_detail": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: statusDetailDesc,
		},
	}
}

// Helper Functions

func accessPolicyRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	c := m.(*client.Client)

	id := d.Id()
	if id == "" {
		if v, ok := d.GetOk("id"); ok {
			id = v.(string)
		}
	}

	policy, err := client.GetAccessPolicy(ctx, c, id)
	if err != nil {
		if isNotFoundError(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	d.SetId(policy.ID)

	if diags := setAccessPolicyFields(d, policy); diags.HasError() {
		return diags
	}

	return nil
}

func setAccessPolicyFields(d *schema.ResourceData, policy *client.AccessPolicy) diag.Diagnostics {
	fields := map[string]any{
		"name":                 policy.Name,
		"description":          policy.Description,
		"tags":                 resourcetags.Flatten(policy.Tags),
		"enabled":              policy.Enabled,
		"priority":             policy.Priority,
		"access_credential_id": policy.AccessCredentialID,
		"access_privilege_ids": policy.AccessPrivilegeIDs,
		"deployment_ids":       policy.DeploymentIDs,
		"attestation_criteria": flattenAttestationCriteria(policy.AttestationCriteria),
		"oidc_provider_id":     policy.OidcProviderID,
		"status":               policy.Status,
		"status_detail":        policy.StatusDetail,
	}

	for field, value := range fields {
		if err := d.Set(field, value); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set %s: %w", field, err))
		}
	}

	if diags := flattenDeliveryConfig(d, policy.DeliveryConfig); diags.HasError() {
		return diags
	}

	return nil
}

func expandStringList(list []any) []string {
	result := make([]string, len(list))
	for i, v := range list {
		result[i] = v.(string)
	}
	return result
}

func expandAttestationCriteria(list []any) []client.AttestationCriterion {
	result := make([]client.AttestationCriterion, len(list))
	for i, v := range list {
		m := v.(map[string]any)
		criterion := client.AttestationCriterion{
			Type:  client.AttestationCriterionType(m["type"].(string)),
			Value: m["value"].(string),
		}
		if key, ok := m["key"].(string); ok && key != "" {
			criterion.Key = key
		}
		result[i] = criterion
	}
	return result
}

func expandDeliveryConfig(d *schema.ResourceData) any {
	if v, ok := d.GetOk("env_delivery_config"); ok {
		return expandEnvDeliveryConfig(v.([]any))
	}
	if v, ok := d.GetOk("volume_delivery_config"); ok {
		return expandVolumeDeliveryConfig(v.([]any))
	}
	if v, ok := d.GetOk("aws_wif_delivery_config"); ok {
		return expandAwsWifDeliveryConfig(v.([]any))
	}
	if v, ok := d.GetOk("gcp_wif_delivery_config"); ok {
		return expandGcpWifDeliveryConfig(v.([]any))
	}
	if v, ok := d.GetOk("azure_wif_delivery_config"); ok {
		return expandAzureWifDeliveryConfig(v.([]any))
	}
	if v, ok := d.GetOk("sdk_delivery_config"); ok {
		return expandSdkDeliveryConfig(v.([]any))
	}
	if v, ok := d.GetOk("github_app_delivery_config"); ok {
		return expandGithubAppDeliveryConfig(v.([]any))
	}

	return nil
}

func expandEnvDeliveryConfig(list []any) *client.EnvDeliveryConfig {
	if len(list) == 0 || list[0] == nil {
		return nil
	}

	items := make([]client.EnvDeliveryItem, len(list))
	for i, item := range list {
		itemMap := item.(map[string]any)
		deliveryItem := client.EnvDeliveryItem{
			Name: itemMap["name"].(string),
		}
		if key, ok := itemMap["key"].(string); ok && key != "" {
			deliveryItem.Key = key
		}
		if t, ok := itemMap["type"].(string); ok && t != "" {
			deliveryItem.Type = client.DeliveryMappingType(t)
		}
		items[i] = deliveryItem
	}

	return &client.EnvDeliveryConfig{
		Type:  client.DeliveryTypeEnv,
		Items: items,
	}
}

func expandVolumeDeliveryConfig(list []any) *client.VolumeDeliveryConfig {
	if len(list) == 0 || list[0] == nil {
		return nil
	}

	configMap := list[0].(map[string]any)
	rawItems := configMap["item"].([]any)

	items := make([]client.VolumeDeliveryItem, len(rawItems))
	for i, item := range rawItems {
		itemMap := item.(map[string]any)
		deliveryItem := client.VolumeDeliveryItem{
			Path: itemMap["path"].(string),
		}
		if key, ok := itemMap["key"].(string); ok && key != "" {
			deliveryItem.Key = key
		}
		if t, ok := itemMap["type"].(string); ok && t != "" {
			deliveryItem.Type = client.DeliveryMappingType(t)
		}
		items[i] = deliveryItem
	}

	return &client.VolumeDeliveryConfig{
		Type:       client.DeliveryTypeVolume,
		MountPoint: configMap["mount_point"].(string),
		Items:      items,
	}
}

// WIF shared helpers

func wifSubjectKindResourceSchema() *schema.Schema {
	return &schema.Schema{
		Type:         schema.TypeString,
		Optional:     true,
		Default:      string(client.WifSubjectKindHushSubject),
		ValidateFunc: validation.StringInSlice([]string{string(client.WifSubjectKindHushSubject), string(client.WifSubjectKindServiceAccount)}, false),
		Description:  "The subject kind for WIF. hush_subject uses hush:federation:<subject>, service_account uses system:serviceaccount:<namespace>:<serviceaccount>",
	}
}

func wifSubjectResourceSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeString,
		Optional:    true,
		Description: "The federation subject identifier (required when subject_kind is hush_subject)",
	}
}

func wifSubjectKindDataSourceSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeString,
		Computed:    true,
		Description: "The subject kind for WIF. hush_subject uses hush:federation:<subject>, service_account uses system:serviceaccount:<namespace>:<serviceaccount>",
	}
}

func wifSubjectDataSourceSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeString,
		Computed:    true,
		Description: "The federation subject identifier",
	}
}

func expandWifSubject(configMap map[string]any) (client.WifSubjectKind, string) {
	subjectKind := client.WifSubjectKind(configMap["subject_kind"].(string))
	var subject string
	if s, ok := configMap["subject"].(string); ok && s != "" {
		subject = s
	}
	return subjectKind, subject
}

func flattenWifSubject(configMap map[string]any, result map[string]any) {
	result["subject_kind"] = configMap["subject_kind"]
	if subject, ok := configMap["subject"]; ok {
		result["subject"] = subject
	}
}

func expandAwsWifDeliveryConfig(list []any) *client.AwsWifDeliveryConfig {
	if len(list) == 0 || list[0] == nil {
		return nil
	}

	configMap := list[0].(map[string]any)
	subjectKind, subject := expandWifSubject(configMap)

	return &client.AwsWifDeliveryConfig{
		Type:        client.DeliveryTypeAwsWif,
		RoleArn:     configMap["role_arn"].(string),
		SubjectKind: subjectKind,
		Subject:     subject,
	}
}

func expandSdkDeliveryConfig(list []any) *client.SdkDeliveryConfig {
	if len(list) == 0 || list[0] == nil {
		return nil
	}

	configMap := list[0].(map[string]any)
	rawItems, _ := configMap["items"].([]any)
	items := make([]client.SdkDeliveryItem, len(rawItems))
	for i, raw := range rawItems {
		itemMap := raw.(map[string]any)
		item := client.SdkDeliveryItem{
			Name: itemMap["name"].(string),
		}
		if key, ok := itemMap["key"].(string); ok && key != "" {
			item.Key = key
		}
		if t, ok := itemMap["type"].(string); ok && t != "" {
			item.Type = client.DeliveryMappingType(t)
		}
		items[i] = item
	}

	return &client.SdkDeliveryConfig{
		Type:       client.DeliveryTypeSdk,
		SecretName: configMap["secret_name"].(string),
		Items:      items,
	}
}

func expandGithubAppDeliveryConfig(list []any) *client.GithubAppDeliveryConfig {
	config := &client.GithubAppDeliveryConfig{
		Type:                client.DeliveryTypeGithubApp,
		GitCredentialHelper: true,
	}
	// An empty block arrives as a nil element.
	if len(list) > 0 && list[0] != nil {
		configMap := list[0].(map[string]any)
		config.GitCredentialHelper = configMap["git_credential_helper"].(bool)
	}
	return config
}

func expandAzureWifDeliveryConfig(list []any) *client.AzureWifDeliveryConfig {
	if len(list) == 0 || list[0] == nil {
		return nil
	}

	configMap := list[0].(map[string]any)
	subjectKind, subject := expandWifSubject(configMap)

	return &client.AzureWifDeliveryConfig{
		Type:        client.DeliveryTypeAzureWif,
		TenantID:    configMap["tenant_id"].(string),
		ClientID:    configMap["client_id"].(string),
		SubjectKind: subjectKind,
		Subject:     subject,
	}
}

func expandGcpWifDeliveryConfig(list []any) *client.GcpWifDeliveryConfig {
	if len(list) == 0 || list[0] == nil {
		return nil
	}

	configMap := list[0].(map[string]any)
	subjectKind, subject := expandWifSubject(configMap)

	config := &client.GcpWifDeliveryConfig{
		Type:                        client.DeliveryTypeGcpWif,
		SubjectKind:                 subjectKind,
		Subject:                     subject,
		ServiceAccountTokenLifetime: configMap["service_account_token_lifetime"].(int),
	}

	if sa, ok := configMap["service_account"].(string); ok && sa != "" {
		config.ServiceAccount = sa
	}

	return config
}

func flattenAttestationCriteria(criteria []client.AttestationCriterion) []any {
	result := make([]any, len(criteria))
	for i, c := range criteria {
		m := map[string]any{
			"type":  string(c.Type),
			"value": c.Value,
		}
		if c.Key != "" {
			m["key"] = c.Key
		}
		result[i] = m
	}
	return result
}

func flattenDeliveryConfig(d *schema.ResourceData, config any) diag.Diagnostics {
	configMap, ok := config.(map[string]any)
	if !ok {
		return nil
	}

	deliveryType, _ := configMap["type"].(string)

	switch client.DeliveryType(deliveryType) {
	case client.DeliveryTypeEnv:
		if err := d.Set("env_delivery_config", configMap["items"]); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set env_delivery_config: %w", err))
		}
	case client.DeliveryTypeVolume:
		if err := d.Set("volume_delivery_config", flattenVolumeDeliveryConfig(configMap)); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set volume_delivery_config: %w", err))
		}
	case client.DeliveryTypeAwsWif:
		if err := d.Set("aws_wif_delivery_config", flattenAwsWifDeliveryConfig(configMap)); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set aws_wif_delivery_config: %w", err))
		}
	case client.DeliveryTypeGcpWif:
		if err := d.Set("gcp_wif_delivery_config", flattenGcpWifDeliveryConfig(configMap)); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set gcp_wif_delivery_config: %w", err))
		}
	case client.DeliveryTypeAzureWif:
		if err := d.Set("azure_wif_delivery_config", flattenAzureWifDeliveryConfig(configMap)); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set azure_wif_delivery_config: %w", err))
		}
	case client.DeliveryTypeSdk:
		if err := d.Set("sdk_delivery_config", flattenSdkDeliveryConfig(configMap)); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set sdk_delivery_config: %w", err))
		}
	case client.DeliveryTypeGithubApp:
		if err := d.Set("github_app_delivery_config", flattenGithubAppDeliveryConfig(configMap)); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set github_app_delivery_config: %w", err))
		}
	}

	return nil
}

func flattenVolumeDeliveryConfig(configMap map[string]any) []any {
	rawItems, _ := configMap["items"].([]any)
	items := make([]any, len(rawItems))
	for i, item := range rawItems {
		itemMap, _ := item.(map[string]any)
		items[i] = map[string]any{
			"path": itemMap["path"],
			"key":  itemMap["key"],
			"type": itemMap["type"],
		}
	}

	return []any{
		map[string]any{
			"mount_point": configMap["mount_point"],
			"item":        items,
		},
	}
}

func flattenGithubAppDeliveryConfig(configMap map[string]any) []any {
	helper, ok := configMap["git_credential_helper"].(bool)
	if !ok {
		helper = true
	}
	return []any{map[string]any{"git_credential_helper": helper}}
}

func flattenAwsWifDeliveryConfig(configMap map[string]any) []any {
	result := map[string]any{
		"role_arn": configMap["role_arn"],
	}
	flattenWifSubject(configMap, result)
	return []any{result}
}

func flattenGcpWifDeliveryConfig(configMap map[string]any) []any {
	result := map[string]any{}
	flattenWifSubject(configMap, result)
	if sa, ok := configMap["service_account"]; ok {
		result["service_account"] = sa
	}
	if lifetime, ok := configMap["service_account_token_lifetime"]; ok {
		switch v := lifetime.(type) {
		case float64:
			result["service_account_token_lifetime"] = int(v)
		case int:
			result["service_account_token_lifetime"] = v
		}
	}
	return []any{result}
}

func flattenAzureWifDeliveryConfig(configMap map[string]any) []any {
	result := map[string]any{
		"tenant_id": configMap["tenant_id"],
		"client_id": configMap["client_id"],
	}
	flattenWifSubject(configMap, result)
	return []any{result}
}

func flattenSdkDeliveryConfig(configMap map[string]any) []any {
	rawItems, _ := configMap["items"].([]any)
	items := make([]any, len(rawItems))
	for i, raw := range rawItems {
		itemMap, _ := raw.(map[string]any)
		items[i] = map[string]any{
			"name": itemMap["name"],
			"key":  itemMap["key"],
			"type": itemMap["type"],
		}
	}
	return []any{
		map[string]any{
			"secret_name": configMap["secret_name"],
			"items":       items,
		},
	}
}

func isNotFoundError(err error) bool {
	if apiErr, ok := err.(*client.APIError); ok {
		return apiErr.StatusCode == 404
	}
	return false
}

func criterionTypeNames() []string {
	var names []string
	for _, t := range append(client.K8sAttestationCriterionTypes, client.AwsEc2AttestationCriterionTypes...) {
		names = append(names, string(t))
	}
	return names
}
