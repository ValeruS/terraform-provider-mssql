package sql

import (
	"context"
	"database/sql"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

// GetServerPermission returns the server-level permissions granted to a server principal, or nil when the principal does not exist.
func (c *Connector) GetServerPermission(ctx context.Context, principalName string) (*model.ServerPermission, error) {
	cmd := `SELECT pr.principal_id, pe.permission_name
			FROM [sys].[server_principals] AS pr
			LEFT JOIN [sys].[server_permissions] AS pe
				ON pe.grantee_principal_id = pr.principal_id
				AND pe.class = 100
				AND pe.[state] IN ('G', 'W')
			WHERE pr.name = @principalName`
	found := false
	permsModel := model.ServerPermission{
		PrincipalName: principalName,
		Permissions:   make([]string, 0),
	}
	err := c.
		QueryContext(ctx, cmd,
			func(r *sql.Rows) error {
				for r.Next() {
					found = true
					var permission sql.NullString
					if err := r.Scan(&permsModel.PrincipalID, &permission); err != nil {
						return err
					}
					// A principal without permissions returns one row with a NULL permission
					if !permission.Valid || permission.String == "CONNECT SQL" {
						continue
					}
					permsModel.Permissions = append(permsModel.Permissions, permission.String)
				}
				return nil
			},
			sql.Named("principalName", principalName),
		)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	return &permsModel, nil
}

func (c *Connector) CreateServerPermission(ctx context.Context, permissions *model.ServerPermission) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE perm_cur CURSOR FOR SELECT value FROM String_Split(@permissions, ',')
			DECLARE @permission_name nvarchar(max)
			OPEN perm_cur
			FETCH NEXT FROM perm_cur INTO @permission_name
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @stmt = 'GRANT ' + @permission_name + ' TO ' + QuoteName(@principalName)
					EXEC (@stmt)
					FETCH NEXT FROM perm_cur INTO @permission_name
				END
			CLOSE perm_cur
			DEALLOCATE perm_cur
			`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("principalName", permissions.PrincipalName),
			sql.Named("permissions", strings.Join(permissions.Permissions, ",")),
		)
}

func (c *Connector) UpdateServerPermission(ctx context.Context, principalName string, permissions []string, changeType string) error {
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
					SET @stmt = @changeType + ' ' + @permission_name + ' ' + @applies + ' ' + QuoteName(@principalName) + CASE WHEN @changeType = 'REVOKE' THEN ' CASCADE' ELSE '' END
					EXEC (@stmt)
					FETCH NEXT FROM perm_cur INTO @permission_name
				END
			CLOSE perm_cur
			DEALLOCATE perm_cur
			`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("principalName", principalName),
			sql.Named("permissions", strings.Join(permissions, ",")),
			sql.Named("changeType", changeType),
		)
}

func (c *Connector) DeleteServerPermission(ctx context.Context, permissions *model.ServerPermission) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE perm_cur CURSOR FOR SELECT value FROM String_Split(@permissions, ',')
			DECLARE @permission_name nvarchar(max)
			OPEN perm_cur
			FETCH NEXT FROM perm_cur INTO @permission_name
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @stmt = 'REVOKE ' + @permission_name + ' FROM ' + QuoteName(@principalName) + ' CASCADE'
					EXEC (@stmt)
					FETCH NEXT FROM perm_cur INTO @permission_name
				END
			CLOSE perm_cur
			DEALLOCATE perm_cur
			`
	return c.
		ExecContext(ctx, cmd,
			sql.Named("principalName", permissions.PrincipalName),
			sql.Named("permissions", strings.Join(permissions.Permissions, ",")),
		)
}
