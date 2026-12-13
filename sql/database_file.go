package sql

import (
	"context"
	"database/sql"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

func (c *Connector) GetDatabaseFile(ctx context.Context, databaseName string, fileName string) (*model.DatabaseFile, error) {
	// Sizes are in 8 KB pages: an unlimited log file reports a max_size of 2 TB
	cmd := `SELECT type, name, physical_name, size / 128,
				CASE WHEN max_size = -1 OR (type = 1 AND max_size = 268435456) THEN -1 ELSE max_size / 128 END,
				CASE WHEN is_percent_growth = 1 THEN -1 ELSE growth / 128 END
			FROM [sys].[master_files]
			WHERE database_id = DB_ID(@databaseName)
				AND name = @fileName`
	var fileType, sizeMB, maxSizeMB, fileGrowthMB int
	var file model.DatabaseFile
	err := c.QueryRowContext(ctx, cmd,
		func(r *sql.Row) error {
			return r.Scan(&fileType, &file.Name, &file.Filename, &sizeMB, &maxSizeMB, &fileGrowthMB)
		},
		sql.Named("databaseName", databaseName),
		sql.Named("fileName", fileName),
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	file.IsLog = fileType == 1
	file.SizeMB, file.MaxSizeMB, file.FileGrowthMB = &sizeMB, &maxSizeMB, &fileGrowthMB
	return &file, nil
}

func (c *Connector) AddDatabaseFile(ctx context.Context, databaseName string, file model.DatabaseFile, isLog bool) error {
	cmd := `DECLARE @sql nvarchar(max)
			SET @sql = 'ALTER DATABASE ' + QuoteName(@databaseName) +
						CASE WHEN @isLog = 1 THEN ' ADD LOG FILE ' ELSE ' ADD FILE ' END +
						'(NAME = ' + QuoteName(@logicalName) + ', FILENAME = ''' + REPLACE(@physicalName, '''', '''''') + '''' +
						ISNULL(', SIZE = ' + CAST(@sizeMb AS nvarchar(10)) + 'MB', '') +
						ISNULL(', MAXSIZE = ' + CASE WHEN @maxSizeMb = -1 THEN 'UNLIMITED' ELSE CAST(@maxSizeMb AS nvarchar(10)) + 'MB' END, '') +
						ISNULL(', FILEGROWTH = ' + CAST(@fileGrowthMb AS nvarchar(10)) + 'MB', '') + ')' +
						CASE WHEN @isLog = 1 THEN '' ELSE ' TO FILEGROUP [PRIMARY]' END
			EXEC (@sql)`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("databaseName", databaseName),
			sql.Named("logicalName", file.Name),
			sql.Named("physicalName", file.Filename),
			sql.Named("sizeMb", file.SizeMB),
			sql.Named("maxSizeMb", file.MaxSizeMB),
			sql.Named("fileGrowthMb", file.FileGrowthMB),
			sql.Named("isLog", isLog),
		)
}

func (c *Connector) RenameLogicalDatabaseFile(ctx context.Context, databaseName string, fileName string, newFileName string) error {
	cmd := `DECLARE @sql nvarchar(max)
			SET @sql = 'ALTER DATABASE ' + QuoteName(@databaseName) + ' MODIFY FILE (NAME = ' + QuoteName(@fileName) + ', NEWNAME = ' + QuoteName(@newFileName) + ')'
			EXEC (@sql)`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("databaseName", databaseName),
			sql.Named("fileName", fileName),
			sql.Named("newFileName", newFileName),
		)
}

// ModifyDatabaseFile changes the size, maximum size and growth of a file: a nil value is left unchanged
func (c *Connector) ModifyDatabaseFile(ctx context.Context, databaseName string, file model.DatabaseFile) error {
	cmd := `DECLARE @sql nvarchar(max)
			SET @sql = 'ALTER DATABASE ' + QuoteName(@databaseName) + ' MODIFY FILE (NAME = ' + QuoteName(@fileName) +
						ISNULL(', SIZE = ' + CAST(@sizeMb AS nvarchar(10)) + 'MB', '') +
						ISNULL(', MAXSIZE = ' + CASE WHEN @maxSizeMb = -1 THEN 'UNLIMITED' ELSE CAST(@maxSizeMb AS nvarchar(10)) + 'MB' END, '') +
						ISNULL(', FILEGROWTH = ' + CAST(@fileGrowthMb AS nvarchar(10)) + 'MB', '') + ')'
			EXEC (@sql)`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("databaseName", databaseName),
			sql.Named("fileName", file.Name),
			sql.Named("sizeMb", file.SizeMB),
			sql.Named("maxSizeMb", file.MaxSizeMB),
			sql.Named("fileGrowthMb", file.FileGrowthMB),
		)
}

// RemoveDatabaseFile removes a file, which must be empty. With emptyFile the data of the file is first moved to the
// other files of the same filegroup with DBCC SHRINKFILE EMPTYFILE.
func (c *Connector) RemoveDatabaseFile(ctx context.Context, databaseName string, fileName string, emptyFile bool) error {
	cmd := `DECLARE @sql nvarchar(max)
			IF @emptyFile = 1
				BEGIN
					SET @sql = 'DBCC SHRINKFILE (' + QuoteName(@fileName, '''') + ', EMPTYFILE) WITH NO_INFOMSGS'
					EXEC (@sql)
				END
			SET @sql = 'ALTER DATABASE ' + QuoteName(@databaseName) + ' REMOVE FILE ' + QuoteName(@fileName)
			EXEC (@sql)`
	return c.
		setDatabase(&databaseName).
		ExecContext(ctx, cmd,
			sql.Named("databaseName", databaseName),
			sql.Named("fileName", fileName),
			sql.Named("emptyFile", emptyFile),
		)
}
