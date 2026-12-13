package mssql

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDatabaseFile_Local_Basic_Create(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseFileDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_create", map[string]map[string]string{
					"data": {"name": "tf_acc_test_dbfile_create_data2", "filename": "/var/opt/mssql/data/tf_acc_test_dbfile_create_data2.ndf"},
					"log":  {"name": "tf_acc_test_dbfile_create_log2", "filename": "/var/opt/mssql/data/tf_acc_test_dbfile_create_log2.ldf", "type": "LOG"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseFileExists("mssql_database_file.data",
						Check{"filename", "==", "/var/opt/mssql/data/tf_acc_test_dbfile_create_data2.ndf"},
						Check{"type", "==", "DATA"},
						Check{"sizes", "==", "8/-1/64"},
					),
					testAccCheckDatabaseFileExists("mssql_database_file.log",
						Check{"filename", "==", "/var/opt/mssql/data/tf_acc_test_dbfile_create_log2.ldf"},
						Check{"type", "==", "LOG"},
						Check{"sizes", "==", "8/-1/64"},
					),
					resource.TestCheckResourceAttr("mssql_database_file.data", "type", "DATA"),
					resource.TestCheckResourceAttr("mssql_database_file.data", "size_mb", "8"),
					resource.TestCheckResourceAttr("mssql_database_file.data", "max_size_mb", "-1"),
					resource.TestCheckResourceAttr("mssql_database_file.data", "file_growth_mb", "64"),
					resource.TestCheckResourceAttr("mssql_database_file.data", "empty_file_on_destroy", "true"),
					resource.TestCheckResourceAttr("mssql_database_file.log", "type", "LOG"),
				),
			},
		},
	})
}

func TestAccDatabaseFile_Local_Basic_Create_Size(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseFileDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_size", map[string]map[string]string{
					"data": {"name": "tf_acc_test_dbfile_size_data2", "filename": "/var/opt/mssql/data/tf_acc_test_dbfile_size_data2.ndf", "size_mb": "20", "max_size_mb": "50", "file_growth_mb": "0"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseFileExists("mssql_database_file.data",
						Check{"sizes", "==", "20/50/0"},
					),
					resource.TestCheckResourceAttr("mssql_database_file.data", "size_mb", "20"),
					resource.TestCheckResourceAttr("mssql_database_file.data", "max_size_mb", "50"),
					resource.TestCheckResourceAttr("mssql_database_file.data", "file_growth_mb", "0"),
				),
			},
		},
	})
}

func TestAccDatabaseFile_Local_Basic_Update(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseFileDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_update", map[string]map[string]string{
					"data": {"name": "tf_acc_test_dbfile_update_data2", "filename": "/var/opt/mssql/data/tf_acc_test_dbfile_update_data2.ndf", "size_mb": "10", "max_size_mb": "100"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseFileExists("mssql_database_file.data",
						Check{"sizes", "==", "10/100/64"},
					),
				),
			},
			{
				// The logical name is renamed in place and a larger size grows the file
				Config: testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_update", map[string]map[string]string{
					"data": {"name": "tf_acc_test_dbfile_update_data3", "filename": "/var/opt/mssql/data/tf_acc_test_dbfile_update_data2.ndf", "size_mb": "20", "max_size_mb": "-1", "file_growth_mb": "16"},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseFileExists("mssql_database_file.data",
						Check{"filename", "==", "/var/opt/mssql/data/tf_acc_test_dbfile_update_data2.ndf"},
						Check{"sizes", "==", "20/-1/16"},
					),
					resource.TestCheckResourceAttr("mssql_database_file.data", "name", "tf_acc_test_dbfile_update_data3"),
					resource.TestCheckResourceAttr("mssql_database_file.data", "size_mb", "20"),
				),
			},
			{
				// A size smaller than the current size shows no difference and the file is not shrunk
				Config: testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_update", map[string]map[string]string{
					"data": {"name": "tf_acc_test_dbfile_update_data3", "filename": "/var/opt/mssql/data/tf_acc_test_dbfile_update_data2.ndf", "size_mb": "15", "max_size_mb": "-1", "file_growth_mb": "16"},
				}),
				PlanOnly: true,
			},
		},
	})
}

