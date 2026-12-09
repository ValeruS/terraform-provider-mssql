package mssql

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccExternalDatasource_Local_BasicImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckExternalDatasource(t, "local_import", "login", map[string]interface{}{"database": "ext_ds_local_import_datasource", "create_database": true, "data_source_name": "local_import_datasource", "location": "abs://container@account.blob.core.windows.net/", "use_credential": true, "connection_options": "a=b", "pushdown": "false", "credential_name": "local_import_cred", "identity_name": "SHARED ACCESS SIGNATURE", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.local_import"),
				),
			},
			{
				ResourceName:      "mssql_external_datasource.local_import",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_external_datasource.local_import", "", "auth=login"),
			},
		},
	})
}

func TestAccExternalDatasource_Azure_BasicImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckExternalDatasource(t, "azure_import", "azure", map[string]interface{}{"database": "testdb", "data_source_name": "test_ext_import", "location": "fakesqlsrv1.database.windows.net", "type": "RDBMS", "remote_database_name": "test_db_remote", "use_credential": true, "credential_name": "test_ext_import_cred", "identity_name": "test_identity_name", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.azure_import"),
				),
			},
			{
				ResourceName:      "mssql_external_datasource.azure_import",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_external_datasource.azure_import", "", "auth=azure_login"),
			},
		},
	})
}
