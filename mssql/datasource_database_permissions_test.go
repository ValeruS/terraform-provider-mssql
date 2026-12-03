package mssql

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDataDatabasePermissions_Local_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDataDatabasePermissionsDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataDataBasepermissions(t, "database", "login", map[string]interface{}{"database": "master", "username": "db_user_perm", "permissions": "[\"REFERENCES\", \"UPDATE\"]", "login_name": "db_login_perm", "login_password": "valueIsH8kd$¡", "roles": "[\"db_owner\"]"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "id", "sqlserver://localhost:1433/master/permission/db_user_perm"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "database", "master"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "permissions.#", "2"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "permissions.0", "REFERENCES"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "permissions.1", "UPDATE"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "server.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.database", "server.0.azure_login.#", "0"),
					resource.TestCheckResourceAttrSet("data.mssql_database_permissions.database", "principal_id"),
				),
			},
		},
	})
}

func TestAccDataDatabasePermissions_Azure_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDataDatabasePermissionsDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataDataBasepermissions(t, "data_azure_test", "azure", map[string]interface{}{"database": "testdb", "username": "azure_user_perm", "permissions": "[\"INSERT\", \"UPDATE\"]", "login_name": "azure_login_perm", "login_password": "valueIsH8kd$¡", "roles": "[\"db_owner\"]"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "id", "sqlserver://"+os.Getenv("TF_ACC_SQL_SERVER")+":1433/testdb/permission/azure_user_perm"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "database", "testdb"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "permissions.#", "2"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "permissions.0", "INSERT"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "permissions.1", "UPDATE"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "server.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "server.0.host", os.Getenv("TF_ACC_SQL_SERVER")),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "server.0.azure_login.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "server.0.azure_login.0.tenant_id", os.Getenv("MSSQL_TENANT_ID")),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "server.0.azure_login.0.client_id", os.Getenv("MSSQL_CLIENT_ID")),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "server.0.azure_login.0.client_secret", os.Getenv("MSSQL_CLIENT_SECRET")),
					resource.TestCheckResourceAttr("data.mssql_database_permissions.data_azure_test", "server.0.login.#", "0"),
					resource.TestCheckResourceAttrSet("data.mssql_database_permissions.data_azure_test", "principal_id"),
				),
			},
		},
	})
}

func testAccCheckDataDataBasepermissions(t *testing.T, name string, login string, data map[string]interface{}) string {
	resources := testAccCheckDatabasePermissions(t, name, login, data)
	text := `data "mssql_database_permissions" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database   = mssql_database_permissions.{{ .name }}.database
				username   = mssql_database_permissions.{{ .name }}.username
				depends_on = [mssql_database_permissions.{{ .name }}]
			}`
	res, err := templateToString(name, text, data)
	if err != nil {
		t.Fatalf("%s", err)
	}
	return resources + "\n" + res
}

func testAccCheckDataDatabasePermissionsDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "mssql_database_permissions" {
			continue
		}
		if rs.Type != "mssql_user" {
			continue
		}
		if rs.Type != "mssql_login" {
			continue
		}
		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		database := rs.Primary.Attributes["database"]
		username := rs.Primary.Attributes["username"]

		permissions, err := connector.GetDatabasePermissions(database, username)
		if permissions != nil {
			return fmt.Errorf("permissions still exist")
		}
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
	}
	return nil
}
