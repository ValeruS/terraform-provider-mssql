package sql

import (
	"context"
	"database/sql"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

func (c *Connector) GetExternalDatasource(ctx context.Context, database, datasourcename string) (*model.ExternalDatasource, error) {
	cmd := `SELECT eds.name, eds.data_source_id, eds.location, IIF(eds.type_desc = 'NONE', '', eds.type_desc), ISNULL(dsc.name, ''), eds.credential_id, ISNULL(eds.database_name, ''), ISNULL(eds.shard_map_name, ''), ISNULL(eds.connection_options, ''), ISNULL(eds.pushdown, '')
			FROM [sys].[external_data_sources] eds
			LEFT JOIN [sys].[database_scoped_credentials] dsc
				ON dsc.credential_id = eds.credential_id
			WHERE eds.name = @datasourcename`
	var extds model.ExternalDatasource
	err := c.
		setDatabase(&database).
		QueryRowContext(ctx, cmd,
			func(r *sql.Row) error {
				return r.Scan(&extds.DataSourceName, &extds.DataSourceId, &extds.Location, &extds.TypeStr, &extds.CredentialName, &extds.CredentialId, &extds.RDatabaseName, &extds.ShardMapName, &extds.ConnectionOptions, &extds.Pushdown)
			},
			sql.Named("datasourcename", datasourcename),
		)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &extds, nil
}

// CreateExternalDatasource creates the external data source. The optional settings that are empty are left out of the statement.
func (c *Connector) CreateExternalDatasource(ctx context.Context, database string, datasource model.ExternalDatasource) error {
	cmd := `DECLARE @stmt nvarchar(max)
			SET @stmt = 'CREATE EXTERNAL DATA SOURCE ' + QuoteName(@datasourcename) + ' WITH (LOCATION = ''' + REPLACE(@location, '''', '''''') + ''''
			IF @credentialname != ''
				SET @stmt = @stmt + ', CREDENTIAL = ' + QuoteName(@credentialname)
			IF @typestr != ''
				SET @stmt = @stmt + ', TYPE = ' + @typestr
			IF @rdatabasename != ''
				SET @stmt = @stmt + ', DATABASE_NAME = ' + QuoteName(@rdatabasename, '''')
			IF @shardmapname != ''
				SET @stmt = @stmt + ', SHARD_MAP_NAME = ' + QuoteName(@shardmapname, '''')
			IF @connectionoptions != ''
				SET @stmt = @stmt + ', CONNECTION_OPTIONS = ''' + REPLACE(@connectionoptions, '''', '''''') + ''''
			IF @pushdown != ''
				SET @stmt = @stmt + ', PUSHDOWN = ' + @pushdown
			SET @stmt = @stmt + ')'
			EXEC (@stmt)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("datasourcename", datasource.DataSourceName),
			sql.Named("location", datasource.Location),
			sql.Named("credentialname", datasource.CredentialName),
			sql.Named("typestr", datasource.TypeStr),
			sql.Named("rdatabasename", datasource.RDatabaseName),
			sql.Named("shardmapname", datasource.ShardMapName),
			sql.Named("connectionoptions", datasource.ConnectionOptions),
			sql.Named("pushdown", datasource.Pushdown),
		)
}

// UpdateExternalDatasource alters the external data source. CONNECTION_OPTIONS is set only when updateConnectionOptions is true, so that it can be cleared, and PUSHDOWN only when it is not empty.
func (c *Connector) UpdateExternalDatasource(ctx context.Context, database string, datasource model.ExternalDatasource, updateConnectionOptions bool) error {
	cmd := `DECLARE @stmt nvarchar(max)
			SET @stmt = 'ALTER EXTERNAL DATA SOURCE ' + QuoteName(@datasourcename) + ' SET LOCATION = ''' + REPLACE(@location, '''', '''''') + ''''
			IF @credentialname != ''
				SET @stmt = @stmt + ', CREDENTIAL = ' + QuoteName(@credentialname)
			IF @rdatabasename != ''
				SET @stmt = @stmt + ', DATABASE_NAME = ' + QuoteName(@rdatabasename, '''')
			IF @updateconnectionoptions = 1
				SET @stmt = @stmt + ', CONNECTION_OPTIONS = ''' + REPLACE(@connectionoptions, '''', '''''') + ''''
			IF @pushdown != ''
				SET @stmt = @stmt + ', PUSHDOWN = ' + @pushdown
			EXEC (@stmt)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("datasourcename", datasource.DataSourceName),
			sql.Named("location", datasource.Location),
			sql.Named("credentialname", datasource.CredentialName),
			sql.Named("rdatabasename", datasource.RDatabaseName),
			sql.Named("updateconnectionoptions", updateConnectionOptions),
			sql.Named("connectionoptions", datasource.ConnectionOptions),
			sql.Named("pushdown", datasource.Pushdown),
		)
}

func (c *Connector) DeleteExternalDatasource(ctx context.Context, database, datasourcename string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			SET @stmt = 'IF EXISTS (SELECT 1 FROM [sys].[external_data_sources] WHERE [name] = ' + QuoteName(@datasourcename, '''') + ') ' +
						'DROP EXTERNAL DATA SOURCE ' + QuoteName(@datasourcename)
			EXEC (@stmt)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("datasourcename", datasourcename),
		)
}
