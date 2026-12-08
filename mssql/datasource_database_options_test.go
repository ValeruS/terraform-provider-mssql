package mssql

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDataDatabaseOptions_Local_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDataDatabaseOptionsDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataDatabaseOptions(t, "data_local_test", "login", map[string]interface{}{"database": "master"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.mssql_database_options.data_local_test", "id", "sqlserver://localhost:1433/master/options"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_local_test", "database", "master"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "recovery_model"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "compatibility_level"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "allow_snapshot_isolation"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "auto_close"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "auto_shrink"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "auto_create_statistics"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "auto_update_statistics"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "auto_update_statistics_async"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "page_verify"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "target_recovery_time"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "delayed_durability"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "parameterization"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_local_test", "trustworthy"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_local_test", "server.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_local_test", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_local_test", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_local_test", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_local_test", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_local_test", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_local_test", "server.0.azure_login.#", "0"),
				),
			},
		},
	})
}

func TestAccDataDatabaseOptions_Azure_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDataDatabaseOptionsDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataDatabaseOptions(t, "data_azure_test", "azure", map[string]interface{}{"database": "testdb"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "id", "sqlserver://"+os.Getenv("TF_ACC_SQL_SERVER")+":1433/testdb/options"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "database", "testdb"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_azure_test", "recovery_model"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_azure_test", "compatibility_level"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_azure_test", "allow_snapshot_isolation"),
					resource.TestCheckResourceAttrSet("data.mssql_database_options.data_azure_test", "parameterization"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "server.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "server.0.host", os.Getenv("TF_ACC_SQL_SERVER")),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "server.0.azure_login.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "server.0.azure_login.0.tenant_id", os.Getenv("MSSQL_TENANT_ID")),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "server.0.azure_login.0.client_id", os.Getenv("MSSQL_CLIENT_ID")),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "server.0.azure_login.0.client_secret", os.Getenv("MSSQL_CLIENT_SECRET")),
					resource.TestCheckResourceAttr("data.mssql_database_options.data_azure_test", "server.0.login.#", "0"),
				),
			},
		},
	})
}

func testAccCheckDataDatabaseOptions(t *testing.T, name string, login string, data map[string]interface{}) string {
	text := `data "mssql_database_options" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database = "{{ .database }}"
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

// testAccCheckDataDatabaseOptionsDestroy checks that the database read by the data source still exists:
// the data source only reads the options.
func testAccCheckDataDatabaseOptionsDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "mssql_database_options" {
			continue
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		database := rs.Primary.Attributes["database"]
		db, err := connector.GetDatabase(database)
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
		if db == nil {
			return fmt.Errorf("database [%s] does not exist", database)
		}
	}
	return nil
}
