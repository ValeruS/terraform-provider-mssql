package mssql

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDatabase_Local_Basic_Import(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_import", "login", map[string]interface{}{"database_name": "tf_acc_test_db_import"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_import"),
				),
			},
			{
				ResourceName:      "mssql_database.local_import",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_database.local_import", "", "auth=login"),
			},
		},
	})
}

func TestAccDatabase_Local_Basic_Create(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_basic_create", "login", map[string]interface{}{"database_name": "tf_acc_test_db_create"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_basic_create",
						Check{"primary_files", "==", []string{"tf_acc_test_db_create=/var/opt/mssql/data/tf_acc_test_db_create.mdf"}},
						Check{"log_files", "==", []string{"tf_acc_test_db_create_log=/var/opt/mssql/data/tf_acc_test_db_create_log.ldf"}},
					),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "database_name", "tf_acc_test_db_create"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttrSet("mssql_database.local_basic_create", "database_id"),
					resource.TestCheckResourceAttrSet("mssql_database.local_basic_create", "collation"),
					resource.TestCheckResourceAttrSet("mssql_database.local_basic_create", "compatibility_level"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "primary_file.#", "1"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "primary_file.0.name", "tf_acc_test_db_create"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "primary_file.0.filename", "/var/opt/mssql/data/tf_acc_test_db_create.mdf"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "log_file.#", "1"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "log_file.0.name", "tf_acc_test_db_create_log"),
					resource.TestCheckResourceAttr("mssql_database.local_basic_create", "log_file.0.filename", "/var/opt/mssql/data/tf_acc_test_db_create_log.ldf"),
				),
			},
		},
	})
}

func TestAccDatabase_Local_Basic_Create_Collation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_collation_create", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_collation",
					"collation":     "SQL_Latin1_General_CP1_CI_AS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_collation_create",
						Check{"collation", "==", "SQL_Latin1_General_CP1_CI_AS"},
					),
					resource.TestCheckResourceAttr("mssql_database.local_collation_create", "database_name", "tf_acc_test_db_collation"),
					resource.TestCheckResourceAttr("mssql_database.local_collation_create", "collation", "SQL_Latin1_General_CP1_CI_AS"),
				),
			},
		},
	})
}

func TestAccDatabase_Local_Basic_Update_DatabaseName(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_database_name_update", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_database_name1",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_database_name_update",
						Check{"database_name", "==", "tf_acc_test_db_database_name1"},
					),
					resource.TestCheckResourceAttr("mssql_database.local_database_name_update", "database_name", "tf_acc_test_db_database_name1"),
				),
			},
			{
				Config: testAccCheckDatabase(t, "local_database_name_update", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_database_name2",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_database_name_update",
						Check{"database_name", "==", "tf_acc_test_db_database_name2"},
					),
					resource.TestCheckResourceAttr("mssql_database.local_database_name_update", "database_name", "tf_acc_test_db_database_name2"),
				),
			},
		},
	})
}

func TestAccDatabase_Local_Basic_Update_Collation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_collation_update", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_coll_update",
					"collation":     "SQL_Latin1_General_CP1_CI_AS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_collation_update",
						Check{"collation", "==", "SQL_Latin1_General_CP1_CI_AS"},
					),
					resource.TestCheckResourceAttr("mssql_database.local_collation_update", "collation", "SQL_Latin1_General_CP1_CI_AS"),
				),
			},
			{
				Config: testAccCheckDatabase(t, "local_collation_update", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_coll_update",
					"collation":     "SQL_Latin1_General_CP1_CS_AS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_collation_update",
						Check{"collation", "==", "SQL_Latin1_General_CP1_CS_AS"},
					),
					resource.TestCheckResourceAttr("mssql_database.local_collation_update", "collation", "SQL_Latin1_General_CP1_CS_AS"),
				),
			},
		},
	})
}

func TestAccDatabase_Local_Basic_Update_DatabaseName_and_Collation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_db_coll_update", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_and_coll_update1",
					"collation":     "SQL_Latin1_General_CP1_CI_AS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_db_coll_update",
						Check{"collation", "==", "SQL_Latin1_General_CP1_CI_AS"},
					),
					resource.TestCheckResourceAttr("mssql_database.local_db_coll_update", "collation", "SQL_Latin1_General_CP1_CI_AS"),
				),
			},
			{
				Config: testAccCheckDatabase(t, "local_db_coll_update", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_and_coll_update2",
					"collation":     "SQL_Latin1_General_CP1_CS_AS",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_db_coll_update",
						Check{"collation", "==", "SQL_Latin1_General_CP1_CS_AS"},
					),
					resource.TestCheckResourceAttr("mssql_database.local_db_coll_update", "collation", "SQL_Latin1_General_CP1_CS_AS"),
				),
			},
		},
	})
}

