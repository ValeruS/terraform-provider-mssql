package mssql

import (
	"context"
	"strconv"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/pkg/errors"
)

func resourceDatabaseOptions() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceDatabaseOptionsCreate,
		ReadContext:   resourceDatabaseOptionsRead,
		UpdateContext: resourceDatabaseOptionsUpdate,
		DeleteContext: resourceDatabaseOptionsDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceDatabaseOptionsImport,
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
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			recoveryModelProp: {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"FULL", "BULK_LOGGED", "SIMPLE"}, false),
			},
			compatibilityLevelProp: {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			allowSnapshotIsolationProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			autoCloseProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			autoShrinkProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			autoCreateStatisticsProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			autoUpdateStatisticsProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			autoUpdateStatisticsAsyncProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			pageVerifyProp: {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"CHECKSUM", "TORN_PAGE_DETECTION", "NONE"}, false),
			},
			targetRecoveryTimeProp: {
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.IntAtLeast(0),
			},
			delayedDurabilityProp: {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"DISABLED", "ALLOWED", "FORCED"}, false),
			},
			parameterizationProp: {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"SIMPLE", "FORCED"}, false),
			},
			trustworthyProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			originalValuesProp: {
				Type:     schema.TypeMap,
				Computed: true,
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

type DatabaseOptionsConnector interface {
	CreateDatabaseOptions(ctx context.Context, database string, options model.DatabaseOptions) error
	GetDatabaseOptions(ctx context.Context, database string) (*model.DatabaseOptions, error)
	UpdateDatabaseOptions(ctx context.Context, database string, options model.DatabaseOptions) error
	DeleteDatabaseOptions(ctx context.Context, database string, options model.DatabaseOptions) error
	DatabaseExists(ctx context.Context, database string) (bool, error)
}

func resourceDatabaseOptionsCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databaseoptions", "create")
	logger.Debug().Msgf("Create %s", getDatabaseOptionsID(data))

	database := data.Get(databaseProp).(string)

	connector, err := getDatabaseOptionsConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	current, err := connector.GetDatabaseOptions(ctx, database)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read the options of database [%s]", database))
	}
	if current == nil {
		return diag.Errorf("database [%s] does not exist", database)
	}

	// The values the options have before the first change are kept in the state, and set back on delete
	if err = data.Set(originalValuesProp, map[string]string{
		recoveryModelProp:             current.RecoveryModel,
		compatibilityLevelProp:        strconv.Itoa(current.CompatibilityLevel),
		allowSnapshotIsolationProp:    strconv.FormatBool(current.AllowSnapshotIsolation),
		autoCloseProp:                 strconv.FormatBool(current.AutoClose),
		autoShrinkProp:                strconv.FormatBool(current.AutoShrink),
		autoCreateStatisticsProp:      strconv.FormatBool(current.AutoCreateStatistics),
		autoUpdateStatisticsProp:      strconv.FormatBool(current.AutoUpdateStatistics),
		autoUpdateStatisticsAsyncProp: strconv.FormatBool(current.AutoUpdateStatisticsAsync),
		pageVerifyProp:                current.PageVerify,
		targetRecoveryTimeProp:        strconv.Itoa(current.TargetRecoveryTime),
		delayedDurabilityProp:         current.DelayedDurability,
		parameterizationProp:          current.Parameterization,
		trustworthyProp:               strconv.FormatBool(current.Trustworthy),
	}); err != nil {
		return diag.FromErr(err)
	}

	// An option that is not in the configuration keeps the value it has on the database
	currentValues := map[string]interface{}{
		recoveryModelProp:             current.RecoveryModel,
		compatibilityLevelProp:        current.CompatibilityLevel,
		allowSnapshotIsolationProp:    current.AllowSnapshotIsolation,
		autoCloseProp:                 current.AutoClose,
		autoShrinkProp:                current.AutoShrink,
		autoCreateStatisticsProp:      current.AutoCreateStatistics,
		autoUpdateStatisticsProp:      current.AutoUpdateStatistics,
		autoUpdateStatisticsAsyncProp: current.AutoUpdateStatisticsAsync,
		pageVerifyProp:                current.PageVerify,
		targetRecoveryTimeProp:        current.TargetRecoveryTime,
		delayedDurabilityProp:         current.DelayedDurability,
		parameterizationProp:          current.Parameterization,
		trustworthyProp:               current.Trustworthy,
	}
	config := data.GetRawConfig()
	for prop, value := range currentValues {
		if config.GetAttr(prop).IsNull() {
			if err = data.Set(prop, value); err != nil {
				return diag.FromErr(err)
			}
		}
	}

	options := model.DatabaseOptions{
		RecoveryModel:             data.Get(recoveryModelProp).(string),
		CompatibilityLevel:        data.Get(compatibilityLevelProp).(int),
		AllowSnapshotIsolation:    data.Get(allowSnapshotIsolationProp).(bool),
		AutoClose:                 data.Get(autoCloseProp).(bool),
		AutoShrink:                data.Get(autoShrinkProp).(bool),
		AutoCreateStatistics:      data.Get(autoCreateStatisticsProp).(bool),
		AutoUpdateStatistics:      data.Get(autoUpdateStatisticsProp).(bool),
		AutoUpdateStatisticsAsync: data.Get(autoUpdateStatisticsAsyncProp).(bool),
		PageVerify:                data.Get(pageVerifyProp).(string),
		TargetRecoveryTime:        data.Get(targetRecoveryTimeProp).(int),
		DelayedDurability:         data.Get(delayedDurabilityProp).(string),
		Parameterization:          data.Get(parameterizationProp).(string),
		Trustworthy:               data.Get(trustworthyProp).(bool),
	}

	if err = connector.CreateDatabaseOptions(ctx, database, options); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to set the options of database [%s]", database))
	}

	data.SetId(getDatabaseOptionsID(data))

	logger.Info().Msgf("set the options of database [%s]", database)

	return resourceDatabaseOptionsRead(ctx, data, meta)
}

func resourceDatabaseOptionsRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databaseoptions", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	database := data.Get(databaseProp).(string)

	connector, err := getDatabaseOptionsConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	// Check if database exists
	exists, err := connector.DatabaseExists(ctx, database)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to check if database [%s] exists", database))
	}
	if !exists {
		logger.Info().Msgf("Database [%s] does not exist", database)
		data.SetId("")
		return nil
	}

	options, err := connector.GetDatabaseOptions(ctx, database)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read the options of database [%s]", database))
	}

	if options == nil {
		logger.Info().Msgf("Database [%s] does not exist", database)
		data.SetId("")
		return nil
	}

	if err = data.Set(recoveryModelProp, options.RecoveryModel); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(compatibilityLevelProp, options.CompatibilityLevel); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(allowSnapshotIsolationProp, options.AllowSnapshotIsolation); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(autoCloseProp, options.AutoClose); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(autoShrinkProp, options.AutoShrink); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(autoCreateStatisticsProp, options.AutoCreateStatistics); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(autoUpdateStatisticsProp, options.AutoUpdateStatistics); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(autoUpdateStatisticsAsyncProp, options.AutoUpdateStatisticsAsync); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(pageVerifyProp, options.PageVerify); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(targetRecoveryTimeProp, options.TargetRecoveryTime); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(delayedDurabilityProp, options.DelayedDurability); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(parameterizationProp, options.Parameterization); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(trustworthyProp, options.Trustworthy); err != nil {
		return diag.FromErr(err)
	}

	logger.Info().Msgf("read the options of database [%s]", database)

	return nil
}

func resourceDatabaseOptionsUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databaseoptions", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	database := data.Get(databaseProp).(string)

	options := model.DatabaseOptions{
		RecoveryModel:             data.Get(recoveryModelProp).(string),
		CompatibilityLevel:        data.Get(compatibilityLevelProp).(int),
		AllowSnapshotIsolation:    data.Get(allowSnapshotIsolationProp).(bool),
		AutoClose:                 data.Get(autoCloseProp).(bool),
		AutoShrink:                data.Get(autoShrinkProp).(bool),
		AutoCreateStatistics:      data.Get(autoCreateStatisticsProp).(bool),
		AutoUpdateStatistics:      data.Get(autoUpdateStatisticsProp).(bool),
		AutoUpdateStatisticsAsync: data.Get(autoUpdateStatisticsAsyncProp).(bool),
		PageVerify:                data.Get(pageVerifyProp).(string),
		TargetRecoveryTime:        data.Get(targetRecoveryTimeProp).(int),
		DelayedDurability:         data.Get(delayedDurabilityProp).(string),
		Parameterization:          data.Get(parameterizationProp).(string),
		Trustworthy:               data.Get(trustworthyProp).(bool),
	}

	// Store old values for all properties that might change
	oldValues := make(map[string]interface{})
	for _, prop := range []string{recoveryModelProp, compatibilityLevelProp, allowSnapshotIsolationProp, autoCloseProp, autoShrinkProp, autoCreateStatisticsProp, autoUpdateStatisticsProp, autoUpdateStatisticsAsyncProp, pageVerifyProp, targetRecoveryTimeProp, delayedDurabilityProp, parameterizationProp, trustworthyProp} {
		if data.HasChange(prop) {
			oldValue, _ := data.GetChange(prop)
			oldValues[prop] = oldValue
		}
	}

	connector, err := getDatabaseOptionsConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.UpdateDatabaseOptions(ctx, database, options); err != nil {
		// If update fails, revert all changed values in the state
		for prop, oldValue := range oldValues {
			if err := data.Set(prop, oldValue); err != nil {
				logger.Error().Err(err).Msgf("Failed to revert %s state after update error", prop)
			}
		}
		return diag.FromErr(errors.Wrapf(err, "unable to set the options of database [%s]", database))
	}

	logger.Info().Msgf("updated the options of database [%s]", database)

	return resourceDatabaseOptionsRead(ctx, data, meta)
}

func resourceDatabaseOptionsDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databaseoptions", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	database := data.Get(databaseProp).(string)

	// The options are set back to the values they had before the first change (or at import).
	// Only the options that differ from these values are altered.
	original := data.Get(originalValuesProp).(map[string]interface{})
	compatibilityLevel, err := strconv.Atoi(original[compatibilityLevelProp].(string))
	if err != nil {
		return diag.FromErr(err)
	}
	targetRecoveryTime, err := strconv.Atoi(original[targetRecoveryTimeProp].(string))
	if err != nil {
		return diag.FromErr(err)
	}
	options := model.DatabaseOptions{
		RecoveryModel:             original[recoveryModelProp].(string),
		CompatibilityLevel:        compatibilityLevel,
		AllowSnapshotIsolation:    original[allowSnapshotIsolationProp] == "true",
		AutoClose:                 original[autoCloseProp] == "true",
		AutoShrink:                original[autoShrinkProp] == "true",
		AutoCreateStatistics:      original[autoCreateStatisticsProp] == "true",
		AutoUpdateStatistics:      original[autoUpdateStatisticsProp] == "true",
		AutoUpdateStatisticsAsync: original[autoUpdateStatisticsAsyncProp] == "true",
		PageVerify:                original[pageVerifyProp].(string),
		TargetRecoveryTime:        targetRecoveryTime,
		DelayedDurability:         original[delayedDurabilityProp].(string),
		Parameterization:          original[parameterizationProp].(string),
		Trustworthy:               original[trustworthyProp] == "true",
	}

	connector, err := getDatabaseOptionsConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.DeleteDatabaseOptions(ctx, database, options); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to reset the options of database [%s]", database))
	}

	data.SetId("")

	logger.Info().Msgf("reset the options of database [%s]", database)

	return nil
}

func resourceDatabaseOptionsImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "databaseoptions", "import")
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
	if len(parts) != 3 || parts[1] == "" || parts[2] != "options" {
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/databasename/options', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}
	if err = data.Set(databaseProp, parts[1]); err != nil {
		return nil, err
	}

	data.SetId(getDatabaseOptionsID(data))

	database := data.Get(databaseProp).(string)

	connector, err := getDatabaseOptionsConnector(meta, data)
	if err != nil {
		return nil, err
	}

	current, err := connector.GetDatabaseOptions(ctx, database)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to read the options of database [%s]", database)
	}
	if current == nil {
		return nil, errors.Errorf("database [%s] does not exist", database)
	}

	// The values the options had before are unknown: the values at import are set back on delete
	if err = data.Set(originalValuesProp, map[string]string{
		recoveryModelProp:             current.RecoveryModel,
		compatibilityLevelProp:        strconv.Itoa(current.CompatibilityLevel),
		allowSnapshotIsolationProp:    strconv.FormatBool(current.AllowSnapshotIsolation),
		autoCloseProp:                 strconv.FormatBool(current.AutoClose),
		autoShrinkProp:                strconv.FormatBool(current.AutoShrink),
		autoCreateStatisticsProp:      strconv.FormatBool(current.AutoCreateStatistics),
		autoUpdateStatisticsProp:      strconv.FormatBool(current.AutoUpdateStatistics),
		autoUpdateStatisticsAsyncProp: strconv.FormatBool(current.AutoUpdateStatisticsAsync),
		pageVerifyProp:                current.PageVerify,
		targetRecoveryTimeProp:        strconv.Itoa(current.TargetRecoveryTime),
		delayedDurabilityProp:         current.DelayedDurability,
		parameterizationProp:          current.Parameterization,
		trustworthyProp:               strconv.FormatBool(current.Trustworthy),
	}); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{data}, nil
}

func getDatabaseOptionsConnector(meta interface{}, data *schema.ResourceData) (DatabaseOptionsConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(DatabaseOptionsConnector), nil
}
