package mssql

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccServerPermission_Local_BasicImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckServerPermissionDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckServerPermission(t, "test_import", "login", map[string]interface{}{"login_name": "server_perm_login_import", "login_password": "valueIsH8kd$¡", "permissions": `["VIEW SERVER STATE", "VIEW ANY DEFINITION"]`}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServerPermissionExist("mssql_server_permission.test_import", "VIEW ANY DEFINITION", "VIEW SERVER STATE"),
				),
			},
			{
				ResourceName:      "mssql_server_permission.test_import",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_server_permission.test_import", "", "auth=login"),
			},
		},
	})
}
