package mssql

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDatabaseRoleMember_Local_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseRoleMemberDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseRoleMember(t, "drm_basic", "login", map[string]interface{}{"fixed_role": "db_datareader", "members": `["drm_basic_user_0", "drm_basic_user_1"]`}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseRoleMemberExist("mssql_database_role_member.drm_basic", "drm_basic_user_0", "drm_basic_user_1"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "id", "sqlserver://localhost:1433/master/role_member/db_datareader"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "database", "master"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "role_name", "db_datareader"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "members.#", "2"),
					resource.TestCheckTypeSetElemAttr("mssql_database_role_member.drm_basic", "members.*", "drm_basic_user_0"),
					resource.TestCheckTypeSetElemAttr("mssql_database_role_member.drm_basic", "members.*", "drm_basic_user_1"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_basic", "server.0.azure_login.#", "0"),
				),
			},
		},
	})
}

func TestAccDatabaseRoleMember_Local_Update(t *testing.T) {
	data := func(members string) map[string]interface{} {
		return map[string]interface{}{"role_name": "drm_update_role", "members": members}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseRoleMemberDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseRoleMember(t, "drm_update", "login", data(`["drm_update_user_0"]`)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseRoleMemberExist("mssql_database_role_member.drm_update", "drm_update_user_0"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_update", "role_name", "drm_update_role"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_update", "members.#", "1"),
				),
			},
			{
				// Add a member
				Config: testAccCheckDatabaseRoleMember(t, "drm_update", "login", data(`["drm_update_user_0", "drm_update_user_1"]`)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseRoleMemberExist("mssql_database_role_member.drm_update", "drm_update_user_0", "drm_update_user_1"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_update", "members.#", "2"),
				),
			},
			{
				// Remove a member
				Config: testAccCheckDatabaseRoleMember(t, "drm_update", "login", data(`["drm_update_user_1"]`)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseRoleMemberExist("mssql_database_role_member.drm_update", "drm_update_user_1"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_update", "members.#", "1"),
					resource.TestCheckTypeSetElemAttr("mssql_database_role_member.drm_update", "members.*", "drm_update_user_1"),
				),
			},
			{
				// Add and remove in the same apply
				Config: testAccCheckDatabaseRoleMember(t, "drm_update", "login", data(`["drm_update_user_0"]`)),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseRoleMemberExist("mssql_database_role_member.drm_update", "drm_update_user_0"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_update", "members.#", "1"),
					resource.TestCheckTypeSetElemAttr("mssql_database_role_member.drm_update", "members.*", "drm_update_user_0"),
				),
			},
		},
	})
}

func TestAccDatabaseRoleMember_Azure_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseRoleMemberDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseRoleMember(t, "drm_azure", "azure", map[string]interface{}{"database": "testdb", "role_name": "drm_azure_role", "members": `["drm_azure_user_0", "drm_azure_user_1"]`}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseRoleMemberExist("mssql_database_role_member.drm_azure", "drm_azure_user_0", "drm_azure_user_1"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_azure", "database", "testdb"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_azure", "role_name", "drm_azure_role"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_azure", "members.#", "2"),
					resource.TestCheckResourceAttr("mssql_database_role_member.drm_azure", "server.0.azure_login.#", "1"),
				),
			},
		},
	})
}

func testAccCheckDatabaseRoleMember(t *testing.T, name string, login string, data map[string]interface{}) string {
	text := `resource "mssql_login" "{{ .name }}" {
				count = 2
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				login_name = "{{ .name }}_login_${count.index}"
				password   = "valueIsH8kd$A"
			}
			resource "mssql_user" "{{ .name }}" {
				count = 2
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				{{ with .database }}database = "{{ . }}"{{ end }}
				username   = "{{ .name }}_user_${count.index}"
				login_name = mssql_login.{{ .name }}[count.index].login_name
			}
			{{ with .role_name }}
			resource "mssql_database_role" "{{ $.name }}" {
				server {
					host = "{{ $.host }}"
					{{if eq $.login "fedauth"}}azuread_default_chain_auth {}{{ else if eq $.login "msi"}}azuread_managed_identity_auth {}{{ else if eq $.login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				{{ with $.database }}database = "{{ . }}"{{ end }}
				role_name = "{{ . }}"
			}
			{{ end }}
			resource "mssql_database_role_member" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				{{ with .database }}database = "{{ . }}"{{ end }}
				role_name  = {{ if .role_name }}mssql_database_role.{{ .name }}.role_name{{ else }}"{{ .fixed_role }}"{{ end }}
				members    = {{ .members }}
				depends_on = [mssql_user.{{ .name }}]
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

func testAccCheckDatabaseRoleMemberDestroy(state *terraform.State) error {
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
			return fmt.Errorf("members of role [%s].[%s] still exist: %v", database, roleName, roleMembers.Members)
		}
	}
	return nil
}

// testAccCheckDatabaseRoleMemberExist checks the members of the role in the database match the expected ones.
func testAccCheckDatabaseRoleMemberExist(resource string, expected ...string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resource]
		if !ok {
			return fmt.Errorf("not found: %s", resource)
		}
		if rs.Type != "mssql_database_role_member" {
			return fmt.Errorf("expected resource of type %s, got %s", "mssql_database_role_member", rs.Type)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no record ID is set")
		}
		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		database := rs.Primary.Attributes["database"]
		roleName := rs.Primary.Attributes["role_name"]

		roleMembers, err := connector.GetDatabaseRoleMember(database, roleName, nil)
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
		if roleMembers == nil {
			return fmt.Errorf("role [%s].[%s] does not exist", database, roleName)
		}

		actual := append([]string(nil), roleMembers.Members...)
		sort.Strings(actual)
		want := append([]string(nil), expected...)
		sort.Strings(want)
		if strings.Join(actual, ",") != strings.Join(want, ",") {
			return fmt.Errorf("expected members %v, got %v", want, actual)
		}
		return nil
	}
}
