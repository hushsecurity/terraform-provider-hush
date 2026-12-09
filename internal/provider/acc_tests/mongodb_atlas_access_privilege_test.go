package acc_tests

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccResourceMongoDBAtlasAccessPrivilege(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("mongodb_atlas_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: mongodbAtlasAccessPrivilegeStep1(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(
						"hush_mongodb_atlas_access_privilege.test", "id", regexp.MustCompile(`^apr-.+$`),
					),
					resource.TestCheckResourceAttr(
						"hush_mongodb_atlas_access_privilege.test", "name", "test-atlas-priv",
					),
					resource.TestCheckResourceAttr(
						"hush_mongodb_atlas_access_privilege.test", "description", "test atlas privilege",
					),
					resource.TestCheckResourceAttr(
						"hush_mongodb_atlas_access_privilege.test", "grants.0.resource_type", "collection",
					),
					resource.TestCheckResourceAttr(
						"hush_mongodb_atlas_access_privilege.test", "grants.0.privileges.0", "FIND",
					),
					resource.TestCheckResourceAttr(
						"hush_mongodb_atlas_access_privilege.test", "grants.0.privileges.1", "INSERT",
					),
				),
			},
			{
				Config: mongodbAtlasAccessPrivilegeStep2(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(
						"hush_mongodb_atlas_access_privilege.test", "id", regexp.MustCompile(`^apr-.+$`),
					),
					resource.TestCheckResourceAttr(
						"hush_mongodb_atlas_access_privilege.test", "name", "test-atlas-priv-updated",
					),
					resource.TestCheckResourceAttr(
						"hush_mongodb_atlas_access_privilege.test", "description", "updated atlas privilege",
					),
				),
			},
			{
				// built-in roles may replace the grants; read back through
				// the data source, since resource state keeps the planned value
				Config: mongodbAtlasAccessPrivilegeBuiltinRoles() + mongodbAtlasAccessPrivilegeDataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "builtin_roles.#", "1",
					),
					resource.TestCheckTypeSetElemAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "builtin_roles.*", "clusterMonitor",
					),
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "grants.#", "0",
					),
				),
			},
		},
	})
}

func TestAccResourceMongoDBAtlasAccessPrivilege_BuiltinRoles(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("mongodb_atlas_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				// created with built-in roles only; read back through the data
				// source, since resource state keeps the planned value
				Config: mongodbAtlasAccessPrivilegeBuiltinRoles() + mongodbAtlasAccessPrivilegeDataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "builtin_roles.#", "1",
					),
					resource.TestCheckTypeSetElemAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "builtin_roles.*", "clusterMonitor",
					),
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "grants.#", "0",
					),
				),
			},
			{
				ResourceName:      "hush_mongodb_atlas_access_privilege.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// back to grants only, which clears the built-in roles
				Config: mongodbAtlasAccessPrivilegeStep2() + mongodbAtlasAccessPrivilegeDataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "builtin_roles.#", "0",
					),
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "grants.#", "1",
					),
				),
			},
		},
	})
}

func TestAccResourceMongoDBAtlasAccessPrivilege_GrantDb(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("mongodb_atlas_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				// read back through the data source, since resource state
				// keeps the planned value
				Config: mongodbAtlasAccessPrivilegeGrantDb(`db = "analytics"`) +
					mongodbAtlasAccessPrivilegeDataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "grants.0.db", "analytics",
					),
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "grants.1.db", "",
					),
				),
			},
			{
				ResourceName:      "hush_mongodb_atlas_access_privilege.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// removing db falls back to the credential's db_name
				Config: mongodbAtlasAccessPrivilegeGrantDb("") + mongodbAtlasAccessPrivilegeDataSource,
				Check: resource.TestCheckResourceAttr(
					"data.hush_mongodb_atlas_access_privilege.test", "grants.0.db", "",
				),
			},
		},
	})
}

func TestAccResourceMongoDBAtlasAccessPrivilegeValidation(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "hush_mongodb_atlas_access_privilege" "test" {
  name = "test-atlas-priv-empty"
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`name at least one grant or built-in role`),
			},
			{
				Config: `
resource "hush_mongodb_atlas_access_privilege" "test" {
  name          = "test-atlas-priv-bad-role"
  builtin_roles = ["atlasAdmin"]
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected builtin_roles\.\d+ to be one of \["clusterMonitor"\]`),
			},
			{
				// an empty db would be dropped from the request and fall
				// back to the credential's db_name without a word
				Config:      mongodbAtlasAccessPrivilegeGrantDb(`db = ""`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected length of grants\.0\.db to be in the range \(1 - 64\)`),
			},
			{
				Config:      mongodbAtlasAccessPrivilegeGrantDb(`db = "bad/name"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`db must not contain`),
			},
			{
				Config:      mongodbAtlasAccessPrivilegeGrantDb(`db = "` + strings.Repeat("a", 65) + `"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected length of grants\.0\.db to be in the range \(1 - 64\)`),
			},
		},
	})
}

func TestAccDataSourceMongoDBAtlasAccessPrivilege(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProviderFactories: providerFactories,
		CheckDestroy:      validateResourceDestroyed("mongodb_atlas_access_privilege", "v1/access_privileges"),
		Steps: []resource.TestStep{
			{
				Config: mongodbAtlasAccessPrivilegeStep1() + mongodbAtlasAccessPrivilegeDataSource,
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "id", regexp.MustCompile(`^apr-.+$`),
					),
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "name", "test-atlas-priv",
					),
					resource.TestCheckResourceAttr(
						"data.hush_mongodb_atlas_access_privilege.test", "grants.0.resource_type", "collection",
					),
				),
			},
		},
	})
}

func mongodbAtlasAccessPrivilegeStep1() string {
	return `
resource "hush_mongodb_atlas_access_privilege" "test" {
  name        = "test-atlas-priv"
  description = "test atlas privilege"

  grants {
    privileges     = ["FIND", "INSERT"]
    resource_type  = "collection"
    resource_names = ["users"]
  }
}
`
}

func mongodbAtlasAccessPrivilegeStep2() string {
	return `
resource "hush_mongodb_atlas_access_privilege" "test" {
  name        = "test-atlas-priv-updated"
  description = "updated atlas privilege"

  grants {
    privileges     = ["FIND", "INSERT"]
    resource_type  = "collection"
    resource_names = ["users"]
  }
}
`
}

func mongodbAtlasAccessPrivilegeBuiltinRoles() string {
	return `
resource "hush_mongodb_atlas_access_privilege" "test" {
  name          = "test-atlas-priv-updated"
  description   = "updated atlas privilege"
  builtin_roles = ["clusterMonitor"]
}
`
}

func mongodbAtlasAccessPrivilegeGrantDb(db string) string {
	return `
resource "hush_mongodb_atlas_access_privilege" "test" {
  name = "test-atlas-priv-grant-db"

  grants {
    privileges     = ["FIND"]
    resource_type  = "collection"
    resource_names = ["events"]
    ` + db + `
  }

  grants {
    privileges    = ["FIND", "LIST_SEARCH_INDEXES"]
    resource_type = "database"
  }
}
`
}

const mongodbAtlasAccessPrivilegeDataSource = `
data "hush_mongodb_atlas_access_privilege" "test" {
  id = hush_mongodb_atlas_access_privilege.test.id
}
`
