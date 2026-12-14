package sql

import (
	"context"
	"database/sql"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

func (c *Connector) GetUser(ctx context.Context, database, username string) (*model.User, error) {
	// The login is matched by SID, as SQL Server maps users to logins: a SQL or Windows user has the SID of its login;
	// a user created from an Entra login on Azure SQL Database has the login's 16-byte SID followed by 0xAADE
	cmd := `SELECT p.principal_id, p.name, p.type, p.authentication_type_desc, COALESCE(p.default_schema_name, ''), COALESCE(p.default_language_name, ''), CONVERT(VARCHAR(85), p.sid, 1), COALESCE(l.name, ''),
				CASE WHEN DATALENGTH(p.sid) = 18 AND SUBSTRING(p.sid, 17, 2) = 0xAADE THEN SUBSTRING(p.sid, 1, 16) ELSE p.sid END,
				CAST(SERVERPROPERTY('EngineEdition') AS int),
				COALESCE((SELECT STRING_AGG(r.name, ',') FROM [sys].[database_role_members] AS drm
					JOIN [sys].[database_principals] AS r
						ON r.principal_id = drm.role_principal_id
					WHERE drm.member_principal_id = p.principal_id), '')
			FROM [sys].[database_principals] AS p
				LEFT JOIN [sys].[server_principals] AS l
					ON l.type <> 'R'
					AND p.authentication_type_desc IN ('INSTANCE', 'WINDOWS', 'EXTERNAL')
					AND l.sid = CASE WHEN DATALENGTH(p.sid) = 18 AND SUBSTRING(p.sid, 17, 2) = 0xAADE THEN SUBSTRING(p.sid, 1, 16) ELSE p.sid END
			WHERE p.name = @username`
	var (
		user          model.User
		loginSid      []byte
		engineEdition int
		roles         string
	)
	err := c.
		setDatabase(&database).
		QueryRowContext(ctx, cmd,
			func(r *sql.Row) error {
				return r.Scan(&user.PrincipalID, &user.Username, &user.TypeStr, &user.AuthType, &user.DefaultSchema, &user.DefaultLanguage, &user.SIDStr, &user.LoginName, &loginSid, &engineEdition, &roles)
			},
			sql.Named("username", username),
		)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	// Azure SQL Database keeps the logins in master only, out of sight of a user database,
	// and lists its SQL logins in sys.sql_logins only, not in sys.server_principals
	needsLogin := user.AuthType == "INSTANCE" || (user.AuthType == "EXTERNAL" && strings.HasSuffix(user.SIDStr, "AADE"))
	if user.LoginName == "" && needsLogin && engineEdition == 5 {
		cmd = `SELECT name FROM [sys].[server_principals] WHERE type <> 'R' AND sid = @sid
			UNION
			SELECT name FROM [sys].[sql_logins] WHERE sid = @sid`
		c.Database = "master"
		err = c.QueryRowContext(ctx, cmd,
			func(r *sql.Row) error {
				return r.Scan(&user.LoginName)
			},
			sql.Named("sid", loginSid),
		)
		// No login with this SID: the user is orphaned, its login was dropped
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}
	if roles == "" {
		user.Roles = make([]string, 0)
	} else {
		user.Roles = strings.Split(roles, ",")
	}
	return &user, nil
}

func (c *Connector) CreateUser(ctx context.Context, database string, user *model.User) error {
	// The source is a login, the Entra ID provider, or none for a user with a password or a SID;
	// DEFAULT_LANGUAGE applies only to users without a login in a contained database, and Azure SQL Database does not support it
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE @source nvarchar(max) = ''
			DECLARE @options nvarchar(max) = 'DEFAULT_SCHEMA = ' + QuoteName(@defaultSchema)
			IF @loginName != ''
				BEGIN
					SET @source = ' FOR LOGIN ' + QuoteName(@loginName)
				END
			ELSE IF @password != ''
				BEGIN
					SET @options = 'PASSWORD = ' + QuoteName(@password, '''') + ', ' + @options
				END
			ELSE IF @objectId != ''
				BEGIN
					SET @options = @options + ', SID = ' + CONVERT(varchar(64), CAST(CAST(@objectId AS UNIQUEIDENTIFIER) AS VARBINARY(16)), 1) + ', TYPE = ' + IIF(@typeStr = '', 'E', @typeStr)
				END
			ELSE
				BEGIN
					SET @source = ' FROM EXTERNAL PROVIDER'
				END
			IF @loginName = '' AND SERVERPROPERTY('EngineEdition') != 5
				AND (SELECT containment FROM [sys].[databases] WHERE name = DB_NAME()) = 1
				BEGIN
					SET @options = @options + ', DEFAULT_LANGUAGE = ' + Coalesce(QuoteName(NULLIF(@defaultLanguage, '')), 'NONE')
				END
			SET @stmt = 'CREATE USER ' + QuoteName(@username) + @source + ' WITH ' + @options
			EXEC (@stmt)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("username", user.Username),
			sql.Named("objectId", user.ObjectId),
			sql.Named("loginName", user.LoginName),
			sql.Named("password", user.Password),
			sql.Named("typeStr", user.TypeStr),
			sql.Named("defaultSchema", user.DefaultSchema),
			sql.Named("defaultLanguage", user.DefaultLanguage),
		)
}

func (c *Connector) UpdateUser(ctx context.Context, database string, user *model.User) error {
	cmd := `DECLARE @stmt nvarchar(max)
			SET @stmt = 'ALTER USER ' + QuoteName(@username) + ' '
			DECLARE @language nvarchar(max) = @defaultLanguage
			IF @language = '' SET @language = NULL
			SET @stmt = @stmt + 'WITH DEFAULT_SCHEMA = ' + QuoteName(@defaultSchema)
			IF @password != ''
				BEGIN
					SET @stmt = @stmt + ', PASSWORD = ' + QuoteName(@password, '''')
				END
			DECLARE @auth_type nvarchar(max) = (SELECT authentication_type_desc FROM [sys].[database_principals] WHERE name = @username)
			IF SERVERPROPERTY('EngineEdition') != 5 AND @auth_type != 'INSTANCE'
				AND (SELECT containment FROM [sys].[databases] WHERE name = DB_NAME()) = 1
				BEGIN
					SET @stmt = @stmt + ', DEFAULT_LANGUAGE = ' + Coalesce(QuoteName(@language), 'NONE')
				END

			EXEC (@stmt)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("database", database),
			sql.Named("username", user.Username),
			sql.Named("password", user.Password),
			sql.Named("defaultSchema", user.DefaultSchema),
			sql.Named("defaultLanguage", user.DefaultLanguage),
		)
}

func (c *Connector) UpdateUserRoles(ctx context.Context, database, username string, roles []string, changeType string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE role_cur CURSOR FOR SELECT value FROM String_Split(@roles, ',')
			DECLARE @role_name nvarchar(max)
			OPEN role_cur
			FETCH NEXT FROM role_cur INTO @role_name
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @stmt = 'ALTER ROLE ' + QuoteName(@role_name) + ' ' + @changeType + ' MEMBER ' + QuoteName(@username)
					EXEC (@stmt)
					FETCH NEXT FROM role_cur INTO @role_name
				END
			CLOSE role_cur
			DEALLOCATE role_cur
			`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("username", username),
			sql.Named("roles", strings.Join(roles, ",")),
			sql.Named("changeType", changeType),
		)
}

func (c *Connector) DeleteUser(ctx context.Context, database, username string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE @user_name NVARCHAR(max) = (SELECT USER_NAME())

			IF EXISTS (SELECT 1 FROM [sys].[database_principals] dp1 INNER JOIN [sys].[database_principals] dp2 ON dp1.principal_id = dp2.owning_principal_id AND dp1.name = @username)
				BEGIN
					DECLARE @role nvarchar(max)
					DECLARE role_cur CURSOR FOR SELECT dp2.name FROM [sys].[database_principals] dp1 INNER JOIN [sys].[database_principals] dp2 ON dp1.principal_id = dp2.owning_principal_id AND dp1.name = @username
					OPEN role_cur
					FETCH NEXT FROM role_cur INTO @role
					WHILE @@FETCH_STATUS = 0
						BEGIN
							DECLARE @rolesql nvarchar(max)
							SET @rolesql = 'ALTER AUTHORIZATION ON ROLE::' + QuoteName(@role) + ' TO ' + QuoteName(@user_name)
							EXEC (@rolesql)
							FETCH NEXT FROM role_cur INTO @role
						END
					CLOSE role_cur
					DEALLOCATE role_cur
				END

			IF EXISTS (SELECT 1 FROM [sys].[schemas] dp1 INNER JOIN [sys].[database_principals] dp2 ON dp1.principal_id = dp2.principal_id AND dp2.name = @username)
				BEGIN
					DECLARE @schema nvarchar(max)
					DECLARE schema_cur CURSOR FOR SELECT dp1.name FROM [sys].[schemas] dp1 INNER JOIN [sys].[database_principals] dp2 ON dp1.principal_id = dp2.principal_id AND dp2.name = @username
					OPEN schema_cur
					FETCH NEXT FROM schema_cur INTO @schema
					WHILE @@FETCH_STATUS = 0
						BEGIN
							DECLARE @schemasql nvarchar(max)
							SET @schemasql = 'ALTER AUTHORIZATION ON SCHEMA::' + QuoteName(@schema) + ' TO ' + QuoteName(@user_name)
							EXEC (@schemasql)
							FETCH NEXT FROM schema_cur INTO @schema
						END
					CLOSE schema_cur
					DEALLOCATE schema_cur
				END

			SET @stmt = 'IF EXISTS (SELECT 1 FROM ' + QuoteName(@database) + '.[sys].[database_principals] WHERE [name] = ' + QuoteName(@username, '''') + ') ' +
						'DROP USER ' + QuoteName(@username)
			EXEC (@stmt)`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("database", database),
			sql.Named("username", username),
		)
}
