package mssql

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccExternalDatasource_Local_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckExternalDatasource(t, "local_test", "login", map[string]interface{}{"database": "ext_ds_local_test_datasource", "create_database": true, "data_source_name": "local_test_datasource", "location": "abs://container@account.blob.core.windows.net/", "use_credential": true, "connection_options": "a=b", "pushdown": "false", "credential_name": "local_test_cred", "identity_name": "SHARED ACCESS SIGNATURE", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.local_test", Check{"location", "==", "abs://container@account.blob.core.windows.net/"}, Check{"credential_name", "==", "local_test_cred"}, Check{"type", "==", ""}, Check{"connection_options", "==", "a=b"}, Check{"pushdown", "==", "OFF"}),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "id", "sqlserver://localhost:1433/ext_ds_local_test_datasource/externaldatasource/local_test_datasource"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "database", "ext_ds_local_test_datasource"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "data_source_name", "local_test_datasource"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "location", "abs://container@account.blob.core.windows.net/"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "credential_name", "local_test_cred"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "type", ""),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "connection_options", "a=b"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "pushdown", "false"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_test", "server.0.azure_login.#", "0"),
					resource.TestCheckResourceAttrSet("mssql_external_datasource.local_test", "data_source_id"),
					resource.TestCheckResourceAttrSet("mssql_external_datasource.local_test", "credential_id"),
				),
			},
		},
	})
}

