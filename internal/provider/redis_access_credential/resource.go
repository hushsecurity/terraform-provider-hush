package redis_access_credential

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hushsecurity/terraform-provider-hush/internal/client"
	"github.com/hushsecurity/terraform-provider-hush/internal/credutil"
	"github.com/hushsecurity/terraform-provider-hush/internal/resourcetags"
	"github.com/hushsecurity/terraform-provider-hush/internal/writeonly"
)

func Resource() *schema.Resource {
	return &schema.Resource{
		Description:   "Manage Redis dynamic access credentials in the Hush Security platform.",
		CreateContext: resourceCreate,
		ReadContext:   resourceRead,
		UpdateContext: resourceUpdate,
		DeleteContext: resourceDelete,
		CustomizeDiff: customizeDiff,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: ResourceSchema(),
	}
}

// customizeDiff rejects deployment_ids changes after creation and enforces the
// per-engine field rules (mirroring midgard's _validate_redis_engine_fields):
// each engine requires its own mandatory fields and forbids the other engines'
// fields. port/database/tls/tls_ca are optional connection fields shared by
// the redis, elasticache and redis_cloud engines; they appear only in the
// aiven and azure_managed_redis engines' forbidden lists.
func customizeDiff(ctx context.Context, d *schema.ResourceDiff, meta any) error {
	if err := credutil.ForbidDeploymentIDsChange(ctx, d, meta); err != nil {
		return err
	}
	return validateEngineFields(d)
}

// Field groups owned by a single engine, used to build the per-engine forbidden
// lists below.
var (
	connectionFields  = []string{"host", "port", "username", "database", "tls", "tls_ca", "password"}
	elastiCacheFields = []string{"cache_engine", "region", "user_group_id", "access_key_id", "secret_access_key"}
	aivenFields       = []string{"project", "service_name", "token"}
	azureFields       = []string{"tenant_id", "client_id", "client_secret", "subscription_id", "resource_group", "cluster_name"}
	redisCloudFields  = []string{"api_key", "api_secret_key", "redis_cloud_subscription_id", "database_id"}
)

