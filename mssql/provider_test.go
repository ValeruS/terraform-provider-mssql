package mssql

import (
	"bytes"
	"context"
	sql2 "database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"text/template"
	"time"

	azlog "github.com/Azure/azure-sdk-for-go/sdk/azcore/log"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/ValeruS/terraform-provider-mssql/sql"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/rs/zerolog"
)

var runLocalAccTests bool
var testAccProvider *schema.Provider
var testAccProviders map[string]func() (*schema.Provider, error)

func init() {
	_, runLocalAccTests = os.LookupEnv("TF_ACC_LOCAL")
	testAccProvider = Provider(sql.GetFactory())
	testAccProviders = map[string]func() (*schema.Provider, error){
		"mssql": func() (*schema.Provider, error) {
			return testAccProvider, nil
		},
	}
}

func TestProvider(t *testing.T) {
	if err := testAccProvider.InternalValidate(); err != nil {
		t.Fatalf("err: %s", err)
	}
}

func testAccPreCheck(t *testing.T) {
	var keys []string
	_, azure := os.LookupEnv("TF_ACC")
	_, local := os.LookupEnv("TF_ACC_LOCAL")
	if local || azure {
		keys = append(keys, "MSSQL_USERNAME", "MSSQL_PASSWORD")
	}
	if azure {
		keys = append(keys, "MSSQL_TENANT_ID", "MSSQL_CLIENT_ID", "MSSQL_CLIENT_SECRET", "TF_ACC_SQL_SERVER", "TF_ACC_AZURE_USER_CLIENT_ID", "TF_ACC_AZURE_USER_CLIENT_SECRET")
	}
	for _, key := range keys {
		if v := os.Getenv(key); v == "" {
			t.Fatalf("Environment variable %s must be set for acceptance tests", key)
		}
	}
}

type Check struct {
	name, op string
	expected interface{}
}

type TestConnector interface {
	GetLogin(name string) (*model.Login, error)
	GetUser(database, name string) (*model.User, error)
	GetDatabasePermissions(database, name string) (*model.DatabasePermissions, error)
	GetDatabaseRole(database, name string) (*model.DatabaseRole, error)
	GetDatabaseSchema(database, name string) (*model.DatabaseSchema, error)
	GetDatabaseSchemaPermission(database, schemaName, principalName string) (*model.DatabaseSchemaPermission, error)
	GetDatabaseObjectPermission(database, schemaName, objectName, columnName, principalName string) (*model.DatabaseObjectPermission, error)
	GetDatabaseCredential(database, name string) (*model.DatabaseCredential, error)
	GetAzureExternalDatasource(database, name string) (*model.AzureExternalDatasource, error)
	GetExternalDatasource(database, name string) (*model.ExternalDatasource, error)
	GetDatabaseMasterkey(database string) (*model.DatabaseMasterkey, error)
	DataBaseExecuteScript(database string, sqlscript string) error
	GetEntraIDLogin(name string) (*model.EntraIDLogin, error)
	GetServerRole(name string) (*model.ServerRole, error)
	GetServerRoleMember(roleName string, managedMembers []string) (*model.ServerRoleMember, error)
	GetServerPermission(principalName string) (*model.ServerPermission, error)
	GetDatabaseRoleMember(database, roleName string, managedMembers []string) (*model.DatabaseRoleMember, error)
	GetDatabase(name string) (*model.Database, error)
	GetDatabaseFile(database, name string) (*model.DatabaseFile, error)
	GetDatabaseOptions(database string) (*model.DatabaseOptions, error)
	GetSystemUser() (string, error)
	GetCurrentUser(database string) (string, string, error)
	FlushAuthCache(database string) error
}

type testConnector struct {
	c interface{}
}

func getTestConnector(a map[string]string) (TestConnector, error) {
	prefix := serverProp + ".0."

	connector := &sql.Connector{
		Host:    a[prefix+"host"],
		Port:    a[prefix+"port"],
		Timeout: 60 * time.Second,
	}

	if username, ok := a[prefix+"login.0.username"]; ok {
		connector.Login = &sql.LoginUser{
			Username: username,
			Password: a[prefix+"login.0.password"],
		}
	}

	if tenantId, ok := a[prefix+"azure_login.0.tenant_id"]; ok {
		connector.AzureLogin = &sql.AzureLogin{
			TenantID:     tenantId,
			ClientID:     a[prefix+"azure_login.0.client_id"],
			ClientSecret: a[prefix+"azure_login.0.client_secret"],
		}
	}

	return testConnector{c: connector}, nil
}

