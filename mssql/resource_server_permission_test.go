package mssql

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccServerPermission_Local_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckServerPermissionDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckServerPermission(t, "basic", "login", map[string]interface{}{"login_name": "server_perm_login_basic", "login_password": "valueIsH8kd$¡", "permissions": `["VIEW SERVER STATE", "VIEW ANY DEFINITION"]`}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServerPermissionExist("mssql_server_permission.basic", "VIEW ANY DEFINITION", "VIEW SERVER STATE"),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "id", "sqlserver://localhost:1433/server_permission/server_perm_login_basic"),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "principal_name", "server_perm_login_basic"),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "permissions.#", "2"),
					resource.TestCheckTypeSetElemAttr("mssql_server_permission.basic", "permissions.*", "VIEW SERVER STATE"),
					resource.TestCheckTypeSetElemAttr("mssql_server_permission.basic", "permissions.*", "VIEW ANY DEFINITION"),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("mssql_server_permission.basic", "server.0.azure_login.#", "0"),
					resource.TestCheckResourceAttrPair("mssql_server_permission.basic", "principal_id", "mssql_login.basic", "principal_id"),
				),
			},
		},
	})
}

func TestAccServerPermission_Local_Update(t *testing.T) {
	data := func(permissions string) map[string]interface{} {
		return map[string]interface{}{"login_name": "server_perm_login_update", "login_password": "valueIsH8kd$¡", "permissions": permissions}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckServerPermissionDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckServerPermission(t, "update", "login", data(`["VIEW SERVER STATE"]`)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServerPermissionExist("mssql_server_permission.update", "VIEW SERVER STATE"),
					resource.TestCheckResourceAttr("mssql_server_permission.update", "permissions.#", "1"),
					resource.TestCheckTypeSetElemAttr("mssql_server_permission.update", "permissions.*", "VIEW SERVER STATE"),
				),
			},
			// Grant only
			{
				Config: testAccCheckServerPermission(t, "update", "login", data(`["VIEW SERVER STATE", "VIEW ANY DEFINITION", "CONNECT ANY DATABASE"]`)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServerPermissionExist("mssql_server_permission.update", "CONNECT ANY DATABASE", "VIEW ANY DEFINITION", "VIEW SERVER STATE"),
					resource.TestCheckResourceAttr("mssql_server_permission.update", "permissions.#", "3"),
					resource.TestCheckTypeSetElemAttr("mssql_server_permission.update", "permissions.*", "VIEW SERVER STATE"),
					resource.TestCheckTypeSetElemAttr("mssql_server_permission.update", "permissions.*", "VIEW ANY DEFINITION"),
					resource.TestCheckTypeSetElemAttr("mssql_server_permission.update", "permissions.*", "CONNECT ANY DATABASE"),
				),
			},
			// Revoke only
			{
				Config: testAccCheckServerPermission(t, "update", "login", data(`["VIEW SERVER STATE", "CONNECT ANY DATABASE"]`)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServerPermissionExist("mssql_server_permission.update", "CONNECT ANY DATABASE", "VIEW SERVER STATE"),
					resource.TestCheckResourceAttr("mssql_server_permission.update", "permissions.#", "2"),
				),
			},
			// Grant and revoke
			{
				Config: testAccCheckServerPermission(t, "update", "login", data(`["ALTER ANY LOGIN", "VIEW ANY DATABASE"]`)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServerPermissionExist("mssql_server_permission.update", "ALTER ANY LOGIN", "VIEW ANY DATABASE"),
					resource.TestCheckResourceAttr("mssql_server_permission.update", "permissions.#", "2"),
					resource.TestCheckTypeSetElemAttr("mssql_server_permission.update", "permissions.*", "ALTER ANY LOGIN"),
					resource.TestCheckTypeSetElemAttr("mssql_server_permission.update", "permissions.*", "VIEW ANY DATABASE"),
				),
			},
		},
	})
}

