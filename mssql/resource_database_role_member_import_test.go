package mssql

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDatabaseRoleMember_Local_BasicImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseRoleMemberDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseRoleMember(t, "drm_import", "login", map[string]interface{}{"role_name": "drm_import_role", "members": `["drm_import_user_0", "drm_import_user_1"]`}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseRoleMemberExist("mssql_database_role_member.drm_import", "drm_import_user_0", "drm_import_user_1"),
				),
			},
			{
				ResourceName:      "mssql_database_role_member.drm_import",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_database_role_member.drm_import", "", "auth=login"),
			},
		},
	})
}
