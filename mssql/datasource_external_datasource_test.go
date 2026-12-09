package mssql

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDataExternalDatasource_Local_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDataExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataExternalDatasource(t, "data_local_test", "login", map[string]interface{}{"database": "ext_ds_data_local_datasource", "create_database": true, "data_source_name": "data_local_datasource", "location": "abs://container@account.blob.core.windows.net/", "use_credential": true, "connection_options": "a=b", "pushdown": "false", "credential_name": "data_local_cred", "identity_name": "SHARED ACCESS SIGNATURE", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "id", "sqlserver://localhost:1433/ext_ds_data_local_datasource/externaldatasource/data_local_datasource"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "database", "ext_ds_data_local_datasource"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "data_source_name", "data_local_datasource"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "location", "abs://container@account.blob.core.windows.net/"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "credential_name", "data_local_cred"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "type", ""),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "remote_database_name", ""),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "shard_map_name", ""),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "connection_options", "a=b"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "pushdown", "false"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "server.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_local_test", "server.0.azure_login.#", "0"),
					resource.TestCheckResourceAttrSet("data.mssql_external_datasource.data_local_test", "data_source_id"),
					resource.TestCheckResourceAttrSet("data.mssql_external_datasource.data_local_test", "credential_id"),
				),
			},
		},
	})
}

func TestAccDataExternalDatasource_Azure_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDataExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataExternalDatasource(t, "data_azure_test", "azure", map[string]interface{}{"database": "testdb", "data_source_name": "data_test_ext_datasource", "location": "fakesqlsrv.database.windows.net", "type": "RDBMS", "remote_database_name": "test_db_remote", "use_credential": true, "credential_name": "data_test_ext_cred", "identity_name": "test_identity_name", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "id", "sqlserver://"+os.Getenv("TF_ACC_SQL_SERVER")+":1433/testdb/externaldatasource/data_test_ext_datasource"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "database", "testdb"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "data_source_name", "data_test_ext_datasource"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "location", "fakesqlsrv.database.windows.net"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "type", "RDBMS"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "remote_database_name", "test_db_remote"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "credential_name", "data_test_ext_cred"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "server.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "server.0.host", os.Getenv("TF_ACC_SQL_SERVER")),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "server.0.azure_login.#", "1"),
					resource.TestCheckResourceAttr("data.mssql_external_datasource.data_azure_test", "server.0.login.#", "0"),
					resource.TestCheckResourceAttrSet("data.mssql_external_datasource.data_azure_test", "data_source_id"),
					resource.TestCheckResourceAttrSet("data.mssql_external_datasource.data_azure_test", "credential_id"),
				),
			},
		},
	})
}

func testAccCheckDataExternalDatasource(t *testing.T, name string, login string, data map[string]interface{}) string {
	resources := testAccCheckExternalDatasource(t, name, login, data)
	text := `data "mssql_external_datasource" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database         = mssql_external_datasource.{{ .name }}.database
				data_source_name = mssql_external_datasource.{{ .name }}.data_source_name
			}`
	res, err := templateToString(name, text, data)
	if err != nil {
		t.Fatalf("%s", err)
	}
	return resources + "\n" + res
}

func testAccCheckDataExternalDatasourceDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "mssql_external_datasource" {
			continue
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		database := rs.Primary.Attributes["database"]
		datasourcename := rs.Primary.Attributes["data_source_name"]
		// The local tests drop the database they created
		db, err := connector.GetDatabase(database)
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
		if db == nil {
			continue
		}
		datasource, err := connector.GetExternalDatasource(database, datasourcename)
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
		if datasource != nil {
			return fmt.Errorf("external data source still exists")
		}
	}
	return nil
}
