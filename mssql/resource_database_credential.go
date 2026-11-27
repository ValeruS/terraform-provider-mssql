package mssql

import (
	"context"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/ValeruS/terraform-provider-mssql/mssql/validate"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/pkg/errors"
)

func resourceDatabaseCredential() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceDatabaseCredentialCreate,
		ReadContext:   resourceDatabaseCredentialRead,
		UpdateContext: resourceDatabaseCredentialUpdate,
		DeleteContext: resourceDatabaseCredentialDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceDatabaseCredentialImport,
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
				Required: true,
				ForceNew: true,
			},
			credentialNameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ForceNew:     true,
				ValidateFunc: validate.SQLIdentifier,
			},
			identitynameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validate.SQLIdentifier,
			},
			secretProp: {
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				ValidateFunc: validation.StringLenBetween(1, 4000),
			},
			secretWoProp: {
				Type:          schema.TypeString,
				Optional:      true,
				Sensitive:     true,
				WriteOnly:     true,
				ValidateFunc:  validation.StringLenBetween(1, 4000),
				ConflictsWith: []string{secretProp},
				RequiredWith:  []string{secretWoVersionProp},
			},
			secretWoVersionProp: {
				Type:         schema.TypeInt,
				Optional:     true,
				RequiredWith: []string{secretWoProp},
			},
			principalIdProp: {
				Type:     schema.TypeInt,
				Computed: true,
			},
			credentialIdProp: {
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

type DatabaseCredentialConnector interface {
	CreateDatabaseCredential(ctx context.Context, database, credentialname, identityname, secret string) error
	GetDatabaseCredential(ctx context.Context, database, credentialname string) (*model.DatabaseCredential, error)
	UpdateDatabaseCredential(ctx context.Context, database, credentialname, identityname, secret string) error
	DeleteDatabaseCredential(ctx context.Context, database, credentialname string) error
	DatabaseExists(ctx context.Context, database string) (bool, error)
}

func resourceDatabaseCredentialCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databasecredential", "create")
	logger.Debug().Msgf("Create %s", getDatabaseCredentialID(data))

	database := data.Get(databaseProp).(string)
	credentialname := data.Get(credentialNameProp).(string)
	identityname := data.Get(identitynameProp).(string)
	secret := data.Get(secretProp).(string)
	if secret == "" {
		// secret_wo is never stored in state, so it is read from the raw configuration
		wo, diags := data.GetRawConfigAt(cty.GetAttrPath(secretWoProp))
		if diags.HasError() {
			return diags
		}
		if wo.IsKnown() && !wo.IsNull() {
			secret = wo.AsString()
		}
	}

	connector, err := getDatabaseCredentialConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.CreateDatabaseCredential(ctx, database, credentialname, identityname, secret); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to create database scoped credential [%s] on database [%s]", credentialname, database))
	}

	data.SetId(getDatabaseCredentialID(data))

	logger.Info().Msgf("created database scoped credential [%s] on database [%s]", credentialname, database)

	return resourceDatabaseCredentialRead(ctx, data, meta)
}

func resourceDatabaseCredentialRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databasecredential", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	database := data.Get(databaseProp).(string)
	credentialname := data.Get(credentialNameProp).(string)

	connector, err := getDatabaseCredentialConnector(meta, data)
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

	scopedcredential, err := connector.GetDatabaseCredential(ctx, database, credentialname)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read database scoped credential [%s] on database [%s]", credentialname, database))
	}
	if scopedcredential == nil {
		logger.Info().Msgf("No database scoped credential [%s] found on database [%s]", credentialname, database)
		data.SetId("")
	} else {
		if err = data.Set(credentialNameProp, scopedcredential.CredentialName); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(identitynameProp, scopedcredential.IdentityName); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(principalIdProp, scopedcredential.PrincipalID); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(credentialIdProp, scopedcredential.CredentialID); err != nil {
			return diag.FromErr(err)
		}
	}

	return nil
}

func resourceDatabaseCredentialUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databasecredential", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	database := data.Get(databaseProp).(string)
	credentialname := data.Get(credentialNameProp).(string)
	identityname := data.Get(identitynameProp).(string)
	// An empty secret leaves the existing one unchanged, so secret_wo is only
	// sent when secret_wo_version changes.
	secret := data.Get(secretProp).(string)
	if secret == "" && data.HasChange(secretWoVersionProp) {
		// secret_wo is never stored in state, so it is read from the raw configuration
		wo, diags := data.GetRawConfigAt(cty.GetAttrPath(secretWoProp))
		if diags.HasError() {
			return diags
		}
		if wo.IsKnown() && !wo.IsNull() {
			secret = wo.AsString()
		}
	}

	// Store old values for all properties that might change
	oldValues := make(map[string]interface{})
	for _, prop := range []string{identitynameProp, secretProp, secretWoVersionProp} {
		if data.HasChange(prop) {
			oldValue, _ := data.GetChange(prop)
			oldValues[prop] = oldValue
		}
	}

	connector, err := getDatabaseCredentialConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.UpdateDatabaseCredential(ctx, database, credentialname, identityname, secret); err != nil {
		// If update fails, revert all changed values in the state
		for prop, oldValue := range oldValues {
			if err := data.Set(prop, oldValue); err != nil {
				logger.Error().Err(err).Msgf("Failed to revert %s state after update error", prop)
			}
		}
		return diag.FromErr(errors.Wrapf(err, "unable to update database scoped credential [%s] on database [%s]", credentialname, database))
	}

	data.SetId(getDatabaseCredentialID(data))

	logger.Info().Msgf("updated database scoped credential [%s] on database [%s]", credentialname, database)

	return resourceDatabaseCredentialRead(ctx, data, meta)
}

func resourceDatabaseCredentialDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "databasecredential", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	database := data.Get(databaseProp).(string)
	credentialname := data.Get(credentialNameProp).(string)

	connector, err := getDatabaseCredentialConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.DeleteDatabaseCredential(ctx, database, credentialname); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to delete database scoped credential [%s] on database [%s]", credentialname, database))
	}

	data.SetId("")

	logger.Info().Msgf("deleted database scoped credential [%s] on database [%s]", credentialname, database)

	return nil
}

func resourceDatabaseCredentialImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "databasecredential", "import")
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
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/databasename/credential/credentialname', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}
	if err = data.Set(databaseProp, parts[1]); err != nil {
		return nil, err
	}
	if err = data.Set(credentialNameProp, parts[3]); err != nil {
		return nil, err
	}

	data.SetId(getDatabaseCredentialID(data))

	database := data.Get(databaseProp).(string)
	credentialname := data.Get(credentialNameProp).(string)

	connector, err := getDatabaseCredentialConnector(meta, data)
	if err != nil {
		return nil, err
	}

	scopedcredential, err := connector.GetDatabaseCredential(ctx, database, credentialname)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to get database scoped credential [%s] on database [%s]", credentialname, database)
	}

	if scopedcredential == nil {
		return nil, errors.Errorf("database scoped credential [%s] on database [%s] does not exist", credentialname, database)
	}

	if err = data.Set(credentialNameProp, scopedcredential.CredentialName); err != nil {
		return nil, err
	}
	if err = data.Set(identitynameProp, scopedcredential.IdentityName); err != nil {
		return nil, err
	}
	if err = data.Set(principalIdProp, scopedcredential.PrincipalID); err != nil {
		return nil, err
	}
	if err = data.Set(credentialIdProp, scopedcredential.CredentialID); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{data}, nil
}

func getDatabaseCredentialConnector(meta interface{}, data *schema.ResourceData) (DatabaseCredentialConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(DatabaseCredentialConnector), nil
}
