package acc_tests

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const (
	agentAWSIssuer = "https://a1c0f603.tokens.sts.global.api.aws"
	agentTenant    = "8ea310af-fd38-43b1-8ff6-17df102dc19a"
	agentSP        = "1255db70-bd31-4355-86f6-fadfb99d9279"
	agentApp       = "609677e2-6afc-4fc1-a44b-0e5e5d662b3e"
)

// agentHolds checks the credential types heimdall holds for an agent.
func agentHolds(name string, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		slices.Sort(want)
		if got := agentsFake.credentialTypes(name); !slices.Equal(got, want) {
			return fmt.Errorf("%s holds %v, want %v", name, got, want)
		}
		return nil
	}
}

// agentHandedOffBy checks the handed_off_by the server holds, as JSON.
func agentHandedOffBy(name, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		agentsFake.mu.Lock()
		defer agentsFake.mu.Unlock()
		for _, agent := range agentsFake.agents {
			if agent["name"] == name {
				if got, _ := json.Marshal(agent["handed_off_by"]); string(got) != want {
					return fmt.Errorf("%s handed_off_by is %s, want %s", name, got, want)
				}
				return nil
			}
		}
		return fmt.Errorf("no agent %s", name)
	}
}

func agentsDestroyed(*terraform.State) error {
	agentsFake.mu.Lock()
	defer agentsFake.mu.Unlock()
	for id, agent := range agentsFake.agents {
		if agent["name"] == "acc-summarizer" || agent["name"] == "acc-summarizer-2" {
			return fmt.Errorf("agent %s still exists", id)
		}
	}
	return nil
}

const serviceAgentStep1 = `
resource "hush_service_agent" "test" {
  name        = "acc-summarizer"
  description = "Summarizes tickets"

  aws_iam_role {
    issuer   = "` + agentAWSIssuer + `"
    role_arn = "arn:aws:iam::123456789012:role/summarizer"
  }

  azure {
    tenant_id            = "` + agentTenant + `"
    service_principal_id = "` + agentSP + `"
    audience             = "` + agentApp + `"

    conditions {
      claim = ["xms_mirid"]
      op    = "sfx"
      value = "/summarizer"
    }
  }
}

resource "hush_service_agent_client_secret" "test" {
  agent_id = hush_service_agent.test.id
}
`

// Renamed and acting for users; the AWS role goes, a Kubernetes service
// account and a plain OIDC identity come, and the Azure credential changes,
// which replaces it. The client secret is managed apart and stays.
const serviceAgentStep2 = `
resource "hush_service_agent" "test" {
  name                  = "acc-summarizer-2"
  acts_for_users        = true
  user_session_lifetime = 3600

  user_tokens {
    audiences = ["appwayweb", "clientworksweb"]
  }

  assignment {
    condition {
      match {
        source   = "user"
        property = "groups"
        op       = "in"
        values   = ["finance", "advisors"]
      }
    }
  }

  handed_off_by {
    condition {
      match {
        source   = "agent"
        property = "id"
        op       = "in"
        values   = ["agt-concierge", "agt-triage"]
      }
    }
  }

  kubernetes {
    issuer          = "https://oidc.eks.eu-central-1.amazonaws.com/id/ABC"
    namespace       = "agents"
    service_account = "summarizer"
  }

  oidc {
    issuer  = "https://token.actions.githubusercontent.com"
    subject = "repo:acme/summarizer:ref:refs/heads/main"
  }

  azure {
    tenant_id            = "` + agentTenant + `"
    service_principal_id = "` + agentSP + `"
    audience             = "` + agentApp + `"
  }
}

resource "hush_service_agent_client_secret" "test" {
  agent_id = hush_service_agent.test.id
}

data "hush_service_agent" "by_name" {
  name = hush_service_agent.test.name
}

data "hush_service_agent" "by_id" {
  id = hush_service_agent.test.id
}
`