func getTestLoginConnector(a map[string]string, password string) (TestConnector, error) {
	prefix := serverProp + ".0."
	connector := &sql.Connector{
		Host:    a[prefix+"host"],
		Port:    a[prefix+"port"],
		Timeout: 60 * time.Second,
	}
	connector.Login = &sql.LoginUser{
		Username: a[loginNameProp],
		Password: password,
	}

	return testConnector{c: connector}, nil
}

func getTestUserConnector(a map[string]string, username, password string) (TestConnector, error) {
	prefix := serverProp + ".0."
	connector := &sql.Connector{
		Host:    a[prefix+"host"],
		Port:    a[prefix+"port"],
		Timeout: 60 * time.Second,
	}
	connector.Login = &sql.LoginUser{
		Username: username,
		Password: password,
	}
	if database, ok := a[databaseProp]; ok {
		connector.Database = database
	}

	return testConnector{c: connector}, nil
}

func getTestExternalConnector(a map[string]string, tenantId, clientId, clientSecret string) (TestConnector, error) {
	prefix := serverProp + ".0."
	connector := &sql.Connector{
		Host:    a[prefix+"host"],
		Port:    a[prefix+"port"],
		Timeout: 60 * time.Second,
	}
	connector.AzureLogin = &sql.AzureLogin{
		TenantID:     tenantId,
		ClientID:     clientId,
		ClientSecret: clientSecret,
	}
	if database, ok := a[databaseProp]; ok {
		connector.Database = database
	}

	return testConnector{c: connector}, nil
}

func (t testConnector) GetLogin(name string) (*model.Login, error) {
	return t.c.(LoginConnector).GetLogin(context.Background(), name)
}

func (t testConnector) GetUser(database, name string) (*model.User, error) {
	return t.c.(UserConnector).GetUser(context.Background(), database, name)
}

func (t testConnector) GetDatabasePermissions(database, name string) (*model.DatabasePermissions, error) {
	return t.c.(DatabasePermissionsConnector).GetDatabasePermissions(context.Background(), database, name)
}

func (t testConnector) GetDatabaseRole(database string, roleName string) (*model.DatabaseRole, error) {
	return t.c.(DatabaseRoleConnector).GetDatabaseRole(context.Background(), database, roleName)
}

func (t testConnector) GetDatabaseSchema(database string, schemaName string) (*model.DatabaseSchema, error) {
	return t.c.(DatabaseSchemaConnector).GetDatabaseSchema(context.Background(), database, schemaName)
}

func (t testConnector) GetDatabaseSchemaPermission(database, schemaName, principalName string) (*model.DatabaseSchemaPermission, error) {
	return t.c.(DatabaseSchemaPermissionConnector).GetDatabaseSchemaPermission(context.Background(), database, schemaName, principalName)
}

func (t testConnector) GetDatabaseObjectPermission(database, schemaName, objectName, columnName, principalName string) (*model.DatabaseObjectPermission, error) {
	return t.c.(DatabaseObjectPermissionConnector).GetDatabaseObjectPermission(context.Background(), database, schemaName, objectName, columnName, principalName)
}

func (t testConnector) GetDatabaseCredential(database, credentialName string) (*model.DatabaseCredential, error) {
	return t.c.(DatabaseCredentialConnector).GetDatabaseCredential(context.Background(), database, credentialName)
}

func (t testConnector) GetAzureExternalDatasource(database, datasourceName string) (*model.AzureExternalDatasource, error) {
	return t.c.(AzureExternalDatasourceConnector).GetAzureExternalDatasource(context.Background(), database, datasourceName)
}

func (t testConnector) GetExternalDatasource(database, datasourceName string) (*model.ExternalDatasource, error) {
	return t.c.(ExternalDatasourceConnector).GetExternalDatasource(context.Background(), database, datasourceName)
}

func (t testConnector) GetDatabaseMasterkey(database string) (*model.DatabaseMasterkey, error) {
	return t.c.(DatabaseMasterkeyConnector).GetDatabaseMasterkey(context.Background(), database)
}

func (t testConnector) DataBaseExecuteScript(database, sqlscript string) error {
	return t.c.(DatabaseSQLScriptConnector).DataBaseExecuteScript(context.Background(), database, sqlscript)
}

func (t testConnector) GetEntraIDLogin(name string) (*model.EntraIDLogin, error) {
	return t.c.(EntraIDLoginConnector).GetEntraIDLogin(context.Background(), name)
}