func TestAccDatabaseFile_Local_EmptyFileOnDestroy(t *testing.T) {
	file := map[string]string{"name": "tf_acc_test_dbfile_empty_data2", "filename": "/var/opt/mssql/data/tf_acc_test_dbfile_empty_data2.ndf", "size_mb": "20", "empty_file_on_destroy": "false"}
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseFileDestroy(state) },
		Steps: []resource.TestStep{
			{
				// About 16 MB of rows: part of them is written to the second file
				Config: testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_empty", map[string]map[string]string{"data": file}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseFileExists("mssql_database_file.data"),
					func(state *terraform.State) error {
						connector, err := getTestConnector(state.RootModule().Resources["mssql_database_file.data"].Primary.Attributes)
						if err != nil {
							return err
						}
						return connector.DataBaseExecuteScript("tf_acc_test_dbfile_empty", `
							CREATE TABLE [dbo].[rows] ([id] int IDENTITY PRIMARY KEY, [pad] char(4000) NOT NULL DEFAULT 'x')
							INSERT INTO [dbo].[rows] DEFAULT VALUES
							WHILE (SELECT COUNT(*) FROM [dbo].[rows]) < 4096
								INSERT INTO [dbo].[rows] ([pad]) SELECT [pad] FROM [dbo].[rows]`)
					},
				),
			},
			{
				Config:      testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_empty", map[string]map[string]string{}),
				ExpectError: regexp.MustCompile(`cannot be removed because it is not empty`),
			},
			{
				Config: testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_empty", map[string]map[string]string{
					"data": {"name": file["name"], "filename": file["filename"], "size_mb": file["size_mb"], "empty_file_on_destroy": "true"},
				}),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("mssql_database_file.data", "empty_file_on_destroy", "true"),
				),
			},
			{
				// The rows of the removed file are moved to the primary data file
				Config: testAccCheckDatabaseFile(t, "tf_acc_test_dbfile_empty", map[string]map[string]string{}),
				Check: resource.ComposeTestCheckFunc(
					func(state *terraform.State) error {
						connector, err := getTestConnector(state.RootModule().Resources["mssql_database.db"].Primary.Attributes)
						if err != nil {
							return err
						}
						removed, err := connector.GetDatabaseFile("tf_acc_test_dbfile_empty", file["name"])
						if err != nil {
							return err
						}
						if removed != nil {
							return fmt.Errorf("file [%s] still exists", file["name"])
						}
						return connector.DataBaseExecuteScript("tf_acc_test_dbfile_empty", "IF (SELECT COUNT(*) FROM [dbo].[rows]) <> 4096 THROW 50000, 'rows were lost', 1")
					},
				),
			},
		},
	})
}

func testAccCheckDatabaseFile(t *testing.T, databaseName string, files map[string]map[string]string) string {
	text := `resource "mssql_database" "db" {
				server {
					host = "{{ .host }}"
					login {}
				}
				database_name = "{{ .database_name }}"
			}
			{{ range $name, $file := .files }}
			resource "mssql_database_file" "{{ $name }}" {
				server {
					host = "{{ $.host }}"
					login {}
				}
				database = mssql_database.db.database_name
				name     = "{{ $file.name }}"
				filename = "{{ $file.filename }}"
				{{ with $file.type }}type = "{{ . }}"{{ end }}
				{{ with $file.size_mb }}size_mb = {{ . }}{{ end }}
				{{ with $file.max_size_mb }}max_size_mb = {{ . }}{{ end }}
				{{ with $file.file_growth_mb }}file_growth_mb = {{ . }}{{ end }}
				{{ with $file.empty_file_on_destroy }}empty_file_on_destroy = {{ . }}{{ end }}
			}
			{{ end }}`

	data := map[string]interface{}{
		"host":          "localhost",
		"database_name": databaseName,
		"files":         files,
	}
	res, err := templateToString(databaseName, text, data)
	if err != nil {
		t.Fatalf("%s", err)
	}
	return res
}

func testAccCheckDatabaseFileDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "mssql_database_file" {
			continue
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		database := rs.Primary.Attributes["database"]
		name := rs.Primary.Attributes["name"]
		file, err := connector.GetDatabaseFile(database, name)
		if file != nil {
			return fmt.Errorf("file [%s] of database [%s] still exists", name, database)
		}
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
	}
	return nil
}

func testAccCheckDatabaseFileExists(resource string, checks ...Check) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resource]
		if !ok {
			return fmt.Errorf("not found: %s", resource)
		}
		if rs.Type != "mssql_database_file" {
			return fmt.Errorf("expected resource of type %s, got %s", "mssql_database_file", rs.Type)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no record ID is set")
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		database := rs.Primary.Attributes["database"]
		name := rs.Primary.Attributes["name"]
		file, err := connector.GetDatabaseFile(database, name)
		if err != nil {
			return fmt.Errorf("error fetching file: %s", err)
		}
		if file == nil {
			return fmt.Errorf("file [%s] of database [%s] does not exist", name, database)
		}

		for _, check := range checks {
			var actual interface{}
			switch check.name {
			case "filename":
				actual = file.Filename
			case "type":
				actual = "DATA"
				if file.IsLog {
					actual = "LOG"
				}
			case "sizes":
				actual = fmt.Sprintf("%d/%d/%d", *file.SizeMB, *file.MaxSizeMB, *file.FileGrowthMB)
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