func TestAccDatabase_Local_Files_Create(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_files_create", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_files",
					"primary_files": []map[string]string{
						{"name": "tf_acc_test_db_files_data", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_data.mdf"},
						{"name": "tf_acc_test_db_files_data2", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_data2.ndf"},
					},
					"log_files": []map[string]string{
						{"name": "tf_acc_test_db_files_log", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_log.ldf"},
						{"name": "tf_acc_test_db_files_log2", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_log2.ldf"},
					},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_create",
						Check{"primary_files", "==", []string{
							"tf_acc_test_db_files_data=/var/opt/mssql/data/tf_acc_test_db_files_data.mdf",
							"tf_acc_test_db_files_data2=/var/opt/mssql/data/tf_acc_test_db_files_data2.ndf",
						}},
						Check{"log_files", "==", []string{
							"tf_acc_test_db_files_log=/var/opt/mssql/data/tf_acc_test_db_files_log.ldf",
							"tf_acc_test_db_files_log2=/var/opt/mssql/data/tf_acc_test_db_files_log2.ldf",
						}},
					),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "primary_file.#", "2"),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "primary_file.0.name", "tf_acc_test_db_files_data"),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "primary_file.0.filename", "/var/opt/mssql/data/tf_acc_test_db_files_data.mdf"),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "primary_file.1.name", "tf_acc_test_db_files_data2"),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "primary_file.1.filename", "/var/opt/mssql/data/tf_acc_test_db_files_data2.ndf"),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "log_file.#", "2"),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "log_file.0.name", "tf_acc_test_db_files_log"),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "log_file.0.filename", "/var/opt/mssql/data/tf_acc_test_db_files_log.ldf"),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "log_file.1.name", "tf_acc_test_db_files_log2"),
					resource.TestCheckResourceAttr("mssql_database.local_files_create", "log_file.1.filename", "/var/opt/mssql/data/tf_acc_test_db_files_log2.ldf"),
				),
			},
			{
				ResourceName:      "mssql_database.local_files_create",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccImportStateId("mssql_database.local_files_create", "", "auth=login"),
			},
		},
	})
}

func TestAccDatabase_Local_Files_Update_Name(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_files_update", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_files_update",
					"primary_files": []map[string]string{{"name": "tf_acc_test_db_files_update_data", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_update_data.mdf"}},
					"log_files":     []map[string]string{{"name": "tf_acc_test_db_files_update_log", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_update_log.ldf"}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_update",
						Check{"primary_files", "==", []string{"tf_acc_test_db_files_update_data=/var/opt/mssql/data/tf_acc_test_db_files_update_data.mdf"}},
						Check{"log_files", "==", []string{"tf_acc_test_db_files_update_log=/var/opt/mssql/data/tf_acc_test_db_files_update_log.ldf"}},
					),
				),
			},
			{
				Config: testAccCheckDatabase(t, "local_files_update", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_files_update",
					"primary_files": []map[string]string{{"name": "tf_acc_test_db_files_update_data2", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_update_data.mdf"}},
					"log_files":     []map[string]string{{"name": "tf_acc_test_db_files_update_log2", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_update_log.ldf"}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_update",
						Check{"primary_files", "==", []string{"tf_acc_test_db_files_update_data2=/var/opt/mssql/data/tf_acc_test_db_files_update_data.mdf"}},
						Check{"log_files", "==", []string{"tf_acc_test_db_files_update_log2=/var/opt/mssql/data/tf_acc_test_db_files_update_log.ldf"}},
					),
					resource.TestCheckResourceAttr("mssql_database.local_files_update", "primary_file.0.name", "tf_acc_test_db_files_update_data2"),
					resource.TestCheckResourceAttr("mssql_database.local_files_update", "log_file.0.name", "tf_acc_test_db_files_update_log2"),
				),
			},
		},
	})
}

func TestAccDatabase_Local_Files_Add_Remove(t *testing.T) {
	data := "tf_acc_test_db_files_add_data=/var/opt/mssql/data/tf_acc_test_db_files_add_data.mdf"
	data2 := "tf_acc_test_db_files_add_data2=/var/opt/mssql/data/tf_acc_test_db_files_add_data2.ndf"
	data3 := "tf_acc_test_db_files_add_data3=/var/opt/mssql/data/tf_acc_test_db_files_add_data3.ndf"
	data4 := "tf_acc_test_db_files_add_data4=/var/opt/mssql/data/tf_acc_test_db_files_add_data4.ndf"
	log := "tf_acc_test_db_files_add_log=/var/opt/mssql/data/tf_acc_test_db_files_add_log.ldf"
	log2 := "tf_acc_test_db_files_add_log2=/var/opt/mssql/data/tf_acc_test_db_files_add_log2.ldf"
	files := func(files ...string) []map[string]string {
		res := make([]map[string]string, 0, len(files))
		for _, file := range files {
			parts := strings.SplitN(file, "=", 2)
			res = append(res, map[string]string{"name": parts[0], "filename": parts[1]})
		}
		return res
	}
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_files_add", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_files_add",
					"primary_files": files(data, data2, data3),
					"log_files":     files(log),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_add",
						Check{"primary_files", "==", []string{data, data2, data3}},
						Check{"log_files", "==", []string{log}},
					),
				),
			},
			{
				// Removes data2
				Config: testAccCheckDatabase(t, "local_files_add", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_files_add",
					"primary_files": files(data, data3),
					"log_files":     files(log),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_add",
						Check{"primary_files", "==", []string{data, data3}},
						Check{"log_files", "==", []string{log}},
					),
					resource.TestCheckResourceAttr("mssql_database.local_files_add", "primary_file.#", "2"),
				),
			},
			{
				// Adds data4, which reuses the file_id of data2 and comes before data3 on the server, and adds log2
				Config: testAccCheckDatabase(t, "local_files_add", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_files_add",
					"primary_files": files(data, data3, data4),
					"log_files":     files(log, log2),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_add",
						Check{"primary_files", "==", []string{data, data4, data3}},
						Check{"log_files", "==", []string{log, log2}},
					),
					resource.TestCheckResourceAttr("mssql_database.local_files_add", "primary_file.#", "3"),
					resource.TestCheckResourceAttr("mssql_database.local_files_add", "primary_file.1.name", "tf_acc_test_db_files_add_data3"),
					resource.TestCheckResourceAttr("mssql_database.local_files_add", "primary_file.2.name", "tf_acc_test_db_files_add_data4"),
					resource.TestCheckResourceAttr("mssql_database.local_files_add", "log_file.#", "2"),
				),
			},
			{
				// Removes log2
				Config: testAccCheckDatabase(t, "local_files_add", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_files_add",
					"primary_files": files(data, data3, data4),
					"log_files":     files(log),
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_add",
						Check{"primary_files", "==", []string{data, data4, data3}},
						Check{"log_files", "==", []string{log}},
					),
					resource.TestCheckResourceAttr("mssql_database.local_files_add", "log_file.#", "1"),
				),
			},
		},
	})
}

