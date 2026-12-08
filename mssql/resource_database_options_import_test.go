package mssql

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDatabaseOptions_Local_BasicImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseOptionsDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseOptions(t, "test_import", "login", map[string]interface{}{"database": "master", "recovery_model": "FULL"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseOptionsExists("mssql_database_options.test_import"),
				),
			},
			{
				// The import saves the values at import as the original values
				ResourceName:            "mssql_database_options.test_import",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"original_values"},
				ImportStateIdFunc:       testAccImportStateId("mssql_database_options.test_import", "", "auth=login"),
			},
		},
	})
}
