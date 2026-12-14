package mssql

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDatabaseFile_Local_BasicImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseFileDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_import", map[string]map[string]string{
					"data": {"name": "tf_acc_test_dbfile_import_data2", "filename": "/var/opt/mssql/data/tf_acc_test_dbfile_import_data2.ndf", "size_mb": "10"},
					"log":  {"name": "tf_acc_test_dbfile_import_log2", "filename": "/var/opt/mssql/data/tf_acc_test_dbfile_import_log2.ldf", "type": "LOG"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseFileExists("mssql_database_file.data"),
					testAccCheckDatabaseFileExists("mssql_database_file.log"),
				),
			},
			{
				ResourceName:      "mssql_database_file.data",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_database_file.data", "", "auth=login"),
			},
			{
				ResourceName:      "mssql_database_file.log",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_database_file.log", "", "auth=login"),
			},
		},
	})
}
