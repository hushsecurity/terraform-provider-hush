package oidc_provider

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const dataSourceDescription = "Use this data source to read an existing Hush Security OIDC provider, by ID or by name."

func DataSource() *schema.Resource {
	return &schema.Resource{
		Description: dataSourceDescription,

		ReadContext: oidcProviderRead,
		Schema:      OidcProviderDataSourceSchema(),
	}
}