func TestAccDatabase_Local_Files_Update_Filename_ERROR(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_files_filename", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_files_filename",
					"primary_files": []map[string]string{{"name": "tf_acc_test_db_files_filename_data", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_filename_data.mdf"}},
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_filename",
						Check{"primary_files", "==", []string{"tf_acc_test_db_files_filename_data=/var/opt/mssql/data/tf_acc_test_db_files_filename_data.mdf"}},
					),
				),
			},
			{
				Config: testAccCheckDatabase(t, "local_files_filename", "login", map[string]interface{}{
					"database_name": "tf_acc_test_db_files_filename",
					"primary_files": []map[string]string{{"name": "tf_acc_test_db_files_filename_data", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_filename_other.mdf"}},
				}),
				ExpectError: regexp.MustCompile(`the first file in "primary_file" cannot be changed or removed on an existing database`),
			},
		},
	})
}

func TestAccDatabase_Local_Files_Size(t *testing.T) {
	data := func(size, maxSize, fileGrowth string) map[string]interface{} {
		return map[string]interface{}{
			"database_name": "tf_acc_test_db_files_size",
			"primary_files": []map[string]string{{"name": "tf_acc_test_db_files_size_data", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_size_data.mdf", "size_mb": size, "max_size_mb": maxSize, "file_growth_mb": fileGrowth}},
			"log_files":     []map[string]string{{"name": "tf_acc_test_db_files_size_log", "filename": "/var/opt/mssql/data/tf_acc_test_db_files_size_log.ldf", "size_mb": "5", "file_growth_mb": "0"}},
		}
	}
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabase(t, "local_files_size", "login", data("10", "100", "5")),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_size",
						Check{"primary_file_sizes", "==", []string{"tf_acc_test_db_files_size_data=10/100/5"}},
						Check{"log_file_sizes", "==", []string{"tf_acc_test_db_files_size_log=5/-1/0"}},
					),
					resource.TestCheckResourceAttr("mssql_database.local_files_size", "primary_file.0.size_mb", "10"),
					resource.TestCheckResourceAttr("mssql_database.local_files_size", "primary_file.0.max_size_mb", "100"),
					resource.TestCheckResourceAttr("mssql_database.local_files_size", "primary_file.0.file_growth_mb", "5"),
					resource.TestCheckResourceAttr("mssql_database.local_files_size", "log_file.0.max_size_mb", "-1"),
				),
			},
			{
				// The file grows and switches to a percentage growth outside of Terraform: the plan after this step
				// must stay empty
				Config: testAccCheckDatabase(t, "local_files_size", "login", data("20", "200", "")),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_size",
						Check{"primary_file_sizes", "==", []string{"tf_acc_test_db_files_size_data=20/200/5"}},
					),
					func(state *terraform.State) error {
						connector, err := getTestConnector(state.RootModule().Resources["mssql_database.local_files_size"].Primary.Attributes)
						if err != nil {
							return err
						}
						return connector.DataBaseExecuteScript("tf_acc_test_db_files_size", "ALTER DATABASE [tf_acc_test_db_files_size] MODIFY FILE (NAME = [tf_acc_test_db_files_size_data], SIZE = 30MB, FILEGROWTH = 10%)")
					},
				),
			},
			{
				// A size smaller than the current one is ignored; the percentage growth is read as -1 and replaced
				Config: testAccCheckDatabase(t, "local_files_size", "login", data("25", "200", "16")),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_size",
						Check{"primary_file_sizes", "==", []string{"tf_acc_test_db_files_size_data=30/200/16"}},
					),
					resource.TestCheckResourceAttr("mssql_database.local_files_size", "primary_file.0.size_mb", "30"),
				),
			},
			{
				Config: testAccCheckDatabase(t, "local_files_size", "login", data("40", "-1", "16")),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseExists("mssql_database.local_files_size",
						Check{"primary_file_sizes", "==", []string{"tf_acc_test_db_files_size_data=40/-1/16"}},
					),
				),
			},
		},
	})
}