func TestAccServiceAgent(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: serviceAgentStep1,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_service_agent.test", "description", "Summarizes tickets"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "enabled", "true"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "acts_for_users", "false"),
					resource.TestMatchResourceAttr("hush_service_agent.test", "resource",
						regexp.MustCompile(`/v1/agents/agt-`)),
					resource.TestCheckResourceAttr("hush_service_agent.test", "aws_iam_role.#", "1"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "azure.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "azure.*",
						map[string]string{"audience": agentApp, "conditions.0.op": "sfx"}),
					resource.TestMatchResourceAttr("hush_service_agent_client_secret.test", "secret",
						regexp.MustCompile(`^hush_as_`)),
					resource.TestCheckResourceAttrSet("hush_service_agent_client_secret.test", "hint"),
					agentHolds("acc-summarizer", "aws_iam_role", "azure", "client_secret"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "accepts_hand_offs", "true"),
					agentHandedOffBy("acc-summarizer", "null"),
				),
			},
			{
				Config: serviceAgentStep2,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_service_agent.test", "name", "acc-summarizer-2"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "description", ""),
					resource.TestCheckResourceAttr("hush_service_agent.test", "acts_for_users", "true"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "user_tokens.0.audiences.#", "2"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "user_session_lifetime", "3600"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "user_tokens.0.clients.#", "0"),
					resource.TestCheckResourceAttr("hush_service_agent.test",
						"assignment.0.condition.0.match.0.values.#", "2"),
					resource.TestCheckResourceAttr("hush_service_agent.test",
						"handed_off_by.0.condition.0.match.0.values.1", "agt-triage"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "aws_iam_role.#", "0"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "kubernetes.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "azure.*",
						map[string]string{"conditions.#": "0"}),
					resource.TestMatchResourceAttr("hush_service_agent_client_secret.test", "secret",
						regexp.MustCompile(`^hush_as_`)),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "oidc.*",
						map[string]string{"issuer": "https://token.actions.githubusercontent.com"}),
					agentHolds("acc-summarizer-2", "azure", "client_secret", "kubernetes", "oidc"),
					resource.TestCheckResourceAttrPair("data.hush_service_agent.by_name", "id",
						"hush_service_agent.test", "id"),
					resource.TestCheckResourceAttr("data.hush_service_agent.by_name", "kubernetes.#", "1"),
					resource.TestCheckResourceAttr("data.hush_service_agent.by_id", "name", "acc-summarizer-2"),
					resource.TestCheckResourceAttr("data.hush_service_agent.by_id", "oidc.#", "1"),
					resource.TestCheckResourceAttr("data.hush_service_agent.by_id",
						"handed_off_by.0.condition.0.match.0.source", "agent"),
				),
			},
			{
				// Dropping the blocks clears them on the server.
				Config: strings.Replace(strings.Replace(serviceAgentStep2, "  user_session_lifetime = 3600\n", "", 1), `  user_tokens {
    audiences = ["appwayweb", "clientworksweb"]
  }

  assignment {
    condition {
      match {
        source   = "user"
        property = "groups"
        op       = "in"
        values   = ["finance", "advisors"]
      }
    }
  }

  handed_off_by {
    condition {
      match {
        source   = "agent"
        property = "id"
        op       = "in"
        values   = ["agt-concierge", "agt-triage"]
      }
    }
  }

`, "  accepts_hand_offs = false\n", 1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_service_agent.test", "accepts_hand_offs", "false"),
					agentHandedOffBy("acc-summarizer-2", "[]"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "user_tokens.#", "0"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "user_session_lifetime", "0"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "assignment.#", "0"),
					resource.TestCheckResourceAttr("hush_service_agent.test", "handed_off_by.#", "0"),
				),
			},
			{
				ResourceName:      "hush_service_agent.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The secret comes back only when it is created.
				ResourceName:            "hush_service_agent_client_secret.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"secret"},
			},
		},
	})
}

