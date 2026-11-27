package mssql

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

var testCreateScript = "IF OBJECT_ID(N'dbo.TestTable', N'U') IS NULL CREATE TABLE dbo.TestTable (id INT)"
var testDeleteScript = "DROP TABLE IF EXISTS dbo.TestTable"

func TestAccDatabaseSQLScript_Local_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseSQLScriptDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseSQLScript(t, "local_test_sqlscript", "login", map[string]interface{}{"database": "master", "create_script": testCreateScript, "delete_script": testDeleteScript}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseSQLScriptExists("mssql_database_sqlscript.local_test_sqlscript"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "database", "master"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "create_script", testCreateScript),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "delete_script", testDeleteScript),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.local_test_sqlscript", "server.0.azure_login.#", "0"),
				),
			},
		},
	})
}

func TestAccDatabaseSQLScript_Azure_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseSQLScriptDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseSQLScript(t, "azure_test_sqlscript", "azure", map[string]interface{}{"database": "testdb", "create_script": testCreateScript, "delete_script": testDeleteScript}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseSQLScriptExists("mssql_database_sqlscript.azure_test_sqlscript"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "database", "testdb"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "create_script", testCreateScript),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "delete_script", testDeleteScript),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "server.0.host", os.Getenv("TF_ACC_SQL_SERVER")),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "server.0.azure_login.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "server.0.azure_login.0.tenant_id", os.Getenv("MSSQL_TENANT_ID")),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "server.0.azure_login.0.client_id", os.Getenv("MSSQL_CLIENT_ID")),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "server.0.azure_login.0.client_secret", os.Getenv("MSSQL_CLIENT_SECRET")),
					resource.TestCheckResourceAttr("mssql_database_sqlscript.azure_test_sqlscript", "server.0.login.#", "0"),
				),
			},
		},
	})
}

func testAccCheckDatabaseSQLScript(t *testing.T, name string, login string, data map[string]interface{}) string {
	text := `resource "mssql_database_sqlscript" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database      = "{{ .database }}"
				create_script = "{{ .create_script }}"
				delete_script = "{{ .delete_script }}"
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

// testAccCheckDatabaseSQLScriptDestroy checks that delete_script dropped the table created by create_script.
func testAccCheckDatabaseSQLScriptDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "mssql_database_sqlscript" {
			continue
		}
		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}
		check := "IF OBJECT_ID(N'dbo.TestTable', N'U') IS NOT NULL THROW 50000, 'table dbo.TestTable still exists', 1"
		if err = connector.DataBaseExecuteScript(rs.Primary.Attributes["database"], check); err != nil {
			return fmt.Errorf("error: %s", err)
		}
	}
	return nil
}

func testAccCheckDatabaseSQLScriptExists(resource string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resource]
		if !ok {
			return fmt.Errorf("not found: %s", resource)
		}
		if rs.Type != "mssql_database_sqlscript" {
			return fmt.Errorf("expected resource of type %s, got %s", "mssql_database_sqlscript", rs.Type)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no record ID is set")
		}
		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}
		database := rs.Primary.Attributes["database"]
		check := "IF OBJECT_ID(N'dbo.TestTable', N'U') IS NULL THROW 50000, 'table dbo.TestTable does not exist', 1"
		if err = connector.DataBaseExecuteScript(database, check); err != nil {
			return fmt.Errorf("error: %s", err)
		}
		return nil
	}
}
