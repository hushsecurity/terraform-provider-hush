# An agent running on AWS (e.g. Bedrock AgentCore) that can also act for the
# users a front end signs in for it, for up to 4 hours of work.
resource "hush_service_agent" "summarizer" {
  name                  = "summarizer"
  acts_for_users        = true
  user_session_lifetime = 14400

  aws_iam_role {
    issuer   = "https://a1c0f603-652b-4692-937c-822f21592bdc.tokens.sts.global.api.aws"
    role_arn = "arn:aws:iam::123456789012:role/summarizer-runtime"
  }
}

# An agent only the summarizer may hand off to, with or without a user.
resource "hush_service_agent" "researcher" {
  name           = "researcher"
  acts_for_users = true

  handed_off_by {
    condition {
      match {
        source   = "agent"
        property = "id"
        op       = "eq"
        value    = hush_service_agent.summarizer.id
      }
    }
  }

  aws_iam_role {
    issuer   = "https://a1c0f603-652b-4692-937c-822f21592bdc.tokens.sts.global.api.aws"
    role_arn = "arn:aws:iam::123456789012:role/researcher-runtime"
  }
}

# An agent running in Kubernetes, limited to one cluster's service account.
resource "hush_service_agent" "nightly_report" {
  name = "nightly-report"

  kubernetes {
    issuer          = "https://oidc.eks.eu-central-1.amazonaws.com/id/2881A7E8F2BEE882D793CDE80D900F5F"
    namespace       = "agents"
    service_account = "nightly-report"
  }
}

# One agent for every service account in a trusted namespace, so new
# workloads there sign in without registering each one. A service account
# with its own agent still signs in as that one: the most specific wins.
resource "hush_service_agent" "agents_namespace" {
  name = "agents-namespace"

  kubernetes {
    issuer        = "https://oidc.eks.eu-central-1.amazonaws.com/id/2881A7E8F2BEE882D793CDE80D900F5F"
    namespace     = "agents"
    subject_match = "prefix"
  }
}

# A Cloud Run service or GCE VM, signing in with its service account's ID
# token from the metadata server.
resource "hush_service_agent" "ledger" {
  name = "ledger"

  gcp_service_account {
    service_account_id = "113967457102837486431"
  }
}

# Every Vertex AI Agent Engine agent (deployed with Agent Identity) in a
# project.
resource "hush_service_agent" "vertex_agents" {
  name = "vertex-agents"

  gcp_agent_engine {
    organization_id = "249643991889"
    project_number  = "308478461685"
    subject_match   = "prefix"
  }
}

# Devin sessions of one Devin organization, started through the API only.
# The Devin environment needs Cognition's setup-devin-oidc action.
resource "hush_service_agent" "devin" {
  name = "devin"

  devin {
    organization_id = "org-0cfabd8fda9143ab942fbee55df51060"

    conditions {
      claim = ["devin_trigger"]
      value = "api"
    }
  }
}

# Claude in Slack: every agent of one Claude organization, in one Slack channel.
resource "hush_service_agent" "support_bot" {
  name = "support-bot"

  claude {
    organization_id = "org_0123456789abcdef"

    conditions {
      claim = ["slack_channel_id"]
      value = "C0123456789"
    }
  }
}

# Every Claude Managed Agent of one Claude organization: the issuer is the one
# the wag credential in its Managed Agents vault returns.
resource "hush_service_agent" "managed_agents" {
  name = "managed-agents"

  wag {
    issuer = "https://identity.anthropic.com/issuers/iss_01Hx7rQkPzT9sN3m"
  }
}

# A SPIRE workload, signing in with its JWT-SVID. SPIRE needs jwt_issuer
# set and its OIDC Discovery Provider reachable at that URL.
resource "hush_service_agent" "billing" {
  name = "billing"

  spiffe {
    issuer       = "https://oidc.spire.acme.org"
    trust_domain = "acme.org"
    path         = "/ns/prod/sa/billing"
  }
}

# An Azure AI Foundry agent, signing in with its Entra agent identity. The
# app registration (audience) must issue v2 tokens and be dedicated to Hush.
resource "hush_service_agent" "foundry_helper" {
  name = "foundry-helper"

  azure {
    tenant_id            = "8ea310af-fd38-43b1-8ff6-17df102dc19a"
    service_principal_id = "f845fb9c-55e8-4fc3-b03c-ca3fde64cdcf"
    audience             = "609677e2-6afc-4fc1-a44b-0e5e5d662b3e"
  }
}

# A front end signs users in for the summarizer with this resource.
output "summarizer_resource" {
  value = hush_service_agent.summarizer.resource
}
