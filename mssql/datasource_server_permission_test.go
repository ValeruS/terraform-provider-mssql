package mssql

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDataServerPermission_Local_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDataServerPermissionDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataServerPermission(t, "data_local", "login", map[string]interface{}{"login_name": "server_perm_login_data", "login_password": "valueIsH8kd$¡", "permissions": `["VIEW SERVER STATE", "VIEW ANY DEFINITION"]`}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "id", "sqlserver://localhost:1433/server_permission/server_perm_login_data"),
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "principal_name", "server_perm_login_data"),
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "permissions.#", "2"),
					resource.TestCheckTypeSetElemAttr("data.mssql_server_permission.data_local", "permissions.*", "VIEW SERVER STATE"),
					resource.TestCheckTypeSetElemAttr("data.mssql_server_permission.data_local", "permissions.*", "VIEW ANY DEFINITION"),
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "server.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("data.mssql_server_permission.data_local", "server.0.azure_login.#", "0"),
					resource.TestCheckResourceAttrPair("data.mssql_server_permission.data_local", "principal_id", "mssql_login.data_local", "principal_id"),
				),
			},
		},
	})
}

func testAccCheckDataServerPermission(t *testing.T, name string, login string, data map[string]interface{}) string {
	resources := testAccCheckServerPermission(t, name, login, data)
	text := `data "mssql_server_permission" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				principal_name = mssql_server_permission.{{ .name }}.principal_name
				depends_on     = [mssql_server_permission.{{ .name }}]
			}`
	res, err := templateToString(name, text, data)
	if err != nil {
		t.Fatalf("%s", err)
	}
	return resources + "\n" + res
}

func testAccCheckDataServerPermissionDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "mssql_server_permission" {
			continue
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		principalName := rs.Primary.Attributes["principal_name"]
		permissions, err := connector.GetServerPermission(principalName)
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
		if permissions != nil && len(permissions.Permissions) > 0 {
			return fmt.Errorf("server permissions still exist")
		}
	}
	return nil
}
