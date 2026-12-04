package cloudflare_access_privilege

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func DataSource() *schema.Resource {
	return &schema.Resource{
		Description: "Use this data source to retrieve information about a Cloudflare access privilege in the Hush Security platform, such as one of the predefined privileges every organization has.",
		ReadContext: resourceRead,
		Schema:      DataSourceSchema(),
	}
}
