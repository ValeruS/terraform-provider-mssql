package sql

import (
	"context"
	"database/sql"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

func (c *Connector) GetDatabaseOptions(ctx context.Context, database string) (*model.DatabaseOptions, error) {
	cmd := `SELECT recovery_model_desc, compatibility_level, CAST(IIF(snapshot_isolation_state IN (1, 3), 1, 0) AS bit), is_auto_close_on, is_auto_shrink_on, is_auto_create_stats_on, is_auto_update_stats_on, is_auto_update_stats_async_on, page_verify_option_desc, target_recovery_time_in_seconds, delayed_durability_desc, IIF(is_parameterization_forced = 1, 'FORCED', 'SIMPLE'), is_trustworthy_on
			FROM [sys].[databases]
			WHERE [name] = @database`
	var options model.DatabaseOptions
	err := c.
		setDatabase(&database).
		QueryRowContext(ctx, cmd,
			func(r *sql.Row) error {
				return r.Scan(&options.RecoveryModel, &options.CompatibilityLevel, &options.AllowSnapshotIsolation, &options.AutoClose, &options.AutoShrink, &options.AutoCreateStatistics, &options.AutoUpdateStatistics, &options.AutoUpdateStatisticsAsync, &options.PageVerify, &options.TargetRecoveryTime, &options.DelayedDurability, &options.Parameterization, &options.Trustworthy)
			},
			sql.Named("database", database),
		)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &options, nil
}

// CreateDatabaseOptions sets the options of the database to the given values.
func (c *Connector) CreateDatabaseOptions(ctx context.Context, database string, options model.DatabaseOptions) error {
	return c.UpdateDatabaseOptions(ctx, database, options)
}

// DeleteDatabaseOptions sets the options of the database back to the given original values.
func (c *Connector) DeleteDatabaseOptions(ctx context.Context, database string, options model.DatabaseOptions) error {
	return c.UpdateDatabaseOptions(ctx, database, options)
}

// UpdateDatabaseOptions sets the options of the database to the given values. Only the options whose
// current value differs are altered, so an option that is already at its value is never sent.
func (c *Connector) UpdateDatabaseOptions(ctx context.Context, database string, options model.DatabaseOptions) error {
	cmd := `DECLARE @alter nvarchar(max) = 'ALTER DATABASE ' + QuoteName(@database) + ' SET '
			DECLARE @sql nvarchar(max)
			SELECT @sql =
				IIF(recovery_model_desc <> @recoveryModel, @alter + 'RECOVERY ' + @recoveryModel + '; ', '') +
				IIF(compatibility_level <> @compatibilityLevel, @alter + 'COMPATIBILITY_LEVEL = ' + CAST(@compatibilityLevel AS nvarchar(10)) + '; ', '') +
				IIF(IIF(snapshot_isolation_state IN (1, 3), 1, 0) <> @allowSnapshotIsolation, @alter + 'ALLOW_SNAPSHOT_ISOLATION ' + IIF(@allowSnapshotIsolation = 1, 'ON', 'OFF') + '; ', '') +
				IIF(is_auto_close_on <> @autoClose, @alter + 'AUTO_CLOSE ' + IIF(@autoClose = 1, 'ON', 'OFF') + '; ', '') +
				IIF(is_auto_shrink_on <> @autoShrink, @alter + 'AUTO_SHRINK ' + IIF(@autoShrink = 1, 'ON', 'OFF') + '; ', '') +
				IIF(is_auto_create_stats_on <> @autoCreateStatistics, @alter + 'AUTO_CREATE_STATISTICS ' + IIF(@autoCreateStatistics = 1, 'ON', 'OFF') + '; ', '') +
				IIF(is_auto_update_stats_on <> @autoUpdateStatistics, @alter + 'AUTO_UPDATE_STATISTICS ' + IIF(@autoUpdateStatistics = 1, 'ON', 'OFF') + '; ', '') +
				IIF(is_auto_update_stats_async_on <> @autoUpdateStatisticsAsync, @alter + 'AUTO_UPDATE_STATISTICS_ASYNC ' + IIF(@autoUpdateStatisticsAsync = 1, 'ON', 'OFF') + '; ', '') +
				IIF(page_verify_option_desc <> @pageVerify, @alter + 'PAGE_VERIFY ' + @pageVerify + '; ', '') +
				IIF(target_recovery_time_in_seconds <> @targetRecoveryTime, @alter + 'TARGET_RECOVERY_TIME = ' + CAST(@targetRecoveryTime AS nvarchar(10)) + ' SECONDS; ', '') +
				IIF(delayed_durability_desc <> @delayedDurability, @alter + 'DELAYED_DURABILITY = ' + @delayedDurability + '; ', '') +
				IIF(is_parameterization_forced <> IIF(@parameterization = 'FORCED', 1, 0), @alter + 'PARAMETERIZATION ' + @parameterization + '; ', '') +
				IIF(is_trustworthy_on <> @trustworthy, @alter + 'TRUSTWORTHY ' + IIF(@trustworthy = 1, 'ON', 'OFF') + '; ', '')
			FROM [sys].[databases]
			WHERE [name] = @database
			EXEC (@sql)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("database", database),
			sql.Named("recoveryModel", options.RecoveryModel),
			sql.Named("compatibilityLevel", options.CompatibilityLevel),
			sql.Named("allowSnapshotIsolation", options.AllowSnapshotIsolation),
			sql.Named("autoClose", options.AutoClose),
			sql.Named("autoShrink", options.AutoShrink),
			sql.Named("autoCreateStatistics", options.AutoCreateStatistics),
			sql.Named("autoUpdateStatistics", options.AutoUpdateStatistics),
			sql.Named("autoUpdateStatisticsAsync", options.AutoUpdateStatisticsAsync),
			sql.Named("pageVerify", options.PageVerify),
			sql.Named("targetRecoveryTime", options.TargetRecoveryTime),
			sql.Named("delayedDurability", options.DelayedDurability),
			sql.Named("parameterization", options.Parameterization),
			sql.Named("trustworthy", options.Trustworthy),
		)
}