func validateEngineFields(d *schema.ResourceDiff) error {
	engine := d.Get("engine").(string)

	var required, forbidden []string
	switch engine {
	case engineRedis:
		required = []string{"host", "password"}
		forbidden = slices.Concat(elastiCacheFields, aivenFields, azureFields, redisCloudFields)
	case engineElastiCache:
		required = []string{"host", "cache_engine", "region", "user_group_id"}
		forbidden = slices.Concat([]string{"password"}, aivenFields, azureFields, redisCloudFields)
	case engineAiven:
		required = []string{"project", "service_name", "token"}
		forbidden = slices.Concat(connectionFields, elastiCacheFields, azureFields, redisCloudFields)
	case engineAzureManagedRedis:
		required = []string{"tenant_id", "subscription_id", "resource_group", "cluster_name"}
		forbidden = slices.Concat(connectionFields, elastiCacheFields, aivenFields, redisCloudFields)
	case engineRedisCloud:
		// Hush manages the users through the Redis Cloud API, so the connection
		// fields only tell the workload where to connect.
		// port too: its 6379 default is rarely a Redis Cloud endpoint's.
		required = slices.Concat([]string{"host", "port"}, redisCloudFields)
		forbidden = slices.Concat([]string{"password", "username"}, elastiCacheFields, aivenFields, azureFields)
	default:
		return nil
	}

	var missing []string
	for _, f := range required {
		if !attrSet(d, f) {
			missing = append(missing, f)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("engine %q requires: %s", engine, strings.Join(missing, ", "))
	}

	var present []string
	for _, f := range forbidden {
		if attrSet(d, f) {
			present = append(present, f)
		}
	}
	if len(present) > 0 {
		return fmt.Errorf("engine %q does not allow: %s", engine, strings.Join(present, ", "))
	}

	switch engine {
	case engineElastiCache:
		return validateElastiCacheAPICredentials(d)
	case engineAzureManagedRedis:
		return validateAzureAppCredentials(d)
	case engineRedisCloud:
		// A Redis Cloud database has only database 0.
		if d.Get("database").(int) != 0 {
			return fmt.Errorf("engine %q requires database 0", engineRedisCloud)
		}
		return validateRedisCloudAPIKey(d)
	}

	return nil
}

// validateRedisCloudAPIKey enforces the API's rule that a new api_key comes
// with a new api_secret_key: the user key is issued under one account. A
// create, including the replacement an engine change plans, has none stored.
func validateRedisCloudAPIKey(d *schema.ResourceDiff) error {
	if d.Id() == "" || d.HasChange("engine") || !d.HasChange("api_key") {
		return nil
	}
	if d.HasChange("api_secret_key") || d.HasChange("api_secret_key_wo_version") {
		return nil
	}
	return errors.New(
		"changing api_key requires a new api_secret_key (or api_secret_key_wo with a bumped api_secret_key_wo_version)")
}

// validateElastiCacheAPICredentials enforces the API's pair rule: access_key_id
// and secret_access_key are both set or both omitted (omit both for WIF).
func validateElastiCacheAPICredentials(d *schema.ResourceDiff) error {
	if attrSet(d, "access_key_id") != attrSet(d, "secret_access_key") {
		return fmt.Errorf("engine %q requires access_key_id and secret_access_key to both be set or both be omitted "+
			"(omit both to use AWS workload identity federation)", engineElastiCache)
	}
	return nil
}

// validateAzureAppCredentials enforces the two rules the API applies to the
// azure_managed_redis app credentials: client_id and client_secret come as a
// pair (omit both to fall back to the access-manager's default Azure
// credentials), and a stored secret is issued for one app in one tenant, so
// re-pointing either half requires a fresh secret. The second rule applies only
// when a pair is stored: with none there is no secret to keep fresh.
func validateAzureAppCredentials(d *schema.ResourceDiff) error {
	hasID := attrSet(d, "client_id")
	hasSecret := attrSet(d, "client_secret")
	if hasID != hasSecret {
		return fmt.Errorf("engine %q requires client_id and client_secret to both be set or both be omitted "+
			"(omit both to use the access-manager's default Azure credentials)", engineAzureManagedRedis)
	}

	if d.Id() == "" || d.HasChange("engine") {
		return nil
	}
	// The pair check above still demands both halves when one is being adopted.
	if stored, _ := d.GetChange("client_id"); stored.(string) == "" {
		return nil
	}
	var rebound []string
	for _, f := range []string{"client_id", "tenant_id"} {
		if d.HasChange(f) {
			rebound = append(rebound, f)
		}
	}
	// A rotation is signalled by the plain secret changing or by the write-only
	// secret's version being bumped; the write-only value itself is not in state.
	secretResent := d.HasChange("client_secret") || d.HasChange("client_secret_wo_version")
	if len(rebound) > 0 && !secretResent {
		return fmt.Errorf("changing %s requires a new client_secret (or client_secret_wo with a bumped client_secret_wo_version)",
			strings.Join(rebound, ", "))
	}

	return nil
}

// attrSet reports whether attr is configured. Each secret may be supplied via
// its plain attribute or its write-only counterpart, so either counts as set.
func attrSet(d *schema.ResourceDiff, attr string) bool {
	switch attr {
	case "password":
		return rawSet(d, "password") || rawSet(d, "password_wo")
	case "secret_access_key":
		return rawSet(d, "secret_access_key") || rawSet(d, "secret_access_key_wo")
	case "token":
		return rawSet(d, "token") || rawSet(d, "token_wo")
	case "client_secret":
		return rawSet(d, "client_secret") || rawSet(d, "client_secret_wo")
	case "api_secret_key":
		return rawSet(d, "api_secret_key") || rawSet(d, "api_secret_key_wo")
	default:
		return rawSet(d, attr)
	}
}

// rawSet reports whether attr is configured in raw config. An unknown value (a
// reference resolved at apply, e.g. random_password.x.result) counts as set and
// is validated by the backend; null does not, so schema defaults stay unset.
func rawSet(d *schema.ResourceDiff, attr string) bool {
	rc := d.GetRawConfig()
	if rc.IsNull() {
		return false
	}
	v := rc.GetAttr(attr)
	if v.IsNull() {
		return false
	}
	if !v.IsKnown() {
		return true
	}
	if v.Type() == cty.String {
		return v.AsString() != ""
	}
	return true
}

func resourceCreate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)

	deploymentIDs := make([]string, 0)
	if v, ok := d.GetOk("deployment_ids"); ok {
		for _, item := range v.([]any) {
			deploymentIDs = append(deploymentIDs, item.(string))
		}
	}

	engine := d.Get("engine").(string)
	input := &client.CreateRedisAccessCredentialInput{
		Name:          d.Get("name").(string),
		Description:   d.Get("description").(string),
		Tags:          resourcetags.Get(d),
		DeploymentIDs: deploymentIDs,
		SecretStoreID: d.Get("secret_store_id").(string),
		Engine:        engine,
	}

	switch engine {
	case engineAiven:
		// The aiven engine resolves host/port and mints the user via the Aiven
		// API, so only project/service_name/token are sent.
		input.Project = d.Get("project").(string)
		input.ServiceName = d.Get("service_name").(string)
		input.Token = writeonly.GetString(d, "token", "token_wo")
	case engineAzureManagedRedis:
		// Hush resolves host/port from ARM and mints Entra ID service
		// principals, so only the Azure locators and the optional app
		// credentials are sent.
		input.TenantID = d.Get("tenant_id").(string)
		input.SubscriptionID = d.Get("subscription_id").(string)
		input.ResourceGroup = d.Get("resource_group").(string)
		input.ClusterName = d.Get("cluster_name").(string)
		input.ClientID = d.Get("client_id").(string)
		input.ClientSecret = writeonly.GetString(d, "client_secret", "client_secret_wo")
	case engineRedisCloud:
		// Hush manages the users through the Redis Cloud API, so no username or
		// password is sent; the connection fields are delivered to the workload.
		db := d.Get("database").(int)
		input.Host = d.Get("host").(string)
		input.Port = d.Get("port").(int)
		input.Database = &db
		input.TLS = d.Get("tls").(bool)
		if v, ok := d.GetOk("tls_ca"); ok {
			input.TLSCA = v.(string)
		}
		input.APIKey = d.Get("api_key").(string)
		input.APISecretKey = writeonly.GetString(d, "api_secret_key", "api_secret_key_wo")
		input.RedisCloudSubscriptionID = d.Get("redis_cloud_subscription_id").(int)
		input.DatabaseID = d.Get("database_id").(int)
	default:
		// redis and elasticache share the connection fields.
		db := d.Get("database").(int)
		input.Host = d.Get("host").(string)
		input.Port = d.Get("port").(int)
		input.Database = &db
		input.TLS = d.Get("tls").(bool)
		if v, ok := d.GetOk("username"); ok {
			input.Username = v.(string)
		}
		if v, ok := d.GetOk("tls_ca"); ok {
			input.TLSCA = v.(string)
		}
		if v, ok := d.GetOk("cache_engine"); ok {
			input.CacheEngine = v.(string)
		}
		if v, ok := d.GetOk("region"); ok {
			input.Region = v.(string)
		}
		if v, ok := d.GetOk("user_group_id"); ok {
			input.UserGroupID = v.(string)
		}
		if v, ok := d.GetOk("access_key_id"); ok {
			input.AccessKeyID = v.(string)
		}
		input.Password = writeonly.GetString(d, "password", "password_wo")
		input.SecretAccessKey = writeonly.GetString(d, "secret_access_key", "secret_access_key_wo")
	}

	credential, err := client.CreateRedisAccessCredential(ctx, c, input)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(credential.ID)

	return resourceRead(ctx, d, meta)
}