func TestAccServiceAgentRefusesBadInput(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "hush_service_agent" "bad" {
  name = "acc-bad"
  azure {
    tenant_id            = "8EA310AF-FD38-43B1-8FF6-17DF102DC19A"
    service_principal_id = "` + agentSP + `"
    audience             = "api://hush"
  }
}`,
				ExpectError: regexp.MustCompile(`must be a lowercase GUID`),
			},
			{
				Config: `
resource "hush_service_agent" "bad" {
  name              = "acc-bad"
  accepts_hand_offs = false
  handed_off_by {
    condition {
      match {
        source   = "agent"
        property = "id"
        op       = "eq"
        value    = "agt-concierge"
      }
    }
  }
}`,
				ExpectError: regexp.MustCompile(`handed_off_by needs accepts_hand_offs`),
			},
			{
				Config: `
resource "hush_service_agent" "bad" {
  name = "acc-bad"
  aws_iam_role {
    issuer   = "http://insecure.example.com"
    role_arn = "arn:aws:iam::123456789012:user/alice"
  }
}`,
				ExpectError: regexp.MustCompile(`must be an IAM role ARN`),
			},
			{
				Config: `
resource "hush_service_agent" "bad" {
  name = "acc-bad"
  user_tokens {}
}`,
				ExpectError: regexp.MustCompile(`give audiences, clients or both`),
			},
			{
				Config: `
resource "hush_service_agent" "bad" {
  name = "acc-bad"
  assignment {
    condition {
      match {
        source   = "agent"
        property = "id"
        op       = "eq"
        value    = "agt-other"
      }
    }
  }
}`,
				ExpectError: regexp.MustCompile(`expected assignment.0.condition.0.match.0.source to be one of`),
			},
			{
				Config: `
resource "hush_service_agent" "bad" {
  name = "acc-bad"
  handed_off_by {
    condition {
      match {
        source   = "user"
        property = "email"
        op       = "eq"
        value    = "alice@example.com"
      }
    }
  }
}`,
				ExpectError: regexp.MustCompile(`expected handed_off_by.0.condition.0.match.0.source to be one of`),
			},
			{
				Config: `
resource "hush_service_agent" "bad" {
  name = "acc-bad"
  handed_off_by {
    condition {
      match {
        source   = "agent"
        property = "name"
        op       = "eq"
        value    = "concierge"
      }
    }
  }
}`,
				ExpectError: regexp.MustCompile(`handed_off_by\[0\]\.condition\[0\]\.match\[0\]: an agent match can only compare`),
			},
		},
	})
}

func TestAccServiceAgentRefusesBadPlans(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "hush_service_agent" "bad" {
  name = "acc-bad"
  kubernetes {
    issuer          = "https://oidc.example.com"
    namespace       = "agents"
    service_account = "summarizer"
  }
  kubernetes {
    issuer          = "https://oidc.example.com"
    namespace       = "agents"
    service_account = "summarizer"
    conditions {
      claim = ["aud"]
      value = "hush"
    }
  }
}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`the same identity is written twice`),
			},
			{
				// heimdall binds the issuer and subject, whatever the block.
				Config: `
resource "hush_service_agent" "bad" {
  name = "acc-bad"
  kubernetes {
    issuer          = "https://oidc.example.com"
    namespace       = "agents"
    service_account = "summarizer"
  }
  oidc {
    issuer  = "https://oidc.example.com"
    subject = "system:serviceaccount:agents:summarizer"
  }
}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`the same identity is written twice`),
			},
			{
				// A namespace prefix is an identity of its own.
				Config: `
resource "hush_service_agent" "bad" {
  name = "acc-bad"
  kubernetes {
    issuer        = "https://oidc.example.com"
    namespace     = "agents"
    subject_match = "prefix"
  }
  kubernetes {
    issuer        = "https://oidc.example.com"
    namespace     = "agents"
    subject_match = "prefix"
    conditions {
      claim = ["aud"]
      value = "hush"
    }
  }
}`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`the same identity is written twice`),
			},
			{
				Config:      oidcAgent("acc-bad", 0, 11),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`at most 10 identities, got 11`),
			},
		},
	})
}

// oidcAgent writes an agent with OIDC identities for subjects from..to-1.
func oidcAgent(name string, from, to int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "resource \"hush_service_agent\" \"test\" {\n  name = %q\n", name)
	for i := from; i < to; i++ {
		fmt.Fprintf(&b, "  oidc {\n    issuer  = \"https://oidc.example.com\"\n    subject = \"workload-%d\"\n  }\n", i)
	}
	b.WriteString("}\n")
	return b.String()
}

// At heimdall's limit, a changed identity can't be added before the old one
// goes, so the old one makes room.
func TestAccServiceAgentSwapsAtLimit(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: oidcAgent("acc-summarizer", 0, 10),
				Check:  resource.TestCheckResourceAttr("hush_service_agent.test", "oidc.#", "10"),
			},
			{
				Config: oidcAgent("acc-summarizer", 1, 11),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_service_agent.test", "oidc.#", "10"),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "oidc.*",
						map[string]string{"subject": "workload-10"}),
				),
			},
		},
	})
}

