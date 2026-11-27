package sql

import (
	"context"
	"database/sql"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

// GetDatabasePermissions returns the database-level permissions granted to a user, or nil when the user does not exist
func (c *Connector) GetDatabasePermissions(ctx context.Context, database string, username string) (*model.DatabasePermissions, error) {
	cmd := `SELECT pr.principal_id, pe.permission_name
			FROM [sys].[database_principals] AS pr
			LEFT JOIN [sys].[database_permissions] AS pe
				ON pe.grantee_principal_id = pr.principal_id
				AND pe.class = 0
				AND pe.[state] IN ('G', 'W')
			WHERE pr.name = @username`
	var found bool
	permsModel := model.DatabasePermissions{
		UserName:     username,
		DatabaseName: database,
		Permissions:  make([]string, 0),
	}
	err := c.
		setDatabase(&database).
		QueryContext(ctx, cmd,
			func(r *sql.Rows) error {
				for r.Next() {
					found = true
					var permission sql.NullString
					if err := r.Scan(&permsModel.PrincipalID, &permission); err != nil {
						return err
					}
					// A user without permissions returns one row with a NULL permission
					if !permission.Valid || permission.String == "CONNECT" {
						continue
					}
					permsModel.Permissions = append(permsModel.Permissions, permission.String)
				}
				return nil
			},
			sql.Named("username", username),
		)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	return &permsModel, nil
}

func (c *Connector) CreateDatabasePermissions(ctx context.Context, permissions *model.DatabasePermissions) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE perm_cur CURSOR FOR SELECT value FROM String_Split(@permissions, ',')
			DECLARE @permission_name nvarchar(max)
			OPEN perm_cur
			FETCH NEXT FROM perm_cur INTO @permission_name
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @stmt = 'GRANT ' + @permission_name + ' TO ' + QuoteName(@username)
					EXEC (@stmt)
					FETCH NEXT FROM perm_cur INTO @permission_name
				END
			CLOSE perm_cur
			DEALLOCATE perm_cur
			`
	return c.
		setDatabase(&permissions.DatabaseName).
		ExecContext(ctx, cmd,
			sql.Named("username", permissions.UserName),
			sql.Named("permissions", strings.Join(permissions.Permissions, ",")),
		)
}

func (c *Connector) UpdateDatabasePermissions(ctx context.Context, database string, username string, permissions []string, changeType string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE @applies nvarchar(10)
			IF @changeType = 'GRANT' SET @applies = 'TO'
			IF @changeType = 'REVOKE' SET @applies = 'FROM'
			DECLARE perm_cur CURSOR FOR SELECT value FROM String_Split(@permissions, ',')
			DECLARE @permission_name nvarchar(max)
			OPEN perm_cur
			FETCH NEXT FROM perm_cur INTO @permission_name
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @stmt = @changeType + ' ' + @permission_name + ' ' + @applies + ' ' + QuoteName(@username) + CASE WHEN @changeType = 'REVOKE' THEN ' CASCADE' ELSE '' END
					EXEC (@stmt)
					FETCH NEXT FROM perm_cur INTO @permission_name
				END
			CLOSE perm_cur
			DEALLOCATE perm_cur
			`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("username", username),
			sql.Named("permissions", strings.Join(permissions, ",")),
			sql.Named("changeType", changeType),
		)
}

func (c *Connector) DeleteDatabasePermissions(ctx context.Context, permissions *model.DatabasePermissions) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE perm_cur CURSOR FOR SELECT value FROM String_Split(@permissions, ',')
			DECLARE @permission_name nvarchar(max)
			OPEN perm_cur
			FETCH NEXT FROM perm_cur INTO @permission_name
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @stmt = 'REVOKE ' + @permission_name + ' FROM ' + QuoteName(@username) + ' CASCADE'
					EXEC (@stmt)
					FETCH NEXT FROM perm_cur INTO @permission_name
				END
			CLOSE perm_cur
			DEALLOCATE perm_cur
			`
	return c.
		setDatabase(&permissions.DatabaseName).
		ExecContext(ctx, cmd,
			sql.Named("username", permissions.UserName),
			sql.Named("permissions", strings.Join(permissions.Permissions, ",")),
		)
}
