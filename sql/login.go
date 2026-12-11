package sql

import (
	"context"
	"database/sql"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

// CheckLoginPassword reports whether the password is the password of the SQL login.
func (c *Connector) CheckLoginPassword(ctx context.Context, name, password string) (bool, error) {
	var match int
	err := c.QueryRowContext(ctx,
		"SELECT PWDCOMPARE(@password, password_hash) FROM [master].[sys].[sql_logins] WHERE [name] = @name",
		func(r *sql.Row) error {
			return r.Scan(&match)
		},
		sql.Named("name", name),
		sql.Named("password", password),
	)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return match == 1, err
}

func (c *Connector) GetLogin(ctx context.Context, name string) (*model.Login, error) {
	var login model.Login
	// CHECK_POLICY and CHECK_EXPIRATION cannot be set on Azure SQL Database: their defaults are reported there
	cmd := `SELECT principal_id, name, CONVERT(VARCHAR(85), [sid], 1), default_database_name, default_language_name,
				IIF(SERVERPROPERTY('EngineEdition') = 5, CAST(1 AS bit), is_policy_checked),
				IIF(SERVERPROPERTY('EngineEdition') = 5, CAST(0 AS bit), is_expiration_checked)
			FROM [master].[sys].[sql_logins]
			WHERE [name] = @name`
	err := c.QueryRowContext(ctx, cmd,
		func(r *sql.Row) error {
			return r.Scan(&login.PrincipalID, &login.LoginName, &login.SIDStr, &login.DefaultDatabase, &login.DefaultLanguage, &login.CheckPolicy, &login.CheckExpiration)
		},
		sql.Named("name", name),
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &login, nil
}

func (c *Connector) CreateLogin(ctx context.Context, name, password, sid, defaultDatabase, defaultLanguage string, checkPolicy, checkExpiration bool) error {
	cmd := `DECLARE @sql nvarchar(max)
			SET @sql = 'CREATE LOGIN ' + QuoteName(@name) + ' ' +
						'WITH PASSWORD = ' + QuoteName(@password, '''')
			IF NOT @sid = ''
				BEGIN
					SET @sql = @sql + ', SID = ' + CONVERT(VARCHAR(172), CONVERT(VARBINARY(85), @sid, 1), 1)
				END
			IF SERVERPROPERTY('EngineEdition') != 5
				BEGIN
					IF @defaultDatabase = '' SET @defaultDatabase = 'master'
					IF NOT @defaultDatabase = 'master'
						BEGIN
							SET @sql = @sql + ', DEFAULT_DATABASE = ' + QuoteName(@defaultDatabase)
						END
					DECLARE @serverLanguage nvarchar(max) = (SELECT lang.name FROM [sys].[configurations] c INNER JOIN [sys].[syslanguages] lang ON c.[value] = lang.langid WHERE c.name = 'default language')
					IF NOT @defaultLanguage IN ('', @serverLanguage)
						BEGIN
							SET @sql = @sql + ', DEFAULT_LANGUAGE = ' + QuoteName(@defaultLanguage)
						END
					IF @checkPolicy = 0
						BEGIN
							SET @sql = @sql + ', CHECK_POLICY = OFF'
						END
					IF @checkExpiration = 1
						BEGIN
							SET @sql = @sql + ', CHECK_EXPIRATION = ON'
						END
				END
			EXEC (@sql)`
	database := "master"
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("name", name),
			sql.Named("password", password),
			sql.Named("sid", sid),
			sql.Named("defaultDatabase", defaultDatabase),
			sql.Named("defaultLanguage", defaultLanguage),
			sql.Named("checkPolicy", checkPolicy),
			sql.Named("checkExpiration", checkExpiration),
		)
}

func (c *Connector) UpdateLogin(ctx context.Context, oldName, name, password, defaultDatabase, defaultLanguage string, checkPolicy, checkExpiration bool) error {
	// All changes are made in one ALTER LOGIN, on the login's current name. The
	// password is only changed when one is given; an empty password keeps the
	// existing one. Nothing is executed when no option has changed.
	cmd := `DECLARE @options nvarchar(max) = ''
			IF @name != @oldName
				BEGIN
					SET @options = 'NAME = ' + QuoteName(@name)
				END
			IF @password != ''
				BEGIN
					SET @options = @options + IIF(@options = '', '', ', ') + 'PASSWORD = ' + QuoteName(@password, '''')
				END
			IF SERVERPROPERTY('EngineEdition') != 5
				BEGIN
					IF @defaultDatabase = '' SET @defaultDatabase = 'master'
					IF NOT @defaultDatabase IN (SELECT default_database_name FROM [master].[sys].[sql_logins] WHERE [name] = @oldName)
						BEGIN
							SET @options = @options + IIF(@options = '', '', ', ') + 'DEFAULT_DATABASE = ' + QuoteName(@defaultDatabase)
						END
					DECLARE @language nvarchar(max) = @defaultLanguage
					IF @language = '' SET @language = (SELECT lang.name FROM [sys].[configurations] c INNER JOIN [sys].[syslanguages] lang ON c.[value] = lang.langid WHERE c.name = 'default language')
					IF @language != (SELECT default_language_name FROM [master].[sys].[sql_logins] WHERE [name] = @oldName)
						BEGIN
							SET @options = @options + IIF(@options = '', '', ', ') + 'DEFAULT_LANGUAGE = ' + QuoteName(@language)
						END
					-- CHECK_EXPIRATION = ON needs CHECK_POLICY = ON: the policy is turned on before the expiration, and off after it
					IF @checkPolicy = 1 AND @checkPolicy != (SELECT is_policy_checked FROM [master].[sys].[sql_logins] WHERE [name] = @oldName)
						BEGIN
							SET @options = @options + IIF(@options = '', '', ', ') + 'CHECK_POLICY = ON'
						END
					IF @checkExpiration != (SELECT is_expiration_checked FROM [master].[sys].[sql_logins] WHERE [name] = @oldName)
						BEGIN
							SET @options = @options + IIF(@options = '', '', ', ') + 'CHECK_EXPIRATION = ' + IIF(@checkExpiration = 1, 'ON', 'OFF')
						END
					IF @checkPolicy = 0 AND @checkPolicy != (SELECT is_policy_checked FROM [master].[sys].[sql_logins] WHERE [name] = @oldName)
						BEGIN
							SET @options = @options + IIF(@options = '', '', ', ') + 'CHECK_POLICY = OFF'
						END
				END
			IF @options != ''
				BEGIN
					DECLARE @sql nvarchar(max) = 'ALTER LOGIN ' + QuoteName(@oldName) + ' WITH ' + @options
					EXEC (@sql)
				END`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("oldName", oldName),
			sql.Named("name", name),
			sql.Named("password", password),
			sql.Named("defaultDatabase", defaultDatabase),
			sql.Named("defaultLanguage", defaultLanguage),
			sql.Named("checkPolicy", checkPolicy),
			sql.Named("checkExpiration", checkExpiration),
		)
}