func (t testConnector) GetServerRole(roleName string) (*model.ServerRole, error) {
	return t.c.(ServerRoleConnector).GetServerRole(context.Background(), roleName)
}

func (t testConnector) GetDatabase(name string) (*model.Database, error) {
	return t.c.(DatabaseConnector).GetDatabase(context.Background(), name)
}

func (t testConnector) GetDatabaseFile(database, name string) (*model.DatabaseFile, error) {
	return t.c.(DatabaseFileConnector).GetDatabaseFile(context.Background(), database, name)
}

func (t testConnector) GetServerRoleMember(roleName string, managedMembers []string) (*model.ServerRoleMember, error) {
	return t.c.(ServerRoleMemberConnector).GetServerRoleMember(context.Background(), roleName, managedMembers)
}

func (t testConnector) GetDatabaseOptions(database string) (*model.DatabaseOptions, error) {
	return t.c.(DatabaseOptionsConnector).GetDatabaseOptions(context.Background(), database)
}

func (t testConnector) GetServerPermission(principalName string) (*model.ServerPermission, error) {
	return t.c.(ServerPermissionConnector).GetServerPermission(context.Background(), principalName)
}

func (t testConnector) GetDatabaseRoleMember(database, roleName string, managedMembers []string) (*model.DatabaseRoleMember, error) {
	return t.c.(DatabaseRoleMemberConnector).GetDatabaseRoleMember(context.Background(), database, roleName, managedMembers)
}

func (t testConnector) GetSystemUser() (string, error) {
	var user string
	err := t.c.(*sql.Connector).QueryRowContext(context.Background(), "SELECT SYSTEM_USER;", func(row *sql2.Row) error {
		return row.Scan(&user)
	})
	return user, err
}

func (t testConnector) GetCurrentUser(database string) (string, string, error) {
	if database == "" {
		database = "master"
	}
	t.c.(*sql.Connector).Database = database
	var current, system string
	err := t.c.(*sql.Connector).QueryRowContext(context.Background(), "SELECT CURRENT_USER, SYSTEM_USER;", func(row *sql2.Row) error {
		return row.Scan(&current, &system)
	})
	return current, system, err
}

// FlushAuthCache empties the authentication cache of the database. Azure SQL Database caches the logins
// per database, so a new login can be refused by the user database for minutes
func (t testConnector) FlushAuthCache(database string) error {
	if database == "" {
		database = "master"
	}
	t.c.(*sql.Connector).Database = database
	return t.c.(*sql.Connector).ExecContext(context.Background(), "DBCC FLUSHAUTHCACHE")
}

func templateToString(name, text string, data interface{}) (string, error) {
	t, err := template.New(name).Parse(text)
	if err != nil {
		return "", err
	}
	var doc bytes.Buffer
	if err = t.Execute(&doc, data); err != nil {
		return "", err
	}
	return doc.String(), nil
}

// testAccImportStateId returns the ID of resource with query appended, e.g. "auth=azure_login"
// or "auth=default_chain".
// testAccImportStateId returns the import ID of resource, with path appended as an
// extra path segment when it is not empty, followed by the query.
func testAccImportStateId(resource string, path string, query string) func(state *terraform.State) (string, error) {
	return func(state *terraform.State) (string, error) {
		rs, ok := state.RootModule().Resources[resource]
		if !ok {
			return "", fmt.Errorf("not found: %s", resource)
		}
		if rs.Primary.ID == "" {
			return "", fmt.Errorf("no record ID is set")
		}
		id := rs.Primary.ID
		if path != "" {
			id += "/" + path
		}
		return id + "?" + query, nil
	}
}

func TestSetAzureLogListener(t *testing.T) {
	var buf bytes.Buffer
	logger := zerolog.New(&buf).Level(zerolog.DebugLevel)
	setAzureLogListener(&logger)
	t.Cleanup(func() { azlog.SetListener(nil) })

	// Creating a managed identity credential writes an Authentication event without any network call.
	if _, err := azidentity.NewManagedIdentityCredential(&azidentity.ManagedIdentityCredentialOptions{
		ID: azidentity.ClientID("test-client"),
	}); err != nil {
		t.Fatalf("NewManagedIdentityCredential returned error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, `"event":"Authentication"`) || !strings.Contains(out, "ManagedIdentityCredential") {
		t.Errorf("expected an Authentication event in the provider log, got %q", out)
	}
}
