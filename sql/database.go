package sql

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

func (c *Connector) GetDatabase(ctx context.Context, databaseName string) (*model.Database, error) {
	cmd := `SELECT database_id, name, collation_name, compatibility_level
			FROM [sys].[databases]
			WHERE [name] = @databaseName`
	var db model.Database
	err := c.QueryRowContext(ctx, cmd,
		func(r *sql.Row) error {
			return r.Scan(&db.DatabaseID, &db.DatabaseName, &db.Collation, &db.CompatibilityLevel)
		},
		sql.Named("databaseName", databaseName),
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Data files of the PRIMARY filegroup and log files, in the order they were added. Sizes are in 8 KB pages:
	// an unlimited log file reports a max_size of 2 TB
	cmd = `SELECT type, name, physical_name, size / 128,
				CASE WHEN max_size = -1 OR (type = 1 AND max_size = 268435456) THEN -1 ELSE max_size / 128 END,
				CASE WHEN is_percent_growth = 1 THEN -1 ELSE growth / 128 END
			FROM [sys].[master_files]
			WHERE database_id = @databaseId
				AND (type = 1 OR (type = 0 AND data_space_id = 1))
			ORDER BY file_id`
	err = c.QueryContext(ctx, cmd,
		func(r *sql.Rows) error {
			for r.Next() {
				var fileType, sizeMB, maxSizeMB, fileGrowthMB int
				var file model.DatabaseFile
				if err := r.Scan(&fileType, &file.Name, &file.Filename, &sizeMB, &maxSizeMB, &fileGrowthMB); err != nil {
					return err
				}
				file.SizeMB, file.MaxSizeMB, file.FileGrowthMB = &sizeMB, &maxSizeMB, &fileGrowthMB
				if fileType == 1 {
					db.LogFiles = append(db.LogFiles, file)
				} else {
					db.PrimaryFiles = append(db.PrimaryFiles, file)
				}
			}
			return nil
		},
		sql.Named("databaseId", db.DatabaseID),
	)
	if err != nil {
		return nil, err
	}
	return &db, nil
}

func (c *Connector) CreateDatabase(ctx context.Context, databaseName string, collation string, primaryFiles []model.DatabaseFile, logFiles []model.DatabaseFile) error {
	primaryJson, err := json.Marshal(primaryFiles)
	if err != nil {
		return err
	}
	logJson, err := json.Marshal(logFiles)
	if err != nil {
		return err
	}
	cmd := `DECLARE @sql nvarchar(max) = 'CREATE DATABASE ' + QuoteName(@databaseName)
			DECLARE @kind int, @lastKind int = -1, @name nvarchar(128), @filename nvarchar(260), @sizeMb int, @maxSizeMb int, @fileGrowthMb int
			DECLARE file_cur CURSOR LOCAL FOR
				SELECT f.kind, JSON_VALUE(f.value, '$.name'), JSON_VALUE(f.value, '$.filename'),
					JSON_VALUE(f.value, '$.size_mb'), JSON_VALUE(f.value, '$.max_size_mb'), JSON_VALUE(f.value, '$.file_growth_mb')
				FROM (SELECT 0 AS kind, [key], value FROM OPENJSON(@primaryFiles)
					UNION ALL
					SELECT 1 AS kind, [key], value FROM OPENJSON(@logFiles)) f
				ORDER BY f.kind, CAST(f.[key] AS int)
			OPEN file_cur
			FETCH NEXT FROM file_cur INTO @kind, @name, @filename, @sizeMb, @maxSizeMb, @fileGrowthMb
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @sql = @sql + CASE
						WHEN @kind = @lastKind THEN ', '
						WHEN @kind = 0 THEN ' ON PRIMARY '
						ELSE ' LOG ON '
					END + '(NAME = ' + QuoteName(@name) + ', FILENAME = ''' + REPLACE(@filename, '''', '''''') + '''' +
						ISNULL(', SIZE = ' + CAST(@sizeMb AS nvarchar(10)) + 'MB', '') +
						ISNULL(', MAXSIZE = ' + CASE WHEN @maxSizeMb = -1 THEN 'UNLIMITED' ELSE CAST(@maxSizeMb AS nvarchar(10)) + 'MB' END, '') +
						ISNULL(', FILEGROWTH = ' + CAST(@fileGrowthMb AS nvarchar(10)) + 'MB', '') + ')'
					SET @lastKind = @kind
					FETCH NEXT FROM file_cur INTO @kind, @name, @filename, @sizeMb, @maxSizeMb, @fileGrowthMb
				END
			CLOSE file_cur
			DEALLOCATE file_cur
			IF @collation != ''
				BEGIN
					SET @sql = @sql + ' COLLATE ' + @collation
				END
			EXEC (@sql)`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("databaseName", databaseName),
			sql.Named("collation", collation),
			sql.Named("primaryFiles", string(primaryJson)),
			sql.Named("logFiles", string(logJson)),
		)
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

func (c *Connector) RemoveDatabaseFile(ctx context.Context, databaseName string, fileName string) error {
	cmd := `DECLARE @sql nvarchar(max)
			SET @sql = 'ALTER DATABASE ' + QuoteName(@databaseName) + ' REMOVE FILE ' + QuoteName(@fileName)
			EXEC (@sql)`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("databaseName", databaseName),
			sql.Named("fileName", fileName),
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

func (c *Connector) UpdateDatabase(ctx context.Context, databaseName string, newdatabaseName string, collation string) error {
	cmd := `DECLARE @sql nvarchar(max)
			SET @sql = 'ALTER DATABASE ' + QuoteName(@databaseName) + ' '
			IF @newdatabaseName != ''
				BEGIN
					SET @sql = @sql + ' MODIFY NAME = ' + QuoteName(@newdatabaseName)
				END
			IF @collation != ''
				BEGIN
					SET @sql = @sql + ' COLLATE ' + @collation
				END
			EXEC (@sql)`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("databaseName", databaseName),
			sql.Named("newdatabaseName", newdatabaseName),
			sql.Named("collation", collation),
		)
}

func (c *Connector) DeleteDatabase(ctx context.Context, databaseName string) error {
	cmd := `DECLARE @sql nvarchar(max)
			SET @sql = 'IF EXISTS (SELECT 1 FROM [sys].[databases] WHERE [name] = ' + QuoteName(@databaseName, '''') + ') ' +
						'ALTER DATABASE ' + QuoteName(@databaseName) + ' SET SINGLE_USER WITH ROLLBACK IMMEDIATE; ' +
						'DROP DATABASE ' + QuoteName(@databaseName)
			EXEC (@sql)`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("databaseName", databaseName),
		)
}