func (c *Connector) DeleteLogin(ctx context.Context, name string) error {
	if err := c.killSessionsForLogin(ctx, name); err != nil {
		return err
	}
	cmd := `DECLARE @sql nvarchar(max)
			SET @sql = 'IF EXISTS (SELECT 1 FROM [master].[sys].[sql_logins] WHERE [name] = ' + QuoteName(@name, '''') + ') ' +
						'DROP LOGIN ' + QuoteName(@name)
			EXEC (@sql)`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("name", name),
		)
}

func (c *Connector) killSessionsForLogin(ctx context.Context, name string) error {
	cmd := `-- adapted from https://stackoverflow.com/a/5178097/38055
			DECLARE sessionsToKill CURSOR FAST_FORWARD FOR
				SELECT session_id
				FROM sys.dm_exec_sessions
				WHERE login_name = @name
			OPEN sessionsToKill
			DECLARE @sessionId INT
			DECLARE @statement NVARCHAR(200)
			FETCH NEXT FROM sessionsToKill INTO @sessionId
			WHILE @@FETCH_STATUS = 0
			BEGIN
				PRINT 'Killing session ' + CAST(@sessionId AS NVARCHAR(20)) + ' for login ' + @name
				SET @statement = 'KILL ' + CAST(@sessionId AS NVARCHAR(20))
				EXEC sp_executesql @statement
				FETCH NEXT FROM sessionsToKill INTO @sessionId
			END
			CLOSE sessionsToKill
			DEALLOCATE sessionsToKill`
	return c.ExecContext(ctx, cmd, sql.Named("name", name))
}
