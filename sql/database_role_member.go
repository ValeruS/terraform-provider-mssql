package sql

import (
	"context"
	"database/sql"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
)

// GetDatabaseRoleMember returns the members of a database role, or nil when the role does not exist.
// If managedMembers is non-empty: returns only members that are both in the role and in managedMembers.
// If managedMembers is nil or empty: returns all members in the role.
func (c *Connector) GetDatabaseRoleMember(ctx context.Context, database, roleName string, managedMembers []string) (*model.DatabaseRoleMember, error) {
	cmd := `SELECT mp.name
			FROM [sys].[database_principals] AS rp
			LEFT JOIN [sys].[database_role_members] AS drm
				ON drm.role_principal_id = rp.principal_id
			LEFT JOIN [sys].[database_principals] AS mp
				ON mp.principal_id = drm.member_principal_id
			WHERE rp.type = 'R'
				AND rp.name = @roleName`
	found := false
	var inRole []string
	err := c.
		setDatabase(&database).
		QueryContext(ctx, cmd,
			func(r *sql.Rows) error {
				for r.Next() {
					found = true
					var name sql.NullString
					if err := r.Scan(&name); err != nil {
						return err
					}
					// A role without members returns one row with a NULL member
					if name.Valid {
						inRole = append(inRole, name.String)
					}
				}
				return nil
			},
			sql.Named("roleName", roleName),
		)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}

	if len(managedMembers) == 0 {
		return &model.DatabaseRoleMember{Database: database, RoleName: roleName, Members: inRole}, nil
	}
	// Principal names are case-insensitive: keep the spelling used in the configuration
	managedSet := make(map[string]string, len(managedMembers))
	for _, m := range managedMembers {
		managedSet[strings.ToLower(m)] = m
	}
	var members []string
	for _, name := range inRole {
		if m, ok := managedSet[strings.ToLower(name)]; ok {
			members = append(members, m)
		}
	}
	return &model.DatabaseRoleMember{Database: database, RoleName: roleName, Members: members}, nil
}

func (c *Connector) CreateDatabaseRoleMember(ctx context.Context, database, roleName string, members []string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE member_cur CURSOR FOR SELECT value FROM String_Split(@members, ',')
			DECLARE @member_name nvarchar(max)
			OPEN member_cur
			FETCH NEXT FROM member_cur INTO @member_name
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @stmt = 'ALTER ROLE ' + QuoteName(@roleName) + ' ADD MEMBER ' + QuoteName(@member_name)
					EXEC (@stmt)
					FETCH NEXT FROM member_cur INTO @member_name
				END
			CLOSE member_cur
			DEALLOCATE member_cur
			`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("roleName", roleName),
			sql.Named("members", strings.Join(members, ",")),
		)
}

func (c *Connector) UpdateDatabaseRoleMember(ctx context.Context, database, roleName string, members []string, changeType string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE member_cur CURSOR FOR SELECT value FROM String_Split(@members, ',')
			DECLARE @member_name nvarchar(max)
			OPEN member_cur
			FETCH NEXT FROM member_cur INTO @member_name
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @stmt = 'ALTER ROLE ' + QuoteName(@roleName) + ' ' + @changeType + ' MEMBER ' + QuoteName(@member_name)
					EXEC (@stmt)
					FETCH NEXT FROM member_cur INTO @member_name
				END
			CLOSE member_cur
			DEALLOCATE member_cur
			`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("roleName", roleName),
			sql.Named("members", strings.Join(members, ",")),
			sql.Named("changeType", changeType),
		)
}

func (c *Connector) DeleteDatabaseRoleMember(ctx context.Context, database, roleName string, members []string) error {
	cmd := `DECLARE @stmt nvarchar(max)
			DECLARE member_cur CURSOR FOR SELECT value FROM String_Split(@members, ',')
			DECLARE @member_name nvarchar(max)
			OPEN member_cur
			FETCH NEXT FROM member_cur INTO @member_name
			WHILE @@FETCH_STATUS = 0
				BEGIN
					SET @stmt = 'ALTER ROLE ' + QuoteName(@roleName) + ' DROP MEMBER ' + QuoteName(@member_name)
					EXEC (@stmt)
					FETCH NEXT FROM member_cur INTO @member_name
				END
			CLOSE member_cur
			DEALLOCATE member_cur
			`
	return c.
		setDatabase(&database).
		ExecContext(ctx, cmd,
			sql.Named("roleName", roleName),
			sql.Named("members", strings.Join(members, ",")),
		)
}
