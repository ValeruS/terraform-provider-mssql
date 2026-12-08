package mssql

import (
	"context"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/ValeruS/terraform-provider-mssql/mssql/validate"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"
)

func resourceDatabaseRoleMember() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceDatabaseRoleMemberCreate,
		ReadContext:   resourceDatabaseRoleMemberRead,
		UpdateContext: resourceDatabaseRoleMemberUpdate,
		DeleteContext: resourceDatabaseRoleMemberDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceDatabaseRoleMemberImport,
		},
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
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Default:  defaultDatabaseDefault,
			},
			roleNameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validate.SQLIdentifier,
			},
			membersProp: {
				Type:     schema.TypeSet,
				Required: true,
				MinItems: 1,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Create: defaultTimeout,
			Read:   defaultTimeout,
			Update: defaultTimeout,
			Delete: defaultTimeout,
		},
	}
}

type DatabaseRoleMemberConnector interface {
	CreateDatabaseRoleMember(ctx context.Context, database, roleName string, members []string) error
	GetDatabaseRoleMember(ctx context.Context, database, roleName string, managedMembers []string) (*model.DatabaseRoleMember, error)
	UpdateDatabaseRoleMember(ctx context.Context, database, roleName string, members []string, changeType string) error
	DeleteDatabaseRoleMember(ctx context.Context, database, roleName string, members []string) error
	DatabaseExists(ctx context.Context, database string) (bool, error)
}

func resourceDatabaseRoleMemberCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databaserolemember", "create")
	logger.Debug().Msgf("Create %s", getDatabaseRoleMemberID(data))

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)
	members := toStringSlice(data.Get(membersProp).(*schema.Set).List())

	connector, err := getDatabaseRoleMemberConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.CreateDatabaseRoleMember(ctx, database, roleName, members); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to add members [%s] to role [%s].[%s]", strings.Join(members, ", "), database, roleName))
	}

	data.SetId(getDatabaseRoleMemberID(data))

	logger.Info().Msgf("added members [%s] to role [%s].[%s]", strings.Join(members, ", "), database, roleName)

	return resourceDatabaseRoleMemberRead(ctx, data, meta)
}

func resourceDatabaseRoleMemberRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databaserolemember", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)
	managedMembers := toStringSlice(data.Get(membersProp).(*schema.Set).List())

	connector, err := getDatabaseRoleMemberConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	exists, err := connector.DatabaseExists(ctx, database)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to check if database [%s] exists", database))
	}
	if !exists {
		logger.Info().Msgf("Database [%s] does not exist", database)
		data.SetId("")
		return nil
	}

	roleMembers, err := connector.GetDatabaseRoleMember(ctx, database, roleName, managedMembers)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read members of role [%s].[%s]", database, roleName))
	}
	if roleMembers == nil {
		logger.Info().Msgf("Role [%s].[%s] does not exist", database, roleName)
		data.SetId("")
		return nil
	}

	if err = data.Set(membersProp, roleMembers.Members); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceDatabaseRoleMemberUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databaserolemember", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)
	oldVal, newVal := data.GetChange(membersProp)
	oldMembers := oldVal.(*schema.Set)
	newMembers := newVal.(*schema.Set)

	toAdd, toRemove := stringSetDiff(oldMembers, newMembers)

	connector, err := getDatabaseRoleMemberConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if len(toAdd) > 0 {
		if err = connector.UpdateDatabaseRoleMember(ctx, database, roleName, toAdd, "ADD"); err != nil {
			if setErr := data.Set(membersProp, oldMembers.List()); setErr != nil {
				logger.Error().Err(setErr).Msgf("Failed to revert %s state after update error", membersProp)
			}
			return diag.FromErr(errors.Wrapf(err, "unable to add members [%s] to role [%s].[%s]", strings.Join(toAdd, ", "), database, roleName))
		}
	}
	if len(toRemove) > 0 {
		if err = connector.UpdateDatabaseRoleMember(ctx, database, roleName, toRemove, "DROP"); err != nil {
			if setErr := data.Set(membersProp, oldMembers.List()); setErr != nil {
				logger.Error().Err(setErr).Msgf("Failed to revert %s state after update error", membersProp)
			}
			return diag.FromErr(errors.Wrapf(err, "unable to remove members [%s] from role [%s].[%s]", strings.Join(toRemove, ", "), database, roleName))
		}
	}

	logger.Info().Msgf("updated members of role [%s].[%s]", database, roleName)

	return resourceDatabaseRoleMemberRead(ctx, data, meta)
}

func resourceDatabaseRoleMemberDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databaserolemember", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)
	members := toStringSlice(data.Get(membersProp).(*schema.Set).List())

	connector, err := getDatabaseRoleMemberConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.DeleteDatabaseRoleMember(ctx, database, roleName, members); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to remove members [%s] from role [%s].[%s]", strings.Join(members, ", "), database, roleName))
	}

	data.SetId("")

	logger.Info().Msgf("removed members [%s] from role [%s].[%s]", strings.Join(members, ", "), database, roleName)

	return nil
}

func resourceDatabaseRoleMemberImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "databaserolemember", "import")
	// The query string of the import ID can hold credentials
	logger.Debug().Msgf("Import %s", strings.SplitN(data.Id(), "?", 2)[0])

	server, u, err := serverFromId(data.Id())
	if err != nil {
		return nil, err
	}
	if err = data.Set(serverProp, server); err != nil {
		return nil, err
	}

	// Path: /<database>/role_member/<role_name>
	parts := strings.Split(u.Path, "/")
	if len(parts) != 4 || parts[2] != "role_member" {
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/databasename/role_member/rolename', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}

	if err = data.Set(databaseProp, parts[1]); err != nil {
		return nil, err
	}
	if err = data.Set(roleNameProp, parts[3]); err != nil {
		return nil, err
	}

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)

	data.SetId(getDatabaseRoleMemberID(data))

	connector, err := getDatabaseRoleMemberConnector(meta, data)
	if err != nil {
		return nil, err
	}

	// Import takes every member of the role
	roleMembers, err := connector.GetDatabaseRoleMember(ctx, database, roleName, nil)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to import members of role [%s].[%s]", database, roleName)
	}
	if roleMembers == nil {
		return nil, errors.Errorf("role [%s].[%s] does not exist", database, roleName)
	}
	if len(roleMembers.Members) == 0 {
		return nil, errors.Errorf("no members found for role [%s].[%s]", database, roleName)
	}

	if err = data.Set(membersProp, roleMembers.Members); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{data}, nil
}

func getDatabaseRoleMemberConnector(meta interface{}, data *schema.ResourceData) (DatabaseRoleMemberConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(DatabaseRoleMemberConnector), nil
}
