package mssql

import (
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDatabaseOptions_Local_Basic_Create(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseOptionsDestroy(state) },
		Steps: []resource.TestStep{
			{
				// master is not dropped with the options, so CheckDestroy checks that they are set back
				Config: testAccCheckDatabaseOptions(t, "local_test_create", "login", map[string]interface{}{"database": "master", "recovery_model": "FULL", "parameterization": "FORCED", "target_recovery_time": 90, "trustworthy": "true"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseOptionsExists("mssql_database_options.local_test_create", Check{"recovery_model", "==", "FULL"}, Check{"parameterization", "==", "FORCED"}, Check{"target_recovery_time", "==", 90}, Check{"trustworthy", "==", true}),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "id", "sqlserver://localhost:1433/master/options"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "database", "master"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "recovery_model", "FULL"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "parameterization", "FORCED"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "target_recovery_time", "90"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "trustworthy", "true"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "auto_create_statistics", "true"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "page_verify", "CHECKSUM"),
					resource.TestCheckResourceAttrSet("mssql_database_options.local_test_create", "compatibility_level"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "original_values.%", "13"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "original_values.recovery_model", "SIMPLE"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "original_values.parameterization", "SIMPLE"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "original_values.trustworthy", "false"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "server.0.host", "localhost"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "server.0.login.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "server.0.login.0.username", os.Getenv("MSSQL_USERNAME")),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "server.0.login.0.password", os.Getenv("MSSQL_PASSWORD")),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_create", "server.0.azure_login.#", "0"),
				),
			},
		},
	})
}

func TestAccDatabaseOptions_Local_Basic_Update(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		IsUnitTest:        runLocalAccTests,
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseOptionsDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseOptions(t, "local_test_update", "login", map[string]interface{}{"database_name": "tf_acc_test_options_update", "recovery_model": "BULK_LOGGED", "auto_create_statistics": "false", "compatibility_level": 160}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseOptionsExists("mssql_database_options.local_test_update", Check{"recovery_model", "==", "BULK_LOGGED"}, Check{"auto_create_statistics", "==", false}, Check{"compatibility_level", "==", 160}),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "original_values.recovery_model", "FULL"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "original_values.auto_create_statistics", "true"),
				),
			},
			{
				// The original values are kept from the creation of the resource
				Config: testAccCheckDatabaseOptions(t, "local_test_update", "login", map[string]interface{}{"database_name": "tf_acc_test_options_update", "recovery_model": "SIMPLE", "auto_create_statistics": "false", "compatibility_level": 160, "delayed_durability": "FORCED", "trustworthy": "true"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseOptionsExists("mssql_database_options.local_test_update", Check{"recovery_model", "==", "SIMPLE"}, Check{"delayed_durability", "==", "FORCED"}, Check{"trustworthy", "==", true}),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "recovery_model", "SIMPLE"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "delayed_durability", "FORCED"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "trustworthy", "true"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "original_values.recovery_model", "FULL"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "original_values.delayed_durability", "DISABLED"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "original_values.trustworthy", "false"),
				),
			},
			{
				// An option removed from the configuration keeps its value on the database
				Config: testAccCheckDatabaseOptions(t, "local_test_update", "login", map[string]interface{}{"database_name": "tf_acc_test_options_update", "recovery_model": "SIMPLE"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseOptionsExists("mssql_database_options.local_test_update", Check{"auto_create_statistics", "==", false}, Check{"compatibility_level", "==", 160}, Check{"trustworthy", "==", true}),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "auto_create_statistics", "false"),
					resource.TestCheckResourceAttr("mssql_database_options.local_test_update", "compatibility_level", "160"),
				),
			},
			{
				// Removing the resource sets the options back to their original values
				Config: testAccCheckDatabaseOptions(t, "local_test_update", "login", map[string]interface{}{"database_name": "tf_acc_test_options_update", "no_options": true}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseOptionsExists("mssql_database.local_test_update", Check{"recovery_model", "==", "FULL"}, Check{"auto_create_statistics", "==", true}, Check{"compatibility_level", "!=", 160}, Check{"delayed_durability", "==", "DISABLED"}, Check{"trustworthy", "==", false}),
				),
			},
		},
	})
}

func TestAccDatabaseOptions_Azure_Basic_Create(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviders,
		CheckDestroy:      func(state *terraform.State) error { return testAccCheckDatabaseOptionsDestroy(state) },
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDatabaseOptions(t, "azure_test_create", "azure", map[string]interface{}{"database": "testdb", "allow_snapshot_isolation": "true", "parameterization": "FORCED"}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDatabaseOptionsExists("mssql_database_options.azure_test_create", Check{"allow_snapshot_isolation", "==", true}, Check{"parameterization", "==", "FORCED"}),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "id", "sqlserver://"+os.Getenv("TF_ACC_SQL_SERVER")+":1433/testdb/options"),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "database", "testdb"),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "allow_snapshot_isolation", "true"),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "parameterization", "FORCED"),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "original_values.%", "13"),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "server.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "server.0.host", os.Getenv("TF_ACC_SQL_SERVER")),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "server.0.port", "1433"),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "server.0.azure_login.#", "1"),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "server.0.azure_login.0.tenant_id", os.Getenv("MSSQL_TENANT_ID")),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "server.0.azure_login.0.client_id", os.Getenv("MSSQL_CLIENT_ID")),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "server.0.azure_login.0.client_secret", os.Getenv("MSSQL_CLIENT_SECRET")),
					resource.TestCheckResourceAttr("mssql_database_options.azure_test_create", "server.0.login.#", "0"),
				),
			},
		},
	})
}

