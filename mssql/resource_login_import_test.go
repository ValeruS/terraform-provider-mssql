package mssql

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccLogin_Local_BasicImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckLoginDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckLogin(t, "test_import", "login", map[string]interface{}{"login_name": "login_import", "password": "valueIsH8kd$¡"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckLoginExists("mssql_login.test_import"),
				),
			},
			{
				ResourceName:            "mssql_login.test_import",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
				ImportStateIdFunc:       testAccImportStateId("mssql_login.test_import", "", "auth=login"),
			},
		},
	})
}

func TestAccLogin_Local_PasswordWoImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckLoginDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckLogin(t, "test_import_wo", "login", map[string]interface{}{"login_name": "login_import_wo", "password_wo": "valueIsH8kd$¡", "password_wo_version": 1}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckLoginExists("mssql_login.test_import_wo"),
				),
			},
			{
				// password_wo is never in the state, and the import sets password_wo_version from the ID,
				// so the imported state matches the created one with nothing ignored
				ResourceName:      "mssql_login.test_import_wo",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_login.test_import_wo", "password_wo_version/1", "auth=login"),
			},
			{
				ResourceName:      "mssql_login.test_import_wo",
				ImportState:       true,
				ImportStateIdFunc: testAccImportStateId("mssql_login.test_import_wo", "password_wo_version/0", "auth=login"),
				ExpectError:       regexp.MustCompile(`Expected a password_wo_version of 1 or more, got: 0`),
			},
		},
	})
}

func TestAccLogin_Local_PasswordImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckLoginDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckLogin(t, "test_import_pwd", "login", map[string]interface{}{"login_name": "login_import_pwd", "password": "valueIsH8kd$¡"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckLoginExists("mssql_login.test_import_pwd"),
				),
			},
			{
				// A wrong MSSQL_LOGIN_PASSWORD is rejected
				PreConfig:         func() { t.Setenv("MSSQL_LOGIN_PASSWORD", "otherIsH8kd$¡") },
				ResourceName:      "mssql_login.test_import_pwd",
				ImportState:       true,
				ImportStateIdFunc: testAccImportStateId("mssql_login.test_import_pwd", "password", "auth=login"),
				ExpectError:       regexp.MustCompile(`MSSQL_LOGIN_PASSWORD is not the password of login \[login_import_pwd\]`),
			},
			{
				// The password is checked and saved in the state, so the imported state matches the created one
				// with nothing ignored
				PreConfig:         func() { t.Setenv("MSSQL_LOGIN_PASSWORD", "valueIsH8kd$¡") },
				ResourceName:      "mssql_login.test_import_pwd",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_login.test_import_pwd", "password", "auth=login"),
			},
		},
	})
}