// A user's agent shares the agents API; it is never read as a service agent.
func TestAccServiceAgentRefusesUserAgent(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config:      `data "hush_service_agent" "user" { id = "` + userAgentID + `" }`,
				ExpectError: regexp.MustCompile(`not a service agent`),
			},
			{
				Config:      `data "hush_service_agent" "user" { name = "alice@example.com" }`,
				ExpectError: regexp.MustCompile(`no service agent found with name`),
			},
			{
				Config:        `resource "hush_service_agent" "user" { name = "alice@example.com" }`,
				ResourceName:  "hush_service_agent.user",
				ImportState:   true,
				ImportStateId: userAgentID,
				ExpectError:   regexp.MustCompile(`not a service agent`),
			},
		},
	})
}

// Roles made in the same apply are unknown at plan time; two of them are not
// the same identity.
func TestAccServiceAgentPlansUnknownIdentities(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		ExternalProviders: map[string]resource.ExternalProvider{"terraform": {Source: "terraform.io/builtin/terraform"}},
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: `
resource "terraform_data" "a" {
  input = "arn:aws:iam::123456789012:role/summarizer-a"
}

resource "terraform_data" "b" {
  input = "arn:aws:iam::123456789012:role/summarizer-b"
}

resource "hush_service_agent" "test" {
  name = "acc-summarizer"
  aws_iam_role {
    issuer   = "` + agentAWSIssuer + `"
    role_arn = terraform_data.a.output
  }
  aws_iam_role {
    issuer   = "` + agentAWSIssuer + `"
    role_arn = terraform_data.b.output
  }
}`,
				Check: agentHolds("acc-summarizer", "aws_iam_role", "aws_iam_role"),
			},
		},
	})
}

func oidcAgents(subjectA, subjectB string) string {
	agent := func(name, subject string) string {
		return fmt.Sprintf(`
resource "hush_service_agent" %[1]q {
  name = "acc-summarizer-%[1]s"
  oidc {
    issuer  = "https://oidc.example.com"
    subject = %[2]q
  }
}
`, name, subject)
	}
	return agent("a", subjectA) + agent("b", subjectB)
}

// A refused add leaves the agent's old identity in place, and moving an
// identity between agents is refused until the other lets it go.
func TestAccServiceAgentKeepsIdentityWhenAddFails(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{Config: oidcAgents("s1", "s2")},
			{
				Config:      oidcAgents("s2", "s2"),
				ExpectError: regexp.MustCompile(`identity already bound`),
			},
			{Config: oidcAgents("s1", "s2"), PlanOnly: true},
			// A kubernetes block may take over the same identity from an oidc one.
			{Config: oidcAgents("system:serviceaccount:agents:a", "s2")},
			{
				Config: strings.Replace(oidcAgents("system:serviceaccount:agents:a", "s2"), `oidc {
    issuer  = "https://oidc.example.com"
    subject = "system:serviceaccount:agents:a"
  }`, `kubernetes {
    issuer          = "https://oidc.example.com"
    namespace       = "agents"
    service_account = "a"
  }`, 1),
				Check: resource.TestCheckResourceAttr("hush_service_agent.a", "kubernetes.#", "1"),
			},
		},
	})
}

const serviceAgentPrefixes = `
resource "hush_service_agent" "test" {
  name = "acc-summarizer"

  kubernetes {
    issuer        = "https://oidc.eks.eu-central-1.amazonaws.com/id/ABC"
    namespace     = "agents"
    subject_match = "prefix"
  }

  aws_iam_role {
    issuer        = "` + agentAWSIssuer + `"
    role_arn      = "arn:aws:iam::123456789012:role/agents/"
    subject_match = "prefix"
  }

  oidc {
    issuer        = "https://token.actions.githubusercontent.com"
    subject       = "repo:acme/"
    subject_match = "prefix"
  }
}
`

func TestAccServiceAgentSubjectPrefixes(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: serviceAgentPrefixes,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "kubernetes.*",
						map[string]string{"namespace": "agents", "service_account": "", "subject_match": "prefix"}),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "aws_iam_role.*",
						map[string]string{"subject_match": "prefix"}),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "oidc.*",
						map[string]string{"subject": "repo:acme/", "subject_match": "prefix"}),
					agentHolds("acc-summarizer", "aws_iam_role", "kubernetes", "oidc"),
				),
			},
			{
				ResourceName:      "hush_service_agent.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func k8sAgent(block string) string {
	return `
resource "hush_service_agent" "test" {
  name = "acc-summarizer"
  kubernetes {
    issuer    = "https://oidc.eks.eu-central-1.amazonaws.com/id/ABC"
    namespace = "agents"
` + block + `
  }
}`
}

