package mssql

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

// importCreateScript records each run in dbo.TestRuns, so a test can tell whether it ran.
func importCreateScript(tag string) string {
	return fmt.Sprintf("IF OBJECT_ID(N'dbo.TestRuns', N'U') IS NULL CREATE TABLE dbo.TestRuns (n INT IDENTITY, tag NVARCHAR(10)); INSERT dbo.TestRuns (tag) VALUES (N'%s')", tag)
}

const importDeleteScript = "DROP TABLE IF EXISTS dbo.TestRuns"

func TestAccDatabaseSQLScript_Local_BasicImport(t *testing.T) {
	name := "mssql_database_sqlscript.test_import"
	config := func(tag string) string {
		return testAccCheckDatabaseSQLScript(t, "test_import", "login", map[string]interface{}{"database": "master", "create_script": importCreateScript(tag), "delete_script": importDeleteScript})
	}
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      testAccCheckDatabaseSQLScriptImportDestroy,
		Steps: []resource.TestStep{
			{
				// The objects exist before Terraform: the script ran once outside of it
				PreConfig: func() { testAccRunSQLScript(t, "master", importCreateScript("outside")) },
				Config:    testAccCheckDatabaseSQLScriptInit(t),
			},
			{
				// The import saves no script, and runs none
				Config:             config("v1"),
				ResourceName:       name,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateId:      "mssql://localhost:1433/master/sqlscript/test_import?azure=false",
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("expected 1 imported resource, got %d", len(states))
					}
					attributes := states[0].Attributes
					if attributes["database"] != "master" || attributes["create_script"] != "" || attributes["delete_script"] != "" {
						return fmt.Errorf("unexpected imported state: database=%q create_script=%q delete_script=%q", attributes["database"], attributes["create_script"], attributes["delete_script"])
					}
					return testAccCheckSQLScriptRuns("master", "outside")(nil)
				},
			},
			{
				// The first apply after the import saves the scripts without running them
				Config: config("v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "create_script", importCreateScript("v1")),
					resource.TestCheckResourceAttr(name, "delete_script", importDeleteScript),
					testAccCheckSQLScriptRuns("master", "outside"),
				),
			},
			{
				// A later change runs the script
				Config: config("v2"),
				Check:  testAccCheckSQLScriptRuns("master", "outside,v2"),
			},
		},
	})
}

func TestAccDatabaseSQLScript_Local_InvalidIdImport(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseSQLScriptInit(t),
			},
			{
				Config:        testAccCheckDatabaseSQLScript(t, "test_import_invalid", "login", map[string]interface{}{"database": "master", "create_script": testCreateScript, "delete_script": testDeleteScript}),
				ResourceName:  "mssql_database_sqlscript.test_import_invalid",
				ImportState:   true,
				ImportStateId: "mssql://localhost:1433/master/script/test_import_invalid?azure=false",
				ExpectError:   regexp.MustCompile(`invalid ID format`),
			},
			{
				Config:        testAccCheckDatabaseSQLScript(t, "test_import_invalid", "login", map[string]interface{}{"database": "master", "create_script": testCreateScript, "delete_script": testDeleteScript}),
				ResourceName:  "mssql_database_sqlscript.test_import_invalid",
				ImportState:   true,
				ImportStateId: "mssql://localhost:1433/no_such_db/sqlscript/test_import_invalid?azure=false",
				ExpectError:   regexp.MustCompile(`database \[no_such_db\] does not exist`),
			},
		},
	})
}

// testAccCheckDatabaseSQLScriptInit returns a configuration without the resource, to initialise the working
// directory before a step that imports into it.
func testAccCheckDatabaseSQLScriptInit(t *testing.T) string {
	res, err := templateToString("init", `data "mssql_database" "init" {
				server {
					host = "localhost"
					login {}
				}
				database_name = "master"
			}`, map[string]interface{}{})
	if err != nil {
		t.Fatalf("%s", err)
	}
	return res
}

// localTestServerAttributes returns the server block of the local SQL Server, as state attributes.
func localTestServerAttributes() map[string]string {
	return map[string]string{
		"server.0.host":             "localhost",
		"server.0.port":             "1433",
		"server.0.login.0.username": os.Getenv("MSSQL_USERNAME"),
		"server.0.login.0.password": os.Getenv("MSSQL_PASSWORD"),
	}
}

// testAccRunSQLScript runs a script in a database of the local SQL Server, outside of Terraform.
func testAccRunSQLScript(t *testing.T, database, script string) {
	connector, err := getTestConnector(localTestServerAttributes())
	if err != nil {
		t.Fatalf("%s", err)
	}
	if err = connector.DataBaseExecuteScript(database, script); err != nil {
		t.Fatalf("%s", err)
	}
}

// testAccCheckSQLScriptRuns checks the tags recorded in dbo.TestRuns, in the order the script ran.
func testAccCheckSQLScriptRuns(database, tags string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		connector, err := getTestConnector(localTestServerAttributes())
		if err != nil {
			return err
		}
		check := fmt.Sprintf(`DECLARE @tags NVARCHAR(MAX) = (SELECT STRING_AGG(tag, ',') WITHIN GROUP (ORDER BY n) FROM dbo.TestRuns)
			IF ISNULL(@tags, '') <> N'%[1]s' BEGIN
				DECLARE @msg NVARCHAR(2048) = CONCAT('expected runs [%[1]s], got [', @tags, ']');
				THROW 50000, @msg, 1
			END`, tags)
		return connector.DataBaseExecuteScript(database, check)
	}
}

// testAccCheckDatabaseSQLScriptImportDestroy checks that delete_script, saved by the first apply after the
// import, ran on destroy.
func testAccCheckDatabaseSQLScriptImportDestroy(state *terraform.State) error {
	connector, err := getTestConnector(localTestServerAttributes())
	if err != nil {
		return err
	}
	check := "IF OBJECT_ID(N'dbo.TestRuns', N'U') IS NOT NULL THROW 50000, 'table dbo.TestRuns still exists', 1"
	return connector.DataBaseExecuteScript("master", check)
}
