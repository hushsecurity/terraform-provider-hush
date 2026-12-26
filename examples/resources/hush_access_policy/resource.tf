# Create an access policy for a PostgreSQL credential
resource "hush_access_policy" "postgres_example" {
  name                 = "prod-db-policy"
  description          = "Access policy for production database"
  enabled              = true
  access_credential_id = hush_postgres_access_credential.example.id
  access_privilege_ids = [hush_postgres_access_privilege.example.id]
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  attestation_criteria {
    type  = "k8s:sa"
    value = "app-service-account"
  }

  # Template: postgresql://${username}:${password}@${host}:${port}/${db_name}
  env_delivery_config {
    name = "DATABASE_URL"
    type = "template"
    key  = "postgresql://$${username}:$${password}@$${host}:$${port}/$${db_name}"
  }
}

# Create an access policy for a MongoDB credential
resource "hush_access_policy" "mongodb_example" {
  name                 = "prod-mongodb-policy"
  description          = "Access policy for production MongoDB"
  enabled              = true
  access_credential_id = hush_mongodb_access_credential.example.id
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  # Template: mongodb://${username}:${password}@${host}:${port}/${db_name}?authSource=${auth_source}
  env_delivery_config {
    name = "MONGODB_URI"
    type = "template"
    key  = "mongodb://$${username}:$${password}@$${host}:$${port}/$${db_name}?authSource=$${auth_source}"
  }
}

# Create an access policy for a MySQL credential
resource "hush_access_policy" "mysql_example" {
  name                 = "prod-mysql-policy"
  description          = "Access policy for production MySQL"
  enabled              = true
  access_credential_id = hush_mysql_access_credential.example.id
  access_privilege_ids = [hush_mysql_access_privilege.example.id]
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  # Template: mysql://${username}:${password}@${host}:${port}/${db_name}
  env_delivery_config {
    name = "MYSQL_URL"
    type = "template"
    key  = "mysql://$${username}:$${password}@$${host}:$${port}/$${db_name}"
  }
}

# Create an access policy for a MariaDB credential
resource "hush_access_policy" "mariadb_example" {
  name                 = "prod-mariadb-policy"
  description          = "Access policy for production MariaDB"
  enabled              = true
  access_credential_id = hush_mariadb_access_credential.example.id
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  # Template: mariadb://${username}:${password}@${host}:${port}/${db_name}
  env_delivery_config {
    name = "MARIADB_URL"
    type = "template"
    key  = "mariadb://$${username}:$${password}@$${host}:$${port}/$${db_name}"
  }
}

# Create an access policy for an OpenAI credential
resource "hush_access_policy" "openai_example" {
  name                 = "prod-openai-policy"
  description          = "Access policy for OpenAI API"
  enabled              = true
  access_credential_id = hush_openai_access_credential.example.id
  access_privilege_ids = [hush_openai_access_privilege.example.id]
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  env_delivery_config {
    name = "OPENAI_API_KEY"
    key  = "api_key"
  }
}

# Create an access policy for a Gemini credential
resource "hush_access_policy" "gemini_example" {
  name                 = "prod-gemini-policy"
  description          = "Access policy for Gemini API"
  enabled              = true
  access_credential_id = hush_gemini_access_credential.example.id
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  env_delivery_config {
    name = "GEMINI_SERVICE_ACCOUNT_KEY"
    key  = "service_account_key"
  }
}

# Create an access policy with volume delivery
resource "hush_access_policy" "volume_example" {
  name                 = "prod-volume-policy"
  description          = "Access policy with volume mount delivery"
  enabled              = true
  access_credential_id = hush_postgres_access_credential.example.id
  access_privilege_ids = [hush_postgres_access_privilege.example.id]
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  volume_delivery_config {
    mount_point = "/etc/secrets"

    item {
      path = "db_password"
      key  = "password"
    }

    item {
      path = "db_username"
      key  = "username"
    }
  }
}

# Create an access policy with volume delivery using templates
resource "hush_access_policy" "volume_template_example" {
  name                 = "prod-volume-template-policy"
  description          = "Access policy with volume mount template delivery"
  enabled              = true
  access_credential_id = hush_postgres_access_credential.example.id
  access_privilege_ids = [hush_postgres_access_privilege.example.id]
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  volume_delivery_config {
    mount_point = "/etc/secrets"

    item {
      path = "db_url"
      type = "template"
      key  = "postgresql://$${username}:$${password}@$${host}:$${port}/$${db_name}"
    }
  }
}

# Create an access policy that delivers a plaintext credential as a file.
# An item without key delivers the secret value.
resource "hush_access_policy" "plaintext_volume_example" {
  name                 = "api-key-file-policy"
  access_credential_id = hush_plaintext_access_credential.example.id
  deployment_ids       = ["dep-example123456789"]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  volume_delivery_config {
    mount_point = "/etc/secrets"

    item {
      path = "api_key"
    }
  }
}

# Create an access policy with AWS WIF delivery (hush_subject)
resource "hush_access_policy" "aws_wif_example" {
  name                 = "prod-aws-wif-policy"
  description          = "Access policy with AWS WIF delivery"
  enabled              = true
  access_credential_id = hush_aws_wif_access_credential.example.id
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  aws_wif_delivery_config {
    role_arn     = "arn:aws:iam::123456789012:role/my-app-role"
    subject_kind = "hush_subject"
    subject      = "my-workload-identity"
  }
}

