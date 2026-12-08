package mssql

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/pkg/errors"
)

func dataSourceDatabaseOptions() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceDatabaseOptionsRead,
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
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
			recoveryModelProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			compatibilityLevelProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			allowSnapshotIsolationProp: {
				Type:     schema.TypeBool,
				Computed: true,
			},
			autoCloseProp: {
				Type:     schema.TypeBool,
				Computed: true,
			},
			autoShrinkProp: {
				Type:     schema.TypeBool,
				Computed: true,
			},
			autoCreateStatisticsProp: {
				Type:     schema.TypeBool,
				Computed: true,
			},
			autoUpdateStatisticsProp: {
				Type:     schema.TypeBool,
				Computed: true,
			},
			autoUpdateStatisticsAsyncProp: {
				Type:     schema.TypeBool,
				Computed: true,
			},
			pageVerifyProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			targetRecoveryTimeProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			delayedDurabilityProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			parameterizationProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			trustworthyProp: {
				Type:     schema.TypeBool,
				Computed: true,
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Read: defaultTimeout,
		},
	}
}

func dataSourceDatabaseOptionsRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databaseoptions", "read")
	logger.Debug().Msgf("Read %s", getDatabaseOptionsID(data))

	database := data.Get(databaseProp).(string)

	connector, err := getDatabaseOptionsConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	options, err := connector.GetDatabaseOptions(ctx, database)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read the options of database [%s]", database))
	}

	if options == nil {
		return diag.Errorf("database [%s] does not exist", database)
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

	data.SetId(getDatabaseOptionsID(data))

	logger.Info().Msgf("read the options of database [%s]", database)

	return nil
}
