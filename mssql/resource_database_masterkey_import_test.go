package mssql

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDatabaseMasterkey_Local_PasswordImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseMasterkeyDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseMasterkey(t, "test_import", "login", map[string]interface{}{"database": "master", "password": "V3ryS3cretP@asswd"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseMasterkeyExists("mssql_database_masterkey.test_import"),
				),
			},
			{
				// The import ID must name the password form
				ResourceName:      "mssql_database_masterkey.test_import",
				ImportState:       true,
				ImportStateIdFunc: testAccImportStateId("mssql_database_masterkey.test_import", "", "auth=login"),
				ExpectError:       regexp.MustCompile(`invalid ID format`),
			},
			{
				// A wrong MSSQL_MASTERKEY_PASSWORD is rejected
				PreConfig:         func() { t.Setenv("MSSQL_MASTERKEY_PASSWORD", "0therS3cretP@asswd") },
				ResourceName:      "mssql_database_masterkey.test_import",
				ImportState:       true,
				ImportStateIdFunc: testAccImportStateId("mssql_database_masterkey.test_import", "password", "auth=login"),
				ExpectError:       regexp.MustCompile(`MSSQL_MASTERKEY_PASSWORD does not decrypt the database master key on database \[master\]`),
			},
			{
				// The password is checked and saved in the state, so the imported state matches the created one
				// with nothing ignored
				PreConfig:         func() { t.Setenv("MSSQL_MASTERKEY_PASSWORD", "V3ryS3cretP@asswd") },
				ResourceName:      "mssql_database_masterkey.test_import",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_database_masterkey.test_import", "password", "auth=login"),
			},
		},
	})
}

func TestAccDatabaseMasterkey_Local_PasswordWoImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseMasterkeyDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseMasterkey(t, "test_import_wo", "login", map[string]interface{}{"database": "master", "password_wo": "V3ryS3cretP@asswd", "password_wo_version": 1}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseMasterkeyExists("mssql_database_masterkey.test_import_wo"),
				),
			},
			{
				// password_wo is never in the state, and the import sets password_wo_version from the ID,
				// so the imported state matches the created one with nothing ignored
				ResourceName:      "mssql_database_masterkey.test_import_wo",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_database_masterkey.test_import_wo", "password_wo_version/1", "auth=login"),
			},
			{
				ResourceName:      "mssql_database_masterkey.test_import_wo",
				ImportState:       true,
				ImportStateIdFunc: testAccImportStateId("mssql_database_masterkey.test_import_wo", "password_wo_version/0", "auth=login"),
				ExpectError:       regexp.MustCompile(`Expected a password_wo_version of 1 or more, got: 0`),
			},
		},
	})
}