func testAccCheckDatabaseOptions(t *testing.T, name string, login string, data map[string]interface{}) string {
	text := `{{ if .database_name }}
			resource "mssql_database" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database_name = "{{ .database_name }}"
			}
			{{ end }}
			{{ if not .no_options }}
			resource "mssql_database_options" "{{ .name }}" {
				server {
					host = "{{ .host }}"
					{{if eq .login "fedauth"}}azuread_default_chain_auth {}{{ else if eq .login "msi"}}azuread_managed_identity_auth {}{{ else if eq .login "azure" }}azure_login {}{{ else }}login {}{{ end }}
				}
				database = {{ if .database_name }}mssql_database.{{ .name }}.database_name{{ else }}"{{ .database }}"{{ end }}
				{{ with .recovery_model }}recovery_model = "{{ . }}"{{ end }}
				{{ with .compatibility_level }}compatibility_level = {{ . }}{{ end }}
				{{ with .allow_snapshot_isolation }}allow_snapshot_isolation = {{ . }}{{ end }}
				{{ with .auto_create_statistics }}auto_create_statistics = {{ . }}{{ end }}
				{{ with .page_verify }}page_verify = "{{ . }}"{{ end }}
				{{ with .target_recovery_time }}target_recovery_time = {{ . }}{{ end }}
				{{ with .delayed_durability }}delayed_durability = "{{ . }}"{{ end }}
				{{ with .parameterization }}parameterization = "{{ . }}"{{ end }}
				{{ with .trustworthy }}trustworthy = {{ . }}{{ end }}
			}
			{{ end }}`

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

// testAccCheckDatabaseOptionsDestroy checks that the options of a database that still exists are
// back to the original values saved in the state.
func testAccCheckDatabaseOptionsDestroy(state *terraform.State) error {
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "mssql_database_options" {
			continue
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		// The database can be dropped together with the options
		database := rs.Primary.Attributes["database"]
		db, err := connector.GetDatabase(database)
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}
		if db == nil {
			continue
		}

		options, err := connector.GetDatabaseOptions(database)
		if err != nil {
			return fmt.Errorf("expected no error, got %s", err)
		}

		actual := map[string]string{
			"recovery_model":               options.RecoveryModel,
			"compatibility_level":          strconv.Itoa(options.CompatibilityLevel),
			"allow_snapshot_isolation":     strconv.FormatBool(options.AllowSnapshotIsolation),
			"auto_close":                   strconv.FormatBool(options.AutoClose),
			"auto_shrink":                  strconv.FormatBool(options.AutoShrink),
			"auto_create_statistics":       strconv.FormatBool(options.AutoCreateStatistics),
			"auto_update_statistics":       strconv.FormatBool(options.AutoUpdateStatistics),
			"auto_update_statistics_async": strconv.FormatBool(options.AutoUpdateStatisticsAsync),
			"page_verify":                  options.PageVerify,
			"target_recovery_time":         strconv.Itoa(options.TargetRecoveryTime),
			"delayed_durability":           options.DelayedDurability,
			"parameterization":             options.Parameterization,
			"trustworthy":                  strconv.FormatBool(options.Trustworthy),
		}
		for name, value := range actual {
			if expected := rs.Primary.Attributes["original_values."+name]; value != expected {
				return fmt.Errorf("expected %s of database [%s] to be set back to %s, got %s", name, database, expected, value)
			}
		}
	}
	return nil
}

// testAccCheckDatabaseOptionsExists checks the options on the database of an mssql_database_options
// or an mssql_database resource.
func testAccCheckDatabaseOptionsExists(resource string, checks ...Check) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rs, ok := state.RootModule().Resources[resource]
		if !ok {
			return fmt.Errorf("not found: %s", resource)
		}
		var database string
		switch rs.Type {
		case "mssql_database_options":
			database = rs.Primary.Attributes["database"]
		case "mssql_database":
			database = rs.Primary.Attributes["database_name"]
		default:
			return fmt.Errorf("expected resource of type mssql_database_options or mssql_database, got %s", rs.Type)
		}
		if rs.Primary.ID == "" {
			return fmt.Errorf("no record ID is set")
		}

		connector, err := getTestConnector(rs.Primary.Attributes)
		if err != nil {
			return err
		}

		options, err := connector.GetDatabaseOptions(database)
		if err != nil {
			return fmt.Errorf("error: %s", err)
		}
		if options == nil {
			return fmt.Errorf("database [%s] does not exist", database)
		}

		for _, check := range checks {
			var actual interface{}
			switch check.name {
			case "recovery_model":
				actual = options.RecoveryModel
			case "compatibility_level":
				actual = options.CompatibilityLevel
			case "allow_snapshot_isolation":
				actual = options.AllowSnapshotIsolation
			case "auto_create_statistics":
				actual = options.AutoCreateStatistics
			case "target_recovery_time":
				actual = options.TargetRecoveryTime
			case "delayed_durability":
				actual = options.DelayedDurability
			case "parameterization":
				actual = options.Parameterization
			case "trustworthy":
				actual = options.Trustworthy
			default:
				return fmt.Errorf("unknown property %s", check.name)
			}
			if (check.op == "" || check.op == "==") && !equal(check.expected, actual) {
				return fmt.Errorf("expected %s == %v, got %v", check.name, check.expected, actual)
			}
			if check.op == "!=" && equal(check.expected, actual) {
				return fmt.Errorf("expected %s != %v, got %v", check.name, check.expected, actual)
			}
		}
		return nil
	}
}
