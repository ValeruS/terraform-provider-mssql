package mssql

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDataDatabaseRoleMember_Local_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDataDatabaseRoleMemberDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataDatabaseRoleMember(t, "drm_data_local", "login", map[string]interface{}{"role_name": "drm_data_local_role", "members": `["drm_data_local_user_0", "drm_data_local_user_1"]`}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "id", "sqlserver://localhost:1433/master/role_member/drm_data_local_role"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "database", "master"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "role_name", "drm_data_local_role"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "members.#", "2"),
					resource.TestCheckTypeSetElemAttr("data.mssql_database_role_member.drm_data_local", "members.*", "drm_data_local_user_0"),
					resource.TestCheckTypeSetElemAttr("data.mssql_database_role_member.drm_data_local", "members.*", "drm_data_local_user_1"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "server.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_local", "server.0.azure_login.#", "0"),
				),
			},
		},
	})
}

func TestAccDataDatabaseRoleMember_Azure_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDataDatabaseRoleMemberDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataDatabaseRoleMember(t, "drm_data_azure", "azure", map[string]interface{}{"database": "testdb", "role_name": "drm_data_azure_role", "members": `["drm_data_azure_user_0", "drm_data_azure_user_1"]`}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_azure", "database", "testdb"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_azure", "role_name", "drm_data_azure_role"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_azure", "members.#", "2"),
					resource.TestCheckTypeSetElemAttr("data.mssql_database_role_member.drm_data_azure", "members.*", "drm_data_azure_user_0"),
					resource.TestCheckTypeSetElemAttr("data.mssql_database_role_member.drm_data_azure", "members.*", "drm_data_azure_user_1"),
					resource.TestCheckResourceAttr("data.mssql_database_role_member.drm_data_azure", "server.0.azure_login.#", "1"),
				),
			},
		},
	})
}

func testAccCheckDataDatabaseRoleMember(t *testing.T, name string, login string, data map[string]interface{}) string {
	resources := testAccCheckDatabaseRoleMember(t, name, login, data)
	text := `data "mssql_database_role_member" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database   = mssql_database_role_member.{{ .name }}.database
				role_name  = mssql_database_role_member.{{ .name }}.role_name
				depends_on = [mssql_database_role_member.{{ .name }}]
			}`
	res, err := templateToString(name, text, data)
	if err != nil {
		t.Fatalf("%s", err)
	}
	return resources + "\n" + res
}

func testAccCheckDataDatabaseRoleMemberDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "mssql_database_role_member" {
			continue
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		database := rs.Primary.Attributes["database"]
		roleName := rs.Primary.Attributes["role_name"]
		managedMembers := getManagedMembersFromState(rs.Primary.Attributes)
		roleMembers, err := connector.GetDatabaseRoleMember(database, roleName, managedMembers)
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
		if roleMembers != nil && len(roleMembers.Members) > 0 {
			return fmt.Errorf("role members still exist")
		}
	}
	return nil
}