func testAccCheckDatabase(t *testing.T, name string, login string, data map[string]interface{}) string {
	text := `resource "mssql_database" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database_name = "{{ .database_name }}"
				{{ with .collation }}collation = "{{ . }}"{{ end }}
				{{ range .primary_files }}
				primary_file {
					name     = "{{ .name }}"
					filename = "{{ .filename }}"
					{{ with .size_mb }}size_mb = {{ . }}{{ end }}
					{{ with .max_size_mb }}max_size_mb = {{ . }}{{ end }}
					{{ with .file_growth_mb }}file_growth_mb = {{ . }}{{ end }}
				}
				{{ end }}
				{{ range .log_files }}
				log_file {
					name     = "{{ .name }}"
					filename = "{{ .filename }}"
					{{ with .size_mb }}size_mb = {{ . }}{{ end }}
					{{ with .max_size_mb }}max_size_mb = {{ . }}{{ end }}
					{{ with .file_growth_mb }}file_growth_mb = {{ . }}{{ end }}
				}
				{{ end }}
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

func testAccCheckDatabaseDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "mssql_database" {
			continue
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		databaseName := rs.Primary.Attributes["database_name"]
		db, err := connector.GetDatabase(databaseName)
		if db != nil {
			return fmt.Errorf("database [%s] still exists", databaseName)
		}
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
	}
	return nil
}

func testAccCheckDatabaseExists(resource string, checks ...Check) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resource]
		if !ok {
			return fmt.Errorf("not found: %s", resource)
		}
		if rs.Type != "mssql_database" {
			return fmt.Errorf("expected resource of type %s, got %s", "mssql_database", rs.Type)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no record ID is set")
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		databaseName := rs.Primary.Attributes["database_name"]
		db, err := connector.GetDatabase(databaseName)
		if err != nil {
			return fmt.Errorf("error fetching database: %s", err)
		}
		if db == nil {
			return fmt.Errorf("database [%s] does not exist", databaseName)
		}
		if db.DatabaseName != databaseName {
			return fmt.Errorf("expected database name %s, got %s", databaseName, db.DatabaseName)
		}

		for _, check := range checks {
			var actual interface{}
			switch check.name {
			case "collation":
				actual = db.Collation
			case "database_name":
				actual = db.DatabaseName
			case "primary_files", "log_files":
				files := db.PrimaryFiles
				if check.name == "log_files" {
					files = db.LogFiles
				}
				names := make([]string, 0, len(files))
				for _, file := range files {
					names = append(names, file.Name+"="+file.Filename)
				}
				actual = names
			case "primary_file_sizes", "log_file_sizes":
				files := db.PrimaryFiles
				if check.name == "log_file_sizes" {
					files = db.LogFiles
				}
				sizes := make([]string, 0, len(files))
				for _, file := range files {
					sizes = append(sizes, fmt.Sprintf("%s=%d/%d/%d", file.Name, *file.SizeMB, *file.MaxSizeMB, *file.FileGrowthMB))
				}
				actual = sizes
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
