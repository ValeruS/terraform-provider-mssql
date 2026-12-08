package mssql

import (
	"context"

	"github.com/ValeruS/terraform-provider-mssql/mssql/validate"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"
)

func dataSourceServerPermission() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceServerPermissionRead,
		Schema: map[string]*schema.Schema{
			serverProp: {
				Type:     schema.TypeList,
				MaxItems: 1,
				Required: true,
				ForceNew: true,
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
				Computed: true,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Read: defaultTimeout,
		},
	}
}

func dataSourceServerPermissionRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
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
		return diag.Errorf("principal [%s] does not exist", principalName)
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
	data.SetId(getServerPermissionID(data))

	return nil
}
