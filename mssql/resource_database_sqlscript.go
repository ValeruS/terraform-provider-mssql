package mssql

import (
	"context"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/id"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/pkg/errors"
)

func resourceDatabaseSQLScript() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceDatabaseSQLScriptCreate,
		ReadContext:   resourceDatabaseSQLScriptRead,
		UpdateContext: resourceDatabaseSQLScriptUpdate,
		DeleteContext: resourceDatabaseSQLScriptDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceDatabaseSQLScriptImport,
		},
		Schema: map[string]*schema.Schema{
			serverProp: {
				Type:     schema.TypeList,
				MaxItems: 1,
				Required: true,
				Elem: &schema.Resource{
					Schema: getServerSchema(serverProp),
				},
			},
			databaseProp: {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			createScriptProp: {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			deleteScriptProp: {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			triggersProp: {
				Type:     schema.TypeMap,
				Optional: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Create: defaultTimeout,
			Read:   defaultTimeout,
			Update: defaultTimeout,
			Delete: defaultTimeout,
		},
	}
}

type DatabaseSQLScriptConnector interface {
	DataBaseExecuteScript(ctx context.Context, database string, script string) error
	DatabaseExists(ctx context.Context, database string) (bool, error)
}

func resourceDatabaseSQLScriptCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "sqlscript", "create")

	database := data.Get(databaseProp).(string)
	script := data.Get(createScriptProp).(string)

	connector, err := getDatabaseSQLScriptConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err := connector.DataBaseExecuteScript(ctx, database, script); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to execute create_script in database [%s]", database))
	}

	data.SetId(getDatabaseSQLScriptID(data, id.PrefixedUniqueId("")))

	logger.Info().Msgf("executed create_script in database [%s]", database)

	return resourceDatabaseSQLScriptRead(ctx, data, meta)
}

// resourceDatabaseSQLScriptRead runs no script: what a script created cannot be read back.
// It only checks that the database still exists, so the script runs again if it was dropped.
func resourceDatabaseSQLScriptRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "sqlscript", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	database := data.Get(databaseProp).(string)

	connector, err := getDatabaseSQLScriptConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	exists, err := connector.DatabaseExists(ctx, database)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to check if database [%s] exists", database))
	}
	if !exists {
		logger.Info().Msgf("Database [%s] does not exist", database)
		data.SetId("")
	}

	return nil
}

func resourceDatabaseSQLScriptUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "sqlscript", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	// A change of delete_script or of the server block only updates the state
	if !data.HasChanges(createScriptProp, triggersProp) {
		return nil
	}

	database := data.Get(databaseProp).(string)
	script := data.Get(createScriptProp).(string)

	// An imported resource has no create_script in the state, while one created by Terraform
	// always has one. Its scripts are saved without running, as its objects already exist.
	if oldScript, _ := data.GetChange(createScriptProp); oldScript.(string) == "" {
		logger.Info().Msgf("saved the scripts of the imported resource in database [%s] without running them", database)
		return append(diag.Diagnostics{{
			Severity: diag.Warning,
			Summary:  "Imported SQL script not run",
			Detail:   "The scripts were saved in the state without running, as the resource was imported. create_script runs after a later change to create_script or triggers.",
		}}, resourceDatabaseSQLScriptRead(ctx, data, meta)...)
	}

	connector, err := getDatabaseSQLScriptConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err := connector.DataBaseExecuteScript(ctx, database, script); err != nil {
		// Keep the previous values in the state, so the next plan runs the script again
		data.Partial(true)
		return diag.FromErr(errors.Wrapf(err, "unable to execute create_script in database [%s]", database))
	}

	logger.Info().Msgf("executed create_script in database [%s]", database)

	return resourceDatabaseSQLScriptRead(ctx, data, meta)
}

func resourceDatabaseSQLScriptDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "sqlscript", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	database := data.Get(databaseProp).(string)
	script := data.Get(deleteScriptProp).(string)

	var diags diag.Diagnostics
	if data.Get(createScriptProp).(string) == "" {
		// Imported, and destroyed before any apply saved its scripts
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Warning,
			Summary:  "Imported SQL script destroyed without running delete_script",
			Detail:   "The resource was imported and destroyed before an apply saved its scripts in the state, so no script ran.",
		})
	}

	if script != "" {
		connector, err := getDatabaseSQLScriptConnector(meta, data)
		if err != nil {
			return diag.FromErr(err)
		}

		if err := connector.DataBaseExecuteScript(ctx, database, script); err != nil {
			return diag.FromErr(errors.Wrapf(err, "unable to execute delete_script in database [%s]", database))
		}

		logger.Info().Msgf("executed delete_script in database [%s]", database)
	}

	data.SetId("")

	return diags
}

func resourceDatabaseSQLScriptImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "sqlscript", "import")
	// The query string of the import ID can hold credentials
	logger.Debug().Msgf("Import %s", strings.SplitN(data.Id(), "?", 2)[0])

	server, u, err := serverFromId(data.Id())
	if err != nil {
		return nil, err
	}
	if err = data.Set(serverProp, server); err != nil {
		return nil, err
	}

	parts := strings.Split(u.Path, "/")
	if len(parts) != 4 || parts[2] != "sqlscript" || parts[1] == "" || parts[3] == "" {
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/databasename/sqlscript/name', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}
	if err = data.Set(databaseProp, parts[1]); err != nil {
		return nil, err
	}

	data.SetId(getDatabaseSQLScriptID(data, parts[3]))

	database := data.Get(databaseProp).(string)

	connector, err := getDatabaseSQLScriptConnector(meta, data)
	if err != nil {
		return nil, err
	}

	exists, err := connector.DatabaseExists(ctx, database)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to check if database [%s] exists", database)
	}
	if !exists {
		return nil, errors.Errorf("database [%s] does not exist", database)
	}

	// The scripts cannot be read back from the database: they stay empty until the next apply saves them
	return []*schema.ResourceData{data}, nil
}

func getDatabaseSQLScriptConnector(meta interface{}, data *schema.ResourceData) (DatabaseSQLScriptConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(DatabaseSQLScriptConnector), nil
}