// An edit the API refuses must not cost the identity it replaces.
func TestAccServiceAgentRestoresRefusedReplacement(t *testing.T) {
	exact := k8sAgent(`service_account = "summarizer"`)
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{Config: exact, Check: agentHolds("acc-summarizer", "kubernetes")},
			{
				Config:      k8sAgent("service_account = \"summarizer\"\nsubject_match = \"prefix\""),
				ExpectError: regexp.MustCompile(`subject_match must match service_account`),
			},
			{
				// Checked before this step's apply could add it back.
				PreConfig: func() {
					if got := agentsFake.credentialTypes("acc-summarizer"); !slices.Equal(got, []string{"kubernetes"}) {
						t.Fatalf("after the refused edit the agent holds %v, want [kubernetes]", got)
					}
				},
				Config: exact,
				Check: resource.ComposeTestCheckFunc(
					agentHolds("acc-summarizer", "kubernetes"),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "kubernetes.*",
						map[string]string{"service_account": "summarizer", "subject_match": "exact"}),
				),
			},
		},
	})
}

const serviceAgentSpiffe = `
resource "hush_service_agent" "test" {
  name = "acc-summarizer"

  spiffe {
    issuer       = "https://oidc.acme.org"
    trust_domain = "acme.org"
    path         = "/ns/prod/sa/summarizer"
  }

  spiffe {
    issuer        = "https://oidc.acme.org"
    trust_domain  = "acme.org"
    path          = "/ns/ci/"
    subject_match = "prefix"
  }

  spiffe {
    issuer        = "https://oidc.other.org"
    trust_domain  = "other.org"
    subject_match = "prefix"
  }
}
`

func TestAccServiceAgentSpiffe(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: serviceAgentSpiffe,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_service_agent.test", "spiffe.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "spiffe.*",
						map[string]string{"trust_domain": "other.org", "path": "", "subject_match": "prefix"}),
					agentHolds("acc-summarizer", "spiffe", "spiffe", "spiffe"),
				),
			},
			{
				ResourceName:      "hush_service_agent.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccServiceAgentSpiffeWholeDomainTwice(t *testing.T) {
	whole := `
  spiffe {
    issuer        = "https://oidc.acme.org"
    trust_domain  = "acme.org"
    subject_match = "prefix"
  }`
	pairs := []string{
		whole + strings.Replace(whole, "prefix\"", "prefix\"\n    conditions {\n      claim = [\"x\"]\n      value = \"y\"\n    }", 1),
		whole + `
  oidc {
    issuer        = "https://oidc.acme.org"
    subject       = "spiffe://acme.org/"
    subject_match = "prefix"
  }`,
	}
	for _, blocks := range pairs {
		resource.Test(t, resource.TestCase{
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{{
				Config:      "resource \"hush_service_agent\" \"test\" {\n  name = \"acc-summarizer\"" + blocks + "\n}",
				ExpectError: regexp.MustCompile(`the same identity is written twice`),
			}},
		})
	}
}

func TestAccServiceAgentSpiffeValidation(t *testing.T) {
	bad := map[string]string{
		`trust_domain = "Acme.org"`:                       `lowercase SPIFFE trust domain`,
		`trust_domain = "acme..org"`:                      `lowercase SPIFFE trust domain`,
		"trust_domain = \"acme.org\"\npath = \"ns\"":      `must be a SPIFFE ID path`,
		"trust_domain = \"acme.org\"\npath = \"/a/../b\"": `must not have . or .. segments`,
	}
	for block, want := range bad {
		resource.Test(t, resource.TestCase{
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{{
				Config: `
resource "hush_service_agent" "test" {
  name = "acc-summarizer"
  spiffe {
    issuer = "https://oidc.acme.org"
    ` + block + `
  }
}`,
				ExpectError: regexp.MustCompile(want),
			}},
		})
	}
}

const serviceAgentGCP = `
resource "hush_service_agent" "test" {
  name = "acc-summarizer"

  gcp_service_account {
    service_account_id = "113967457102837486431"
  }

  gcp_service_account {
    service_account_id    = "104512330867261540012"
    service_account_email = "summarizer@acme-prod.iam.gserviceaccount.com"
  }
}
`

