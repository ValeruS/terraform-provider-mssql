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

func resourceDatabaseRole() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceDatabaseRoleCreate,
		ReadContext:   resourceDatabaseRoleRead,
		UpdateContext: resourceDatabaseRoleUpdate,
		DeleteContext: resourceDatabaseRoleDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceDatabaseRoleImport,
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
				ValidateFunc: validate.SQLIdentifier,
			},
			ownerNameProp: {
				Type:     schema.TypeString,
				Optional: true,
				Default:  defaultDboPropDefault,
				DiffSuppressFunc: func(k, old, new string, data *schema.ResourceData) bool {
					return (old == "" && new == defaultDboPropDefault) || (old == defaultDboPropDefault && new == "")
				},
			},
			ownerIdProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			principalIdProp: {
				Type:     schema.TypeInt,
				Computed: true,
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

type DatabaseRoleConnector interface {
	CreateDatabaseRole(ctx context.Context, database string, roleName string, ownerName string) error
	GetDatabaseRole(ctx context.Context, database, roleName string) (*model.DatabaseRole, error)
	UpdateDatabaseRoleName(ctx context.Context, database string, newroleName string, oldroleName string) error
	UpdateDatabaseRoleOwner(ctx context.Context, database string, roleName string, ownerName string) error
	DeleteDatabaseRole(ctx context.Context, database, roleName string) error
	DatabaseExists(ctx context.Context, database string) (bool, error)
}

func resourceDatabaseRoleCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "role", "create")
	logger.Debug().Msgf("Create %s", getDatabaseRoleID(data))

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)
	ownerName := data.Get(ownerNameProp).(string)

	connector, err := getDatabaseRoleConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.CreateDatabaseRole(ctx, database, roleName, ownerName); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to create role [%s].[%s]", database, roleName))
	}

	data.SetId(getDatabaseRoleID(data))

	logger.Info().Msgf("created role [%s].[%s]", database, roleName)

	return resourceDatabaseRoleRead(ctx, data, meta)
}

func resourceDatabaseRoleRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "role", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)

	connector, err := getDatabaseRoleConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	// Check if database exists
	exists, err := connector.DatabaseExists(ctx, database)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to check if database [%s] exists", database))
	}
	if !exists {
		logger.Info().Msgf("Database [%s] does not exist", database)
		data.SetId("")
		return nil
	}

	role, err := connector.GetDatabaseRole(ctx, database, roleName)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to get role [%s].[%s]", database, roleName))
	}

	if role == nil {
		logger.Info().Msgf("role [%s].[%s] does not exist", database, roleName)
		data.SetId("")
	} else {
		if err = data.Set(principalIdProp, role.RoleID); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(roleNameProp, role.RoleName); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(ownerNameProp, role.OwnerName); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(ownerIdProp, role.OwnerId); err != nil {
			return diag.FromErr(err)
		}
	}

	logger.Info().Msgf("read role [%s].[%s]", database, roleName)

	return nil
}

func resourceDatabaseRoleDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "role", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)

	connector, err := getDatabaseRoleConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.DeleteDatabaseRole(ctx, database, roleName); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to delete role [%s].[%s]", database, roleName))
	}

	data.SetId("")

	logger.Info().Msgf("deleted role [%s].[%s]", database, roleName)

	return nil
}

func resourceDatabaseRoleUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "role", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)
	ownerName := data.Get(ownerNameProp).(string)

	// Store old values for all properties that might change
	oldValues := make(map[string]interface{})
	for _, prop := range []string{roleNameProp, ownerNameProp} {
		if data.HasChange(prop) {
			oldValue, _ := data.GetChange(prop)
			oldValues[prop] = oldValue
		}
	}

	connector, err := getDatabaseRoleConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if data.HasChange(roleNameProp) {
		oldRoleName := oldValues[roleNameProp].(string)
		if err = connector.UpdateDatabaseRoleName(ctx, database, roleName, oldRoleName); err != nil {
			if setErr := data.Set(roleNameProp, oldRoleName); setErr != nil {
				logger.Error().Err(setErr).Msg("Failed to revert roleName state after update error")
			}
			return diag.FromErr(errors.Wrapf(err, "unable to update role name [%s].[%s]", database, roleName))
		}
	}

	if data.HasChange(ownerNameProp) {
		oldOwnerName := oldValues[ownerNameProp].(string)
		if err = connector.UpdateDatabaseRoleOwner(ctx, database, roleName, ownerName); err != nil {
			if setErr := data.Set(ownerNameProp, oldOwnerName); setErr != nil {
				logger.Error().Err(setErr).Msg("Failed to revert ownerName state after update error")
			}
			return diag.FromErr(errors.Wrapf(err, "unable to update role owner [%s].[%s]", database, roleName))
		}
	}

	data.SetId(getDatabaseRoleID(data))

	logger.Info().Msgf("updated role [%s].[%s]", database, roleName)

	return resourceDatabaseRoleRead(ctx, data, meta)
}

func resourceDatabaseRoleImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "role", "import")
	// The query string of the import ID can hold credentials
	logger.Debug().Msgf("Import %s", strings.SplitN(data.Id(), "?", 2)[0])

	server, u, err := serverFromId(data.Id())
	if err != nil {
		return nil, err
	}
	if err := data.Set(serverProp, server); err != nil {
		return nil, err
	}

	parts := strings.Split(u.Path, "/")
	if len(parts) != 4 {
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/databasename/role/rolename', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}
	if err = data.Set(databaseProp, parts[1]); err != nil {
		return nil, err
	}
	if err = data.Set(roleNameProp, parts[3]); err != nil {
		return nil, err
	}

	data.SetId(getDatabaseRoleID(data))

	database := data.Get(databaseProp).(string)
	roleName := data.Get(roleNameProp).(string)

	connector, err := getDatabaseRoleConnector(meta, data)
	if err != nil {
		return nil, err
	}

	role, err := connector.GetDatabaseRole(ctx, database, roleName)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to get role [%s].[%s]", database, roleName)
	}

	if role == nil {
		return nil, errors.Errorf("role [%s].[%s] does not exist", database, roleName)
	}

	if err = data.Set(principalIdProp, role.RoleID); err != nil {
		return nil, err
	}
	if err = data.Set(ownerNameProp, role.OwnerName); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{data}, nil
}

func getDatabaseRoleConnector(meta interface{}, data *schema.ResourceData) (DatabaseRoleConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(DatabaseRoleConnector), nil
}