func TestAccServerPermission_Local_Role(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckServerPermissionDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckServerPermission(t, "role", "login", map[string]interface{}{"role_name": "server_perm_role_name", "permissions": `["VIEW SERVER STATE", "ALTER ANY DATABASE"]`}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckServerPermissionExist("mssql_server_permission.role", "ALTER ANY DATABASE", "VIEW SERVER STATE"),
					resource.TestCheckResourceAttr("mssql_server_permission.role", "id", "sqlserver://localhost:1433/server_permission/server_perm_role_name"),
					resource.TestCheckResourceAttr("mssql_server_permission.role", "principal_name", "server_perm_role_name"),
					resource.TestCheckResourceAttr("mssql_server_permission.role", "permissions.#", "2"),
					resource.TestCheckResourceAttrPair("mssql_server_permission.role", "principal_id", "mssql_server_role.role", "principal_id"),
				),
			},
		},
	})
}

func TestAccServerPermission_Local_ConnectSQL(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:      testAccCheckServerPermission(t, "connect_sql", "login", map[string]interface{}{"login_name": "server_perm_login_connect", "login_password": "valueIsH8kd$¡", "permissions": `["VIEW SERVER STATE", "CONNECT SQL"]`}),
				ExpectError: regexp.MustCompile(`expected permissions\.\d+ to not be any of \[CONNECT SQL\]`),
			},
		},
	})
}

func testAccCheckServerPermission(t *testing.T, name string, login string, data map[string]interface{}) string {
	text := `{{ if .login_name }}
			resource "mssql_login" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				login_name = "{{ .login_name }}"
				password   = "{{ .login_password }}"
			}
			{{ end }}
			{{ with .role_name }}
			resource "mssql_server_role" "{{ $.name }}" {
				server {
					host = "{{ $.host }}"
					{{if eq $.login "fedauth"}}azuread_default_chain_auth {}{{ else if eq $.login "msi"}}azuread_managed_identity_auth {}{{ else if eq $.login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				role_name = "{{ . }}"
			}
			{{ end }}
			resource "mssql_server_permission" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				principal_name = {{ if .role_name }}mssql_server_role.{{ .name }}.role_name{{ else }}mssql_login.{{ .name }}.login_name{{ end }}
				permissions    = {{ .permissions }}
			}`

	data["name"] = name
	data["login"] = login
	switch login {
	case "fedauth", "msi", "azure":
		data["host"] = os.Getenv("TF_ACC_SQL_SERVER")
	case "login":
		data["host"] = "localhost"
	default:
		t.Fatalf("login expected to be one of 'login', 'azure', 'msi', 'fedauth', got %s", login)
	}
	res, err := templateToString(name, text, data)
	if err != nil {
		t.Fatalf("%s", err)
	}
	return res
}

func testAccCheckServerPermissionDestroy(state *terraform.State) error {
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
			return fmt.Errorf("server permissions for principal [%s] still exist: %v", principalName, permissions.Permissions)
		}
	}
	return nil
}

// testAccCheckServerPermissionExist checks the permissions granted on the server match the expected ones.
func testAccCheckServerPermissionExist(resource string, expected ...string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resource]
		if !ok {
			return fmt.Errorf("not found: %s", resource)
		}
		if rs.Type != "mssql_server_permission" {
			return fmt.Errorf("expected resource of type %s, got %s", "mssql_server_permission", rs.Type)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no record ID is set")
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
		if permissions == nil {
			return fmt.Errorf("principal [%s] does not exist", principalName)
		}

		actual := append([]string(nil), permissions.Permissions...)
		sort.Strings(actual)
		want := append([]string(nil), expected...)
		sort.Strings(want)
		if strings.Join(actual, ",") != strings.Join(want, ",") {
			return fmt.Errorf("expected permissions %v, got %v", want, actual)
		}
		return nil
	}
}