func resourceRead(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)

	id := d.Id()
	if id == "" {
		if v, ok := d.GetOk("id"); ok {
			id = v.(string)
		}
	}

	if id == "" {
		return diag.Errorf("id is required")
	}

	credential, err := client.GetRedisAccessCredential(ctx, c, id)
	if err != nil {
		if apiErr, ok := err.(*client.APIError); ok && apiErr.StatusCode == http.StatusNotFound {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	d.SetId(credential.ID)

	fields := map[string]any{
		"name":            credential.Name,
		"description":     credential.Description,
		"tags":            resourcetags.Flatten(credential.Tags),
		"deployment_ids":  credential.DeploymentIDs,
		"engine":          credential.Engine,
		"project":         credential.Project,
		"service_name":    credential.ServiceName,
		"tenant_id":       credential.TenantID,
		"client_id":       credential.ClientID,
		"subscription_id": credential.SubscriptionID,
		"resource_group":  credential.ResourceGroup,
		"cluster_name":    credential.ClusterName,
		"type":            string(credential.Type),
		"kind":            credential.Kind,
		"secret_store_id": credential.SecretStoreID,

		"api_key":                     credential.APIKey,
		"redis_cloud_subscription_id": credential.RedisCloudSubscriptionID,
		"database_id":                 credential.DatabaseID,
	}

	// The redis/elasticache connection and AWS fields are unset for the aiven and
	// azure_managed_redis engines; skipping them keeps their schema defaults
	// (e.g. port=6379) in state and avoids a perpetual diff.
	if credential.Engine != engineAiven && credential.Engine != engineAzureManagedRedis {
		fields["host"] = credential.Host
		fields["port"] = credential.Port
		fields["username"] = credential.Username
		fields["database"] = credential.Database
		fields["tls"] = credential.TLS
		fields["tls_ca"] = credential.TLSCA
		fields["cache_engine"] = credential.CacheEngine
		fields["region"] = credential.Region
		fields["user_group_id"] = credential.UserGroupID
		fields["access_key_id"] = credential.AccessKeyID
	}

	for field, value := range fields {
		if err := d.Set(field, value); err != nil {
			return diag.FromErr(err)
		}
	}

	return nil
}

func resourceUpdate(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)
	id := d.Id()

	input := &client.UpdateRedisAccessCredentialInput{}

	if d.HasChange("name") {
		v := d.Get("name").(string)
		input.Name = &v
	}
	if d.HasChange("description") {
		v := d.Get("description").(string)
		input.Description = &v
	}
	input.Tags = resourcetags.Update(d)
	if d.HasChange("secret_store_id") {
		v := d.Get("secret_store_id").(string)
		input.SecretStoreID = client.NewSecretStoreIDUpdate(v)
	}
	switch d.Get("engine").(string) {
	case engineAiven:
		if d.HasChange("project") {
			v := d.Get("project").(string)
			input.Project = &v
		}
		if d.HasChange("service_name") {
			v := d.Get("service_name").(string)
			input.ServiceName = &v
		}
		if d.HasChange("token") || d.HasChange("token_wo") || d.HasChange("token_wo_version") {
			token := writeonly.GetString(d, "token", "token_wo")
			input.Token = &token
		}
	case engineAzureManagedRedis:
		if d.HasChange("tenant_id") {
			v := d.Get("tenant_id").(string)
			input.TenantID = &v
		}
		if d.HasChange("client_id") {
			input.ClientID = client.NewNullableString(d.Get("client_id").(string))
		}
		if d.HasChange("client_secret") || d.HasChange("client_secret_wo") || d.HasChange("client_secret_wo_version") {
			input.ClientSecret = client.NewNullableString(writeonly.GetString(d, "client_secret", "client_secret_wo"))
		}
		if d.HasChange("subscription_id") {
			v := d.Get("subscription_id").(string)
			input.SubscriptionID = &v
		}
		if d.HasChange("resource_group") {
			v := d.Get("resource_group").(string)
			input.ResourceGroup = &v
		}
		if d.HasChange("cluster_name") {
			v := d.Get("cluster_name").(string)
			input.ClusterName = &v
		}
	case engineRedisCloud:
		if d.HasChange("host") {
			v := d.Get("host").(string)
			input.Host = &v
		}
		if d.HasChange("port") {
			v := d.Get("port").(int)
			input.Port = &v
		}
		if d.HasChange("database") {
			v := d.Get("database").(int)
			input.Database = &v
		}
		if d.HasChange("tls") {
			v := d.Get("tls").(bool)
			input.TLS = &v
		}
		if d.HasChange("tls_ca") {
			v := d.Get("tls_ca").(string)
			input.TLSCA = &v
		}
		if d.HasChange("api_key") {
			v := d.Get("api_key").(string)
			input.APIKey = &v
		}
		if d.HasChange("api_secret_key") || d.HasChange("api_secret_key_wo") || d.HasChange("api_secret_key_wo_version") {
			secret := writeonly.GetString(d, "api_secret_key", "api_secret_key_wo")
			input.APISecretKey = &secret
		}
		if d.HasChange("redis_cloud_subscription_id") {
			v := d.Get("redis_cloud_subscription_id").(int)
			input.RedisCloudSubscriptionID = &v
		}
		if d.HasChange("database_id") {
			v := d.Get("database_id").(int)
			input.DatabaseID = &v
		}
	default:
		if d.HasChange("host") {
			v := d.Get("host").(string)
			input.Host = &v
		}
		if d.HasChange("port") {
			v := d.Get("port").(int)
			input.Port = &v
		}
		if d.HasChange("username") {
			v := d.Get("username").(string)
			input.Username = &v
		}
		if d.HasChange("database") {
			v := d.Get("database").(int)
			input.Database = &v
		}
		if d.HasChange("tls") {
			v := d.Get("tls").(bool)
			input.TLS = &v
		}
		if d.HasChange("tls_ca") {
			v := d.Get("tls_ca").(string)
			input.TLSCA = &v
		}
		if d.HasChange("password") || d.HasChange("password_wo") || d.HasChange("password_wo_version") {
			password := writeonly.GetString(d, "password", "password_wo")
			input.Password = &password
		}
		if d.HasChange("cache_engine") {
			v := d.Get("cache_engine").(string)
			input.CacheEngine = &v
		}
		if d.HasChange("region") {
			v := d.Get("region").(string)
			input.Region = &v
		}
		if d.HasChange("user_group_id") {
			v := d.Get("user_group_id").(string)
			input.UserGroupID = &v
		}
		if d.HasChange("access_key_id") {
			v := d.Get("access_key_id").(string)
			input.AccessKeyID = &v
		}
		if d.HasChange("secret_access_key") || d.HasChange("secret_access_key_wo") || d.HasChange("secret_access_key_wo_version") {
			secret := writeonly.GetString(d, "secret_access_key", "secret_access_key_wo")
			input.SecretAccessKey = &secret
		}
	}

	_, err := client.UpdateRedisAccessCredential(ctx, c, id, input)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceRead(ctx, d, meta)
}

func resourceDelete(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
	c := meta.(*client.Client)
	id := d.Id()

	err := client.DeleteAccessCredential(ctx, c, id)
	if err != nil {
		if apiErr, ok := err.(*client.APIError); ok && apiErr.StatusCode == http.StatusNotFound {
			return nil
		}
		return diag.FromErr(err)
	}

	return nil
}