# Create an access policy with AWS WIF delivery (service_account)
resource "hush_access_policy" "aws_wif_sa_example" {
  name                 = "prod-aws-wif-sa-policy"
  description          = "Access policy with AWS WIF delivery using service account"
  enabled              = true
  access_credential_id = hush_aws_wif_access_credential.example.id
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  attestation_criteria {
    type  = "k8s:sa"
    value = "app-service-account"
  }

  aws_wif_delivery_config {
    role_arn     = "arn:aws:iam::123456789012:role/my-sa-role"
    subject_kind = "service_account"
  }
}

# Create an access policy with GCP WIF delivery (hush_subject)
resource "hush_access_policy" "gcp_wif_example" {
  name                 = "prod-gcp-wif-policy"
  description          = "Access policy with GCP WIF delivery"
  enabled              = true
  access_credential_id = hush_gcp_wif_access_credential.example.id
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  gcp_wif_delivery_config {
    subject_kind                   = "hush_subject"
    subject                        = "my-workload-identity"
    service_account                = "my-sa@my-project.iam.gserviceaccount.com"
    service_account_token_lifetime = 7200
  }
}

# Create an access policy with GCP WIF delivery (service_account)
resource "hush_access_policy" "gcp_wif_sa_example" {
  name                 = "prod-gcp-wif-sa-policy"
  description          = "Access policy with GCP WIF delivery using service account"
  enabled              = true
  access_credential_id = hush_gcp_wif_access_credential.example.id
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  attestation_criteria {
    type  = "k8s:sa"
    value = "app-service-account"
  }

  gcp_wif_delivery_config {
    subject_kind    = "service_account"
    service_account = "my-sa@my-project.iam.gserviceaccount.com"
  }
}

# Create an access policy with Azure WIF delivery
resource "hush_access_policy" "azure_wif_example" {
  name                 = "prod-azure-wif-policy"
  description          = "Access policy with Azure WIF delivery"
  enabled              = true
  access_credential_id = hush_azure_wif_access_credential.example.id
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  azure_wif_delivery_config {
    tenant_id    = "00000000-0000-0000-0000-000000000000"
    client_id    = "11111111-1111-1111-1111-111111111111"
    subject_kind = "hush_subject"
    subject      = "my-workload-identity"
  }
}

# Create an access policy with SDK delivery (credentials retrieved via the Hush SDK)
resource "hush_access_policy" "sdk_example" {
  name                 = "prod-sdk-policy"
  description          = "Access policy delivered to workloads via the Hush SDK"
  enabled              = true
  access_credential_id = hush_postgres_access_credential.example.id
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  sdk_delivery_config {
    secret_name = "prod/db/credentials"

    items {
      name = "username"
      key  = "username"
    }

    items {
      name = "password"
      key  = "password"
    }
  }
}

# Override a value for some of the workloads another policy also matches.
# Both policies deliver API_KEY to the pods labelled track=canary in the
# production namespace, and the higher priority wins there.
resource "hush_access_policy" "api_key_example" {
  name                 = "api-key-policy"
  access_credential_id = hush_plaintext_access_credential.example.id
  deployment_ids       = ["dep-example123456789"]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  env_delivery_config {
    name = "API_KEY"
  }
}

resource "hush_access_policy" "api_key_canary_example" {
  name                 = "api-key-canary-policy"
  priority             = 10
  access_credential_id = hush_plaintext_access_credential.example_write_only.id
  deployment_ids       = ["dep-example123456789"]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  attestation_criteria {
    type  = "k8s:pod-label"
    key   = "track"
    value = "canary"
  }

  env_delivery_config {
    name = "API_KEY"
  }
}

# Create an access policy delivering GitHub App installation tokens. The pod
# gets the token in the file named by HUSH_GITHUB_TOKEN_FILE, gh configured
# through GH_CONFIG_DIR, and git configured to use the token for github.com.
resource "hush_access_policy" "github_app_example" {
  name                 = "prod-github-app-policy"
  description          = "Access policy with GitHub App delivery"
  enabled              = true
  access_credential_id = hush_github_app_access_credential.example.id
  access_privilege_ids = [hush_github_app_access_privilege.example.id]
  deployment_ids       = [hush_deployment.example.id]

  attestation_criteria {
    type  = "k8s:ns"
    value = "production"
  }

  github_app_delivery_config {
    git_credential_helper = true
  }
}

# Create an access policy for an access manager running on EC2 without SPIRE,
# on a deployment of kind systemd. Its workloads identify themselves with the
# AWS web identity token of the instance's role, exchanged with the access
# manager for a session token, rather than a SPIRE identity. The token must come
# from an EC2 instance; aws-ec2:role names the instance profile's role, and the
# other aws-ec2: criteria narrow it down.
resource "hush_access_policy" "ec2_example" {
  name                 = "prod-ec2-payments-policy"
  description          = "Payments service on EC2"
  access_credential_id = hush_plaintext_access_credential.example.id
  deployment_ids       = [hush_deployment.vm.id]
  oidc_provider_id     = hush_oidc_provider.aws.id

  attestation_criteria {
    type  = "aws-ec2:role"
    value = "arn:aws:iam::123456789012:role/payments"
  }

  attestation_criteria {
    type  = "aws-ec2:region"
    value = "eu-west-1"
  }

  attestation_criteria {
    type  = "aws-ec2:role-tag"
    key   = "team"
    value = "payments"
  }

  sdk_delivery_config {
    secret_name = "payments"
    items {
      name = "password"
    }
  }
}