func TestAccExternalDatasource_Local_Basic_update(t *testing.T) {
	// data_source_id shows that the data source was altered, not created again
	var datasourceId string
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckExternalDatasource(t, "local_update", "login", map[string]interface{}{"database": "ext_ds_local_update_datasource", "create_database": true, "data_source_name": "local_update_datasource", "location": "abs://container@account.blob.core.windows.net/", "use_credential": true, "connection_options": "a=b", "pushdown": "false", "credential_name": "local_update_cred", "identity_name": "SHARED ACCESS SIGNATURE", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.local_update", Check{"location", "==", "abs://container@account.blob.core.windows.net/"}, Check{"credential_name", "==", "local_update_cred"}, Check{"type", "==", ""}, Check{"connection_options", "==", "a=b"}, Check{"pushdown", "==", "OFF"}),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "id", "sqlserver://localhost:1433/ext_ds_local_update_datasource/externaldatasource/local_update_datasource"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "database", "ext_ds_local_update_datasource"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "data_source_name", "local_update_datasource"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "location", "abs://container@account.blob.core.windows.net/"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "credential_name", "local_update_cred"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "type", ""),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "connection_options", "a=b"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "pushdown", "false"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "server.0.azure_login.#", "0"),
					resource.TestCheckResourceAttrWith("mssql_external_datasource.local_update", "data_source_id", func(value string) error {
						datasourceId = value
						return nil
					}),
					resource.TestCheckResourceAttrSet("mssql_external_datasource.local_update", "credential_id"),
				),
			},
			{
				Config: testAccCheckExternalDatasource(t, "local_update", "login", map[string]interface{}{"database": "ext_ds_local_update_datasource", "create_database": true, "data_source_name": "local_update_datasource", "location": "abs://other@account.blob.core.windows.net/", "use_credential": true, "pushdown": "true", "credential_name": "local_update_cred", "identity_name": "SHARED ACCESS SIGNATURE", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.local_update", Check{"location", "==", "abs://other@account.blob.core.windows.net/"}, Check{"connection_options", "==", ""}, Check{"pushdown", "==", "ON"}),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "location", "abs://other@account.blob.core.windows.net/"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "connection_options", ""),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_update", "pushdown", "true"),
					resource.TestCheckResourceAttrWith("mssql_external_datasource.local_update", "data_source_id", func(value string) error {
						if value != datasourceId {
							return fmt.Errorf("expected the data source to be altered, it was created again")
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccExternalDatasource_Local_RemoveCredential(t *testing.T) {
	// data_source_id shows that the data source was created again, as a credential cannot be removed with ALTER
	var datasourceId string
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckExternalDatasource(t, "local_cred", "login", map[string]interface{}{"database": "ext_ds_local_cred_datasource", "create_database": true, "data_source_name": "local_cred_datasource", "location": "abs://container@account.blob.core.windows.net/", "use_credential": true, "credential_name": "local_cred_cred", "identity_name": "SHARED ACCESS SIGNATURE", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.local_cred", Check{"credential_name", "==", "local_cred_cred"}),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_cred", "credential_name", "local_cred_cred"),
					resource.TestCheckResourceAttrSet("mssql_external_datasource.local_cred", "credential_id"),
					resource.TestCheckResourceAttrWith("mssql_external_datasource.local_cred", "data_source_id", func(value string) error {
						datasourceId = value
						return nil
					}),
				),
			},
			{
				Config: testAccCheckExternalDatasource(t, "local_cred", "login", map[string]interface{}{"database": "ext_ds_local_cred_datasource", "create_database": true, "data_source_name": "local_cred_datasource", "location": "abs://container@account.blob.core.windows.net/", "credential_name": "local_cred_cred", "identity_name": "SHARED ACCESS SIGNATURE", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.local_cred", Check{"credential_name", "==", ""}),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_cred", "credential_name", ""),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_cred", "credential_id", "0"),
					resource.TestCheckResourceAttrWith("mssql_external_datasource.local_cred", "data_source_id", func(value string) error {
						if value == datasourceId {
							return fmt.Errorf("expected the data source to be created again, it was altered")
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccExternalDatasource_Local_BlobStorage(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckExternalDatasource(t, "local_blob", "login", map[string]interface{}{"database": "ext_ds_local_blob_datasource", "create_database": true, "data_source_name": "local_blob_datasource", "location": "https://account.blob.core.windows.net/container", "type": "BLOB_STORAGE", "use_credential": true, "credential_name": "local_blob_cred", "identity_name": "SHARED ACCESS SIGNATURE", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.local_blob", Check{"type", "==", "BLOB_STORAGE"}, Check{"credential_name", "==", "local_blob_cred"}),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_blob", "type", "BLOB_STORAGE"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_blob", "location", "https://account.blob.core.windows.net/container"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_blob", "credential_name", "local_blob_cred"),
					resource.TestCheckResourceAttr("mssql_external_datasource.local_blob", "remote_database_name", ""),
				),
			},
		},
	})
}

func TestAccExternalDatasource_Local_Validate(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config:      testAccCheckExternalDatasource(t, "local_validate", "login", map[string]interface{}{"database": "master", "data_source_name": "local_validate", "location": "x.database.windows.net", "type": "RDBMS", "credential_name": "local_validate", "identity_name": "local_validate", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				ExpectError: regexp.MustCompile(`"remote_database_name" is required when type is RDBMS`),
			},
			{
				Config:      testAccCheckExternalDatasource(t, "local_validate", "login", map[string]interface{}{"database": "master", "data_source_name": "local_validate", "location": "x.database.windows.net", "type": "SHARD_MAP_MANAGER", "remote_database_name": "remote", "credential_name": "local_validate", "identity_name": "local_validate", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				ExpectError: regexp.MustCompile(`"shard_map_name" is required when type is SHARD_MAP_MANAGER`),
			},
			{
				Config:      testAccCheckExternalDatasource(t, "local_validate", "login", map[string]interface{}{"database": "master", "data_source_name": "local_validate", "location": "abs://container@account.blob.core.windows.net/", "remote_database_name": "remote", "credential_name": "local_validate", "identity_name": "local_validate", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				ExpectError: regexp.MustCompile(`"remote_database_name" can only be set when type is RDBMS or SHARD_MAP_MANAGER`),
			},
			{
				Config:      testAccCheckExternalDatasource(t, "local_validate", "login", map[string]interface{}{"database": "master", "data_source_name": "local_validate", "location": "x.database.windows.net", "type": "RDBMS", "remote_database_name": "remote", "shard_map_name": "map", "credential_name": "local_validate", "identity_name": "local_validate", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				ExpectError: regexp.MustCompile(`"shard_map_name" can only be set when type is SHARD_MAP_MANAGER`),
			},
		},
	})
}

func TestAccExternalDatasource_Azure_Basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckExternalDatasource(t, "azure_test", "azure", map[string]interface{}{"database": "testdb", "data_source_name": "test_ext_datasource", "location": "fakesqlsrv1.database.windows.net", "type": "RDBMS", "remote_database_name": "test_db_remote", "use_credential": true, "credential_name": "test_ext_scoped_cred", "identity_name": "test_identity_name", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.azure_test", Check{"type", "==", "RDBMS"}, Check{"remote_database_name", "==", "test_db_remote"}),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "database", "testdb"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "type", "RDBMS"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "location", "fakesqlsrv1.database.windows.net"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "credential_name", "test_ext_scoped_cred"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "remote_database_name", "test_db_remote"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "server.0.host", os.Getenv("TF_ACC_SQL_SERVER")),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "server.0.azure_login.#", "1"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_test", "server.0.login.#", "0"),
					resource.TestCheckResourceAttrSet("mssql_external_datasource.azure_test", "data_source_id"),
					resource.TestCheckResourceAttrSet("mssql_external_datasource.azure_test", "credential_id"),
				),
			},
		},
	})
}

func TestAccExternalDatasource_Azure_Basic_update(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckExternalDatasourceDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckExternalDatasource(t, "azure_update", "azure", map[string]interface{}{"database": "testdb", "data_source_name": "test_ext_update", "location": "fakesqlsrv1.database.windows.net", "type": "RDBMS", "remote_database_name": "test_db_remote", "use_credential": true, "credential_name": "test_ext_update_cred", "identity_name": "test_identity_name", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.azure_update", Check{"type", "==", "RDBMS"}, Check{"remote_database_name", "==", "test_db_remote"}),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "database", "testdb"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "type", "RDBMS"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "location", "fakesqlsrv1.database.windows.net"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "credential_name", "test_ext_update_cred"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "remote_database_name", "test_db_remote"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "server.0.host", os.Getenv("TF_ACC_SQL_SERVER")),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "server.0.azure_login.#", "1"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "server.0.login.#", "0"),
					resource.TestCheckResourceAttrSet("mssql_external_datasource.azure_update", "data_source_id"),
					resource.TestCheckResourceAttrSet("mssql_external_datasource.azure_update", "credential_id"),
				),
			},
			{
				Config: testAccCheckExternalDatasource(t, "azure_update", "azure", map[string]interface{}{"database": "testdb", "data_source_name": "test_ext_update", "location": "fakesqlsrv2.database.windows.net", "type": "RDBMS", "remote_database_name": "test_db_remote2", "use_credential": true, "credential_name": "test_ext_update_cred", "identity_name": "test_identity_name", "secret": "V3ryS3cretP@asswd", "password": "V3ryS3cretP@asswd!Key"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckExternalDatasourceExists("mssql_external_datasource.azure_update", Check{"location", "==", "fakesqlsrv2.database.windows.net"}, Check{"remote_database_name", "==", "test_db_remote2"}),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "location", "fakesqlsrv2.database.windows.net"),
					resource.TestCheckResourceAttr("mssql_external_datasource.azure_update", "remote_database_name", "test_db_remote2"),
				),
			},
		},
	})
}

func testAccCheckExternalDatasource(t *testing.T, name string, login string, data map[string]interface{}) string {
	text := `{{ if .create_database }}resource "mssql_database" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database_name = "{{ .database }}"
			}{{ end }}
			resource "mssql_database_masterkey" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database = "{{ .database }}"
				password = "{{ .password }}"
				{{ if .create_database }}depends_on = [mssql_database.{{ .name }}]{{ end }}
			}
			resource "mssql_database_credential" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database        = "{{ .database }}"
				credential_name = "{{ .credential_name }}"
				identity_name   = "{{ .identity_name }}"
				secret          = "{{ .secret }}"
				depends_on      = [mssql_database_masterkey.{{ .name }}]
			}
			resource "mssql_external_datasource" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database         = "{{ .database }}"
				data_source_name = "{{ .data_source_name }}"
				location         = "{{ .location }}"
				{{ if .use_credential }}credential_name = mssql_database_credential.{{ .name }}.credential_name{{ end }}
				{{ with .type }}type = "{{ . }}"{{ end }}
				{{ with .remote_database_name }}remote_database_name = "{{ . }}"{{ end }}
				{{ with .shard_map_name }}shard_map_name = "{{ . }}"{{ end }}
				{{ with .connection_options }}connection_options = "{{ . }}"{{ end }}
				{{ with .pushdown }}pushdown = {{ . }}{{ end }}
				depends_on       = [mssql_database_credential.{{ .name }}]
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

func testAccCheckExternalDatasourceDestroy(state *terraform.State) error {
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
		if datasource != nil {
			return fmt.Errorf("external data source still exists")
		}
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
	}
	return nil
}

func testAccCheckExternalDatasourceExists(resource string, checks ...Check) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resource]
		if !ok {
			return fmt.Errorf("not found: %s", resource)
		}
		if rs.Type != "mssql_external_datasource" {
			return fmt.Errorf("expected resource of type %s, got %s", "mssql_external_datasource", rs.Type)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no record ID is set")
		}
		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}
		database := rs.Primary.Attributes["database"]
		datasourcename := rs.Primary.Attributes["data_source_name"]
		datasource, err := connector.GetExternalDatasource(database, datasourcename)
		if err != nil {
			return fmt.Errorf("error: %s", err)
		}
		if datasource == nil {
			return fmt.Errorf("external data source [%s] does not exist on database [%s]", datasourcename, database)
		}

		var actual interface{}
		for _, check := range checks {
			switch check.name {
			case "location":
				actual = datasource.Location
			case "credential_name":
				actual = datasource.CredentialName
			case "type":
				actual = datasource.TypeStr
			case "remote_database_name":
				actual = datasource.RDatabaseName
			case "connection_options":
				actual = datasource.ConnectionOptions
			case "pushdown":
				actual = datasource.Pushdown
			default:
				return fmt.Errorf("unknown property %s", check.name)
			}
			if (check.op == "" || check.op == "==") && !equal(check.expected, actual) {
				return fmt.Errorf("expected %s == %s, got %s", check.name, check.expected, actual)
			}
			if check.op == "!=" && equal(check.expected, actual) {
				return fmt.Errorf("expected %s != %s, got %s", check.name, check.expected, actual)
			}
		}
		return nil
	}
}
