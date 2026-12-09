package mssql

import (
	"context"
	"fmt"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/ValeruS/terraform-provider-mssql/mssql/validate"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/pkg/errors"
)

func resourceExternalDatasource() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceExternalDatasourceCreate,
		ReadContext:   resourceExternalDatasourceRead,
		UpdateContext: resourceExternalDatasourceUpdate,
		DeleteContext: resourceExternalDatasourceDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceExternalDatasourceImport,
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
			datasourcenameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validate.SQLIdentifier,
			},
			datasourceIdProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			locationProp: {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
			credentialNameProp: {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validate.SQLIdentifier,
			},
			credentialIdProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			typeStrProp: {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringInSlice([]string{"BLOB_STORAGE", "RDBMS", "SHARD_MAP_MANAGER"}, false),
			},
			rdatabasenameProp: {
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validate.SQLIdentifier,
			},
			shardMapNameProp: {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringIsNotEmpty,
			},
			connectionOptionsProp: {
				Type:     schema.TypeString,
				Optional: true,
			},
			pushdownProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
		},
		CustomizeDiff: func(ctx context.Context, data *schema.ResourceDiff, m interface{}) error {
			// A credential cannot be removed with ALTER EXTERNAL DATA SOURCE
			if data.NewValueKnown(credentialNameProp) {
				oldCredential, newCredential := data.GetChange(credentialNameProp)
				if oldCredential.(string) != "" && newCredential.(string) == "" {
					if err := data.ForceNew(credentialNameProp); err != nil {
						return err
					}
				}
			}

			// Values that come from other resources may be unknown until apply
			if !data.NewValueKnown(typeStrProp) || !data.NewValueKnown(rdatabasenameProp) || !data.NewValueKnown(shardMapNameProp) {
				return nil
			}
			typeStr := data.Get(typeStrProp).(string)
			rdatabasename := data.Get(rdatabasenameProp).(string)
			shardmapname := data.Get(shardMapNameProp).(string)

			if (typeStr == "RDBMS" || typeStr == "SHARD_MAP_MANAGER") && rdatabasename == "" {
				return fmt.Errorf("%q is required when type is %s", rdatabasenameProp, typeStr)
			}
			if typeStr != "RDBMS" && typeStr != "SHARD_MAP_MANAGER" && rdatabasename != "" {
				return fmt.Errorf("%q can only be set when type is RDBMS or SHARD_MAP_MANAGER", rdatabasenameProp)
			}
			if typeStr == "SHARD_MAP_MANAGER" && shardmapname == "" {
				return fmt.Errorf("%q is required when type is SHARD_MAP_MANAGER", shardMapNameProp)
			}
			if typeStr != "SHARD_MAP_MANAGER" && shardmapname != "" {
				return fmt.Errorf("%q can only be set when type is SHARD_MAP_MANAGER", shardMapNameProp)
			}
			return nil
		},
		Timeouts: &schema.ResourceTimeout{
			Create: defaultTimeout,
			Read:   defaultTimeout,
			Update: defaultTimeout,
			Delete: defaultTimeout,
		},
	}
}

type ExternalDatasourceConnector interface {
	CreateExternalDatasource(ctx context.Context, database string, datasource model.ExternalDatasource) error
	GetExternalDatasource(ctx context.Context, database, datasourcename string) (*model.ExternalDatasource, error)
	UpdateExternalDatasource(ctx context.Context, database string, datasource model.ExternalDatasource, updateConnectionOptions bool) error
	DeleteExternalDatasource(ctx context.Context, database, datasourcename string) error
	DatabaseExists(ctx context.Context, database string) (bool, error)
}

func resourceExternalDatasourceCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "externaldatasource", "create")
	logger.Debug().Msgf("Create %s", getExternalDatasourceID(data))

	database := data.Get(databaseProp).(string)
	datasource := model.ExternalDatasource{
		DataSourceName:    data.Get(datasourcenameProp).(string),
		Location:          data.Get(locationProp).(string),
		CredentialName:    data.Get(credentialNameProp).(string),
		TypeStr:           data.Get(typeStrProp).(string),
		RDatabaseName:     data.Get(rdatabasenameProp).(string),
		ShardMapName:      data.Get(shardMapNameProp).(string),
		ConnectionOptions: data.Get(connectionOptionsProp).(string),
	}
	// PUSHDOWN is left out when it is not set, so that the server default is used
	if !data.GetRawConfig().GetAttr(pushdownProp).IsNull() {
		datasource.Pushdown = "OFF"
		if data.Get(pushdownProp).(bool) {
			datasource.Pushdown = "ON"
		}
	}

	connector, err := getExternalDatasourceConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.CreateExternalDatasource(ctx, database, datasource); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to create external data source [%s] on database [%s]", datasource.DataSourceName, database))
	}

	data.SetId(getExternalDatasourceID(data))

	logger.Info().Msgf("created external data source [%s] on database [%s]", datasource.DataSourceName, database)

	return resourceExternalDatasourceRead(ctx, data, meta)
}

func resourceExternalDatasourceRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "externaldatasource", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	database := data.Get(databaseProp).(string)
	datasourcename := data.Get(datasourcenameProp).(string)

	connector, err := getExternalDatasourceConnector(meta, data)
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
		return nil
	}

	datasource, err := connector.GetExternalDatasource(ctx, database, datasourcename)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read external data source [%s] on database [%s]", datasourcename, database))
	}
	if datasource == nil {
		logger.Info().Msgf("No external data source [%s] found on database [%s]", datasourcename, database)
		data.SetId("")
		return nil
	}

	if err = data.Set(datasourcenameProp, datasource.DataSourceName); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(datasourceIdProp, datasource.DataSourceId); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(locationProp, datasource.Location); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(credentialNameProp, datasource.CredentialName); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(credentialIdProp, datasource.CredentialId); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(typeStrProp, datasource.TypeStr); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(rdatabasenameProp, datasource.RDatabaseName); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(shardMapNameProp, datasource.ShardMapName); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(connectionOptionsProp, datasource.ConnectionOptions); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(pushdownProp, datasource.Pushdown == "ON"); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceExternalDatasourceUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "externaldatasource", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	database := data.Get(databaseProp).(string)
	datasource := model.ExternalDatasource{
		DataSourceName:    data.Get(datasourcenameProp).(string),
		Location:          data.Get(locationProp).(string),
		CredentialName:    data.Get(credentialNameProp).(string),
		RDatabaseName:     data.Get(rdatabasenameProp).(string),
		ConnectionOptions: data.Get(connectionOptionsProp).(string),
	}
	// PUSHDOWN is only set when it changes, as Azure SQL Database does not support it
	if data.HasChange(pushdownProp) {
		datasource.Pushdown = "OFF"
		if data.Get(pushdownProp).(bool) {
			datasource.Pushdown = "ON"
		}
	}

	// Store old values for all properties that might change
	oldValues := make(map[string]interface{})
	for _, prop := range []string{locationProp, credentialNameProp, rdatabasenameProp, connectionOptionsProp, pushdownProp} {
		if data.HasChange(prop) {
			oldValue, _ := data.GetChange(prop)
			oldValues[prop] = oldValue
		}
	}

	connector, err := getExternalDatasourceConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.UpdateExternalDatasource(ctx, database, datasource, data.HasChange(connectionOptionsProp)); err != nil {
		// If update fails, revert all changed values in the state
		for prop, oldValue := range oldValues {
			if err := data.Set(prop, oldValue); err != nil {
				logger.Error().Err(err).Msgf("Failed to revert %s state after update error", prop)
			}
		}
		return diag.FromErr(errors.Wrapf(err, "unable to update external data source [%s] on database [%s]", datasource.DataSourceName, database))
	}

	logger.Info().Msgf("updated external data source [%s] on database [%s]", datasource.DataSourceName, database)

	return resourceExternalDatasourceRead(ctx, data, meta)
}

func resourceExternalDatasourceDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "externaldatasource", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	database := data.Get(databaseProp).(string)
	datasourcename := data.Get(datasourcenameProp).(string)

	connector, err := getExternalDatasourceConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.DeleteExternalDatasource(ctx, database, datasourcename); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to delete external data source [%s] on database [%s]", datasourcename, database))
	}

	data.SetId("")

	logger.Info().Msgf("deleted external data source [%s] on database [%s]", datasourcename, database)

	return nil
}

func resourceExternalDatasourceImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "externaldatasource", "import")
	// The query string of the import ID can hold credentials
	logger.Debug().Msgf("Import %s", strings.SplitN(data.Id(), "?", 2)[0])

	server, u, err := serverFromId(data.Id())
	if err != nil {
		return nil, err
	}
	if err = data.Set(serverProp, server); err != nil {
		return nil, err
	}

	// Path: /<database>/externaldatasource/<data_source_name>
	parts := strings.Split(u.Path, "/")
	if len(parts) != 4 || parts[1] == "" || parts[2] != "externaldatasource" || parts[3] == "" {
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/databasename/externaldatasource/datasourcename', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}
	if err = data.Set(databaseProp, parts[1]); err != nil {
		return nil, err
	}
	if err = data.Set(datasourcenameProp, parts[3]); err != nil {
		return nil, err
	}

	data.SetId(getExternalDatasourceID(data))

	database := data.Get(databaseProp).(string)
	datasourcename := data.Get(datasourcenameProp).(string)

	connector, err := getExternalDatasourceConnector(meta, data)
	if err != nil {
		return nil, err
	}

	datasource, err := connector.GetExternalDatasource(ctx, database, datasourcename)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to import external data source [%s] on database [%s]", datasourcename, database)
	}
	if datasource == nil {
		return nil, errors.Errorf("no external data source [%s] found on database [%s] for import", datasourcename, database)
	}

	return []*schema.ResourceData{data}, nil
}

func getExternalDatasourceConnector(meta interface{}, data *schema.ResourceData) (ExternalDatasourceConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(ExternalDatasourceConnector), nil
}
