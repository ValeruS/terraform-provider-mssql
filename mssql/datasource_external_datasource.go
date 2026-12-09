package mssql

import (
	"context"

	"github.com/ValeruS/terraform-provider-mssql/mssql/validate"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"
)

func dataSourceExternalDatasource() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceExternalDatasourceRead,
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
			databaseProp: {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			datasourcenameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validate.SQLIdentifier,
			},
			datasourceIdProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			locationProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			credentialNameProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			credentialIdProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			typeStrProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			rdatabasenameProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			shardMapNameProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			connectionOptionsProp: {
				Type:     schema.TypeString,
				Computed: true,
			},
			pushdownProp: {
				Type:     schema.TypeBool,
				Computed: true,
			},
		},
		Timeouts: &schema.ResourceTimeout{
			Read: defaultTimeout,
		},
	}
}

func dataSourceExternalDatasourceRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "externaldatasource", "read")
	logger.Debug().Msgf("Read %s", getExternalDatasourceID(data))

	database := data.Get(databaseProp).(string)
	datasourcename := data.Get(datasourcenameProp).(string)

	connector, err := getExternalDatasourceConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	datasource, err := connector.GetExternalDatasource(ctx, database, datasourcename)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read external data source [%s] on database [%s]", datasourcename, database))
	}
	if datasource == nil {
		return diag.Errorf("no external data source [%s] found on database [%s]", datasourcename, database)
	}

	if err = data.Set(datasourceIdProp, datasource.DataSourceId); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(locationProp, datasource.Location); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(credentialNameProp, datasource.CredentialName); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(credentialIdProp, datasource.CredentialId); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(typeStrProp, datasource.TypeStr); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(rdatabasenameProp, datasource.RDatabaseName); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(shardMapNameProp, datasource.ShardMapName); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(connectionOptionsProp, datasource.ConnectionOptions); err != nil {
		return diag.FromErr(err)
	}
	if err = data.Set(pushdownProp, datasource.Pushdown == "ON"); err != nil {
		return diag.FromErr(err)
	}

	data.SetId(getExternalDatasourceID(data))

	return nil
}