func TestAccServiceAgentGCP(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: serviceAgentGCP,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "gcp_service_account.*",
						map[string]string{"service_account_id": "113967457102837486431", "service_account_email": ""}),
					agentHolds("acc-summarizer", "gcp_service_account", "gcp_service_account"),
				),
			},
			{
				ResourceName:      "hush_service_agent.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccServiceAgentGCPValidation(t *testing.T) {
	bad := map[string]string{
		`service_account_id = "summarizer@acme.iam.gserviceaccount.com"`:                         `numeric unique ID`,
		"service_account_id = \"1\"\nservice_account_email = \"a@acme.com\"":                     `service account email`,
		"service_account_id = \"1\"\nservice_account_email = \"A@acme.iam.gserviceaccount.com\"": `service account email`,
	}
	for block, want := range bad {
		resource.Test(t, resource.TestCase{
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{{
				Config:      "resource \"hush_service_agent\" \"test\" {\n  name = \"acc-summarizer\"\n  gcp_service_account {\n    " + block + "\n  }\n}",
				ExpectError: regexp.MustCompile(want),
			}},
		})
	}
}

// A gcp_service_account block and an oidc block for the same account collide.
func TestAccServiceAgentGCPSameAsOIDC(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "hush_service_agent" "test" {
  name = "acc-summarizer"
  gcp_service_account {
    service_account_id = "113967457102837486431"
  }
  oidc {
    issuer  = "https://accounts.google.com"
    subject = "113967457102837486431"
  }
}`,
			ExpectError: regexp.MustCompile(`the same identity is written twice`),
		}},
	})
}

const serviceAgentGCPAgent = `
resource "hush_service_agent" "test" {
  name = "acc-summarizer"

  gcp_agent_engine {
    organization_id = "249643991889"
    project_number  = "308478461685"
    location        = "us-central1"
    engine_id       = "351341518952333312"
  }

  gcp_agent_engine {
    organization_id = "249643991889"
    project_number  = "308478461685"
    subject_match   = "prefix"
  }

  gcp_agent_engine {
    project_number = "102030405060"
    location       = "europe-west4"
    subject_match  = "prefix"
  }
}
`

func TestAccServiceAgentGCPAgent(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: serviceAgentGCPAgent,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_service_agent.test", "gcp_agent_engine.#", "3"),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "gcp_agent_engine.*",
						map[string]string{"organization_id": "", "location": "europe-west4", "engine_id": "", "subject_match": "prefix"}),
					agentHolds("acc-summarizer", "gcp_agent_engine", "gcp_agent_engine", "gcp_agent_engine"),
				),
			},
			{
				ResourceName:      "hush_service_agent.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// A gcp_agent_engine block and the spiffe block it derives collide, with
// and without an organization.
func TestAccServiceAgentGCPAgentSameAsSpiffe(t *testing.T) {
	noOrg := `
resource "hush_service_agent" "test" {
  name = "acc-summarizer"
  gcp_agent_engine {
    project_number = "308478461685"
    location       = "us-central1"
    engine_id      = "7"
  }
  spiffe {
    issuer       = "https://sts.googleapis.com/v1/projects/308478461685/locations/global/workloadIdentityPools/agents.global.proj-308478461685.system.id.goog"
    trust_domain = "agents.global.proj-308478461685.system.id.goog"
    path         = "/resources/aiplatform/projects/308478461685/locations/us-central1/reasoningEngines/7"
  }
}`
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{{
			Config:      noOrg,
			ExpectError: regexp.MustCompile(`the same identity is written twice`),
		}, {
			Config: `
resource "hush_service_agent" "test" {
  name = "acc-summarizer"
  gcp_agent_engine {
    organization_id = "249643991889"
    project_number  = "308478461685"
    location        = "us-central1"
    engine_id       = "351341518952333312"
  }
  spiffe {
    issuer       = "https://sts.googleapis.com/v1/organizations/249643991889/locations/global/workloadIdentityPools/agents.global.org-249643991889.system.id.goog"
    trust_domain = "agents.global.org-249643991889.system.id.goog"
    path         = "/resources/aiplatform/projects/308478461685/locations/us-central1/reasoningEngines/351341518952333312"
  }
}`,
			ExpectError: regexp.MustCompile(`the same identity is written twice`),
		}},
	})
}

func TestAccServiceAgentGCPAgentValidation(t *testing.T) {
	bad := map[string]string{
		`project_number = "my-project"`:                     `numeric project number`,
		"project_number = \"1\"\nlocation = \"US Central\"": `must be a region`,
		"project_number = \"1\"\norganization_id = \"org\"": `must be numeric`,
	}
	for block, want := range bad {
		resource.Test(t, resource.TestCase{
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{{
				Config:      "resource \"hush_service_agent\" \"test\" {\n  name = \"acc-summarizer\"\n  gcp_agent_engine {\n    " + block + "\n  }\n}",
				ExpectError: regexp.MustCompile(want),
			}},
		})
	}
}

const serviceAgentDevin = `
resource "hush_service_agent" "test" {
  name = "acc-devin"

  devin {
    organization_id = "org-0cfabd8fda9143ab942fbee55df51060"
  }

  devin {
    organization_id = "org-1b2c3d"
    issuer          = "https://acme.devinenterprise.com"

    conditions {
      claim = ["devin_trigger"]
      value = "api"
    }
  }
}
`

func TestAccServiceAgentDevin(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: serviceAgentDevin,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_service_agent.test", "devin.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "devin.*",
						map[string]string{"organization_id": "org-0cfabd8fda9143ab942fbee55df51060", "issuer": "https://app.devin.ai"}),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "devin.*",
						map[string]string{"issuer": "https://acme.devinenterprise.com", "conditions.0.value": "api"}),
					agentHolds("acc-devin", "devin", "devin"),
				),
			},
			{
				ResourceName:      "hush_service_agent.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// A devin block and the oidc block it derives collide.
func TestAccServiceAgentDevinSameAsOidc(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{{
			Config: `
resource "hush_service_agent" "test" {
  name = "acc-devin"
  devin {
    organization_id = "org-0cfabd8fda9143ab942fbee55df51060"
  }
  oidc {
    issuer  = "https://app.devin.ai"
    subject = "org_id:org-0cfabd8fda9143ab942fbee55df51060"
  }
}`,
			ExpectError: regexp.MustCompile(`the same identity is written twice`),
		}},
	})
}

const serviceAgentWAG = `
resource "hush_service_agent" "test" {
  name = "acc-wag"

  wag {
    issuer = "https://identity.anthropic.com/issuers/iss_01Hx7rQkPzT9sN3m"
  }

  wag {
    issuer  = "https://identity.anthropic.com/issuers/iss_02Bq"
    subject = "wimse://identity.anthropic.com/issuers/iss_02Bq/agent/agent_01"

    conditions {
      claim = ["workspace"]
      value = "wrkspc_prod"
    }
  }
}
`

func TestAccServiceAgentWAG(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: serviceAgentWAG,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_service_agent.test", "wag.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "wag.*",
						map[string]string{"issuer": "https://identity.anthropic.com/issuers/iss_01Hx7rQkPzT9sN3m", "subject": ""}),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "wag.*",
						map[string]string{"subject": "wimse://identity.anthropic.com/issuers/iss_02Bq/agent/agent_01", "conditions.0.value": "wrkspc_prod"}),
					agentHolds("acc-wag", "wag", "wag"),
				),
			},
			{
				ResourceName:      "hush_service_agent.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

const serviceAgentClaude = `
resource "hush_service_agent" "test" {
  name = "acc-claude"

  claude {
    organization_id = "org_0123456789abcdef"

    conditions {
      claim = ["slack_channel_id"]
      value = "C0123456789"
    }
  }

  claude {
    organization_id = "org_fedcba9876543210"
    agent_id        = "cagt_01Mz4kVnXr8TqWb2pLsJ7hYe"
  }
}
`

func TestAccServiceAgentClaude(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      agentsDestroyed,
		Steps: []resource.TestStep{
			{
				Config: serviceAgentClaude,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("hush_service_agent.test", "claude.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "claude.*",
						map[string]string{"organization_id": "org_0123456789abcdef", "agent_id": "", "conditions.0.value": "C0123456789"}),
					resource.TestCheckTypeSetElemNestedAttrs("hush_service_agent.test", "claude.*",
						map[string]string{"organization_id": "org_fedcba9876543210", "agent_id": "cagt_01Mz4kVnXr8TqWb2pLsJ7hYe"}),
					agentHolds("acc-claude", "claude", "claude"),
				),
			},
			{
				ResourceName:      "hush_service_agent.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
