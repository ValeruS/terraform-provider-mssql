package mssql

import (
	"context"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/ValeruS/terraform-provider-mssql/mssql/validate"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/pkg/errors"
)

func resourceServerPermission() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceServerPermissionCreate,
		ReadContext:   resourceServerPermissionRead,
		UpdateContext: resourceServerPermissionUpdate,
		DeleteContext: resourceServerPermissionDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceServerPermissionImport,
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
			principalNameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validate.SQLIdentifier,
			},
			principalIdProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			permissionsProp: {
				Type:     schema.TypeSet,
				Required: true,
				MinItems: 1,
				Elem: &schema.Schema{
					Type: schema.TypeString,
					ValidateFunc: validation.All(
						validate.SQLIdentifierPermission,
						validation.StringNotInSlice([]string{"CONNECT SQL"}, false),
					),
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

type ServerPermissionConnector interface {
	CreateServerPermission(ctx context.Context, permission *model.ServerPermission) error
	GetServerPermission(ctx context.Context, principalName string) (*model.ServerPermission, error)
	UpdateServerPermission(ctx context.Context, principalName string, permissions []string, changeType string) error
	DeleteServerPermission(ctx context.Context, permission *model.ServerPermission) error
}

func resourceServerPermissionCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "serverpermission", "create")
	logger.Debug().Msgf("Create %s", getServerPermissionID(data))

	principalName := data.Get(principalNameProp).(string)
	permissions := toStringSlice(data.Get(permissionsProp).(*schema.Set).List())

	connector, err := getServerPermissionConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	permissionModel := &model.ServerPermission{
		PrincipalName: principalName,
		Permissions:   permissions,
	}
	if err = connector.CreateServerPermission(ctx, permissionModel); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to grant server permissions [%s] to principal [%s]", strings.Join(permissions, ", "), principalName))
	}

	data.SetId(getServerPermissionID(data))

	logger.Info().Msgf("granted server permissions [%s] to principal [%s]", strings.Join(permissions, ", "), principalName)

	return resourceServerPermissionRead(ctx, data, meta)
}

func resourceServerPermissionRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "serverpermission", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	principalName := data.Get(principalNameProp).(string)

	connector, err := getServerPermissionConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	permissions, err := connector.GetServerPermission(ctx, principalName)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read server permissions for principal [%s]", principalName))
	}
	if permissions == nil {
		logger.Info().Msgf("Principal [%s] does not exist", principalName)
		data.SetId("")
		return nil
	}

	if err = data.Set(principalNameProp, permissions.PrincipalName); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(principalIdProp, permissions.PrincipalID); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(permissionsProp, permissions.Permissions); err != nil {
		return diag.FromErr(err)
	}

	return nil
}

func resourceServerPermissionUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "serverpermission", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	principalName := data.Get(principalNameProp).(string)
	oldVal, newVal := data.GetChange(permissionsProp)
	oldPermissions := oldVal.(*schema.Set)
	newPermissions := newVal.(*schema.Set)

	toGrant, toRevoke := stringSetDiff(oldPermissions, newPermissions)

	connector, err := getServerPermissionConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if len(toGrant) > 0 {
		if err = connector.UpdateServerPermission(ctx, principalName, toGrant, "GRANT"); err != nil {
			if setErr := data.Set(permissionsProp, oldPermissions.List()); setErr != nil {
				logger.Error().Err(setErr).Msgf("Failed to revert %s state after update error", permissionsProp)
			}
			return diag.FromErr(errors.Wrapf(err, "unable to grant server permissions [%s] to principal [%s]", strings.Join(toGrant, ", "), principalName))
		}
	}
	if len(toRevoke) > 0 {
		if err = connector.UpdateServerPermission(ctx, principalName, toRevoke, "REVOKE"); err != nil {
			if setErr := data.Set(permissionsProp, oldPermissions.List()); setErr != nil {
				logger.Error().Err(setErr).Msgf("Failed to revert %s state after update error", permissionsProp)
			}
			return diag.FromErr(errors.Wrapf(err, "unable to revoke server permissions [%s] from principal [%s]", strings.Join(toRevoke, ", "), principalName))
		}
	}

	logger.Info().Msgf("updated server permissions for principal [%s]", principalName)

	return resourceServerPermissionRead(ctx, data, meta)
}

func resourceServerPermissionDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "serverpermission", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	principalName := data.Get(principalNameProp).(string)
	permissions := toStringSlice(data.Get(permissionsProp).(*schema.Set).List())

	connector, err := getServerPermissionConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	permissionModel := &model.ServerPermission{
		PrincipalName: principalName,
		Permissions:   permissions,
	}
	if err = connector.DeleteServerPermission(ctx, permissionModel); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to revoke server permissions [%s] from principal [%s]", strings.Join(permissions, ", "), principalName))
	}

	data.SetId("")

	logger.Info().Msgf("revoked server permissions [%s] from principal [%s]", strings.Join(permissions, ", "), principalName)

	return nil
}

func resourceServerPermissionImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "serverpermission", "import")
	// The query string of the import ID can hold credentials
	logger.Debug().Msgf("Import %s", strings.SplitN(data.Id(), "?", 2)[0])

	server, u, err := serverFromId(data.Id())
	if err != nil {
		return nil, err
	}
	if err = data.Set(serverProp, server); err != nil {
		return nil, err
	}

	// Path: /server_permission/<principal_name>
	parts := strings.Split(u.Path, "/")
	if len(parts) != 3 || parts[1] != "server_permission" {
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/server_permission/principalname', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}

	if err = data.Set(principalNameProp, parts[2]); err != nil {
		return nil, err
	}

	principalName := data.Get(principalNameProp).(string)

	data.SetId(getServerPermissionID(data))

	connector, err := getServerPermissionConnector(meta, data)
	if err != nil {
		return nil, err
	}

	permissions, err := connector.GetServerPermission(ctx, principalName)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to import server permissions for principal [%s]", principalName)
	}
	if permissions == nil {
		return nil, errors.Errorf("principal [%s] does not exist", principalName)
	}
	if len(permissions.Permissions) == 0 {
		return nil, errors.Errorf("no server permissions found for principal [%s]", principalName)
	}

	if err = data.Set(principalIdProp, permissions.PrincipalID); err != nil {
		return nil, err
	}
	if err = data.Set(permissionsProp, permissions.Permissions); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{data}, nil
}

func getServerPermissionConnector(meta interface{}, data *schema.ResourceData) (ServerPermissionConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(ServerPermissionConnector), nil
}
