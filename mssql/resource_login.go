package mssql

import (
	"context"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/ValeruS/terraform-provider-mssql/mssql/model"
	"github.com/ValeruS/terraform-provider-mssql/mssql/validate"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/pkg/errors"
)

func resourceLogin() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceLoginCreate,
		ReadContext:   resourceLoginRead,
		UpdateContext: resourceLoginUpdate,
		DeleteContext: resourceLoginDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceLoginImport,
		},
		CustomizeDiff: func(ctx context.Context, data *schema.ResourceDiff, m interface{}) error {
			// SQL Server turns CHECK_EXPIRATION off when CHECK_POLICY is turned off
			if data.Get(checkExpirationProp).(bool) && !data.Get(checkPolicyProp).(bool) {
				return errors.Errorf("%s cannot be true when %s is false", checkExpirationProp, checkPolicyProp)
			}
			return nil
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
			loginNameProp: {
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validate.SQLIdentifier,
			},
			passwordProp: {
				Type:         schema.TypeString,
				Optional:     true,
				Sensitive:    true,
				ValidateFunc: validate.SQLIdentifierPassword,
				ExactlyOneOf: []string{passwordProp, passwordWoProp},
			},
			passwordWoProp: {
				Type:          schema.TypeString,
				Optional:      true,
				Sensitive:     true,
				WriteOnly:     true,
				ValidateFunc:  validate.SQLIdentifierPassword,
				ConflictsWith: []string{passwordProp},
				RequiredWith:  []string{passwordWoVersionProp},
			},
			passwordWoVersionProp: {
				Type:         schema.TypeInt,
				Optional:     true,
				RequiredWith: []string{passwordWoProp},
			},
			sidStrProp: {
				Type:     schema.TypeString,
				Optional: true,
				ForceNew: true,
				Computed: true,
				ValidateFunc: validation.StringMatch(
					regexp.MustCompile(`^0x([0-9A-Fa-f]{2})+$`),
					"sid must be 0x followed by an even number of hexadecimal digits, such as 0x1A2B",
				),
				// The SID is read back in upper case hex, as 0x1A2B...
				DiffSuppressFunc: func(k, old, new string, data *schema.ResourceData) bool {
					return strings.EqualFold(old, new)
				},
			},
			defaultDatabaseProp: {
				Type:     schema.TypeString,
				Optional: true,
				Default:  defaultDatabaseDefault,
				DiffSuppressFunc: func(k, old, new string, data *schema.ResourceData) bool {
					return (old == "" && new == defaultDatabaseDefault) || (old == defaultDatabaseDefault && new == "")
				},
			},
			defaultLanguageProp: {
				Type:     schema.TypeString,
				Optional: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return (old == "" && new == "us_english") || (old == "us_english" && new == "")
				},
			},
			checkPolicyProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  true,
			},
			checkExpirationProp: {
				Type:     schema.TypeBool,
				Optional: true,
				Default:  false,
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

type LoginConnector interface {
	CreateLogin(ctx context.Context, name, password, sid, defaultDatabase, defaultLanguage string, checkPolicy, checkExpiration bool) error
	GetLogin(ctx context.Context, name string) (*model.Login, error)
	UpdateLogin(ctx context.Context, oldName, name, password, defaultDatabase, defaultLanguage string, checkPolicy, checkExpiration bool) error
	DeleteLogin(ctx context.Context, name string) error
	CheckLoginPassword(ctx context.Context, name, password string) (bool, error)
}

func resourceLoginCreate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "login", "create")
	logger.Debug().Msgf("Create %s", getLoginID(data))

	loginName := data.Get(loginNameProp).(string)
	password := data.Get(passwordProp).(string)
	if password == "" {
		// password_wo is never stored in state, so it is read from the raw configuration
		wo, diags := data.GetRawConfigAt(cty.GetAttrPath(passwordWoProp))
		if diags.HasError() {
			return diags
		}
		if wo.IsKnown() && !wo.IsNull() {
			password = wo.AsString()
		}
	}
	sid := data.Get(sidStrProp).(string)
	defaultDatabase := data.Get(defaultDatabaseProp).(string)
	defaultLanguage := data.Get(defaultLanguageProp).(string)
	checkPolicy := data.Get(checkPolicyProp).(bool)
	checkExpiration := data.Get(checkExpirationProp).(bool)

	connector, err := getLoginConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.CreateLogin(ctx, loginName, password, sid, defaultDatabase, defaultLanguage, checkPolicy, checkExpiration); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to create login [%s]", loginName))
	}

	data.SetId(getLoginID(data))

	logger.Info().Msgf("created login [%s]", loginName)

	return resourceLoginRead(ctx, data, meta)
}

func resourceLoginRead(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "login", "read")
	logger.Debug().Msgf("Read %s", data.Id())

	loginName := data.Get(loginNameProp).(string)

	connector, err := getLoginConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	login, err := connector.GetLogin(ctx, loginName)
	if err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to read login [%s]", loginName))
	}
	if login == nil {
		logger.Info().Msgf("No login found for [%s]", loginName)
		data.SetId("")
	} else {
		if err = data.Set(principalIdProp, login.PrincipalID); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(sidStrProp, login.SIDStr); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(defaultDatabaseProp, login.DefaultDatabase); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(defaultLanguageProp, login.DefaultLanguage); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(checkPolicyProp, login.CheckPolicy); err != nil {
			return diag.FromErr(err)
		}
		if err = data.Set(checkExpirationProp, login.CheckExpiration); err != nil {
			return diag.FromErr(err)
		}
	}

	return nil
}

func resourceLoginUpdate(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "login", "update")
	logger.Debug().Msgf("Update %s", data.Id())

	oldLoginName, newLoginName := data.GetChange(loginNameProp)
	loginName := newLoginName.(string)
	// Only include password in the update if it has changed. For password_wo
	// the change is signalled by password_wo_version, as the value itself is
	// never stored in state. An empty password keeps the existing one.
	password := ""
	if data.HasChange(passwordProp) || data.HasChange(passwordWoVersionProp) {
		password = data.Get(passwordProp).(string)
		if password == "" {
			wo, diags := data.GetRawConfigAt(cty.GetAttrPath(passwordWoProp))
			if diags.HasError() {
				return diags
			}
			if wo.IsKnown() && !wo.IsNull() {
				password = wo.AsString()
			}
		}
	}
	defaultDatabase := data.Get(defaultDatabaseProp).(string)
	defaultLanguage := data.Get(defaultLanguageProp).(string)
	checkPolicy := data.Get(checkPolicyProp).(bool)
	checkExpiration := data.Get(checkExpirationProp).(bool)

	// Store old values for all properties that might change
	oldValues := make(map[string]interface{})
	for _, prop := range []string{loginNameProp, passwordProp, passwordWoVersionProp, defaultDatabaseProp, defaultLanguageProp, checkPolicyProp, checkExpirationProp} {
		if data.HasChange(prop) {
			oldValue, _ := data.GetChange(prop)
			oldValues[prop] = oldValue
		}
	}

	connector, err := getLoginConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.UpdateLogin(ctx, oldLoginName.(string), loginName, password, defaultDatabase, defaultLanguage, checkPolicy, checkExpiration); err != nil {
		// If update fails, revert all changed values in the state
		for prop, oldValue := range oldValues {
			if err := data.Set(prop, oldValue); err != nil {
				logger.Error().Err(err).Msgf("Failed to revert %s state after update error", prop)
			}
		}
		return diag.FromErr(errors.Wrapf(err, "unable to update login [%s]", loginName))
	}

	data.SetId(getLoginID(data))

	logger.Info().Msgf("updated login [%s]", loginName)

	return resourceLoginRead(ctx, data, meta)
}

func resourceLoginDelete(ctx context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	logger := loggerFromMeta(meta, "login", "delete")
	logger.Debug().Msgf("Delete %s", data.Id())

	loginName := data.Get(loginNameProp).(string)

	connector, err := getLoginConnector(meta, data)
	if err != nil {
		return diag.FromErr(err)
	}

	if err = connector.DeleteLogin(ctx, loginName); err != nil {
		return diag.FromErr(errors.Wrapf(err, "unable to delete login [%s]", loginName))
	}

	logger.Info().Msgf("deleted login [%s]", loginName)

	// d.SetId("") is automatically called assuming delete returns no errors, but it is added here for explicitness.
	data.SetId("")

	return nil
}

func resourceLoginImport(ctx context.Context, data *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	logger := loggerFromMeta(meta, "login", "import")
	// The query string of the import ID can hold credentials
	logger.Debug().Msgf("Import %s", strings.SplitN(data.Id(), "?", 2)[0])

	server, u, err := serverFromId(data.Id())
	if err != nil {
		return nil, err
	}
	if err = data.Set(serverProp, server); err != nil {
		return nil, err
	}

	// login/loginname, login/loginname/password or login/loginname/password_wo_version/<version>
	parts := strings.Split(u.Path, "/")
	var withPassword bool
	var woVersion int
	switch {
	case len(parts) == 3 && parts[2] != "":
	case len(parts) == 4 && parts[2] != "" && parts[3] == passwordProp:
		withPassword = true
	case len(parts) == 5 && parts[2] != "" && parts[3] == passwordWoVersionProp:
		if woVersion, err = strconv.Atoi(parts[4]); err != nil || woVersion < 1 {
			return nil, errors.Errorf("invalid ID format. Expected a password_wo_version of 1 or more, got: %s", parts[4])
		}
	default:
		return nil, errors.Errorf("invalid ID format. Expected 'mssql://server:port/login/loginname[/password]' or 'mssql://server:port/login/loginname/password_wo_version/<version>', got: %s", strings.SplitN(data.Id(), "?", 2)[0])
	}
	if err = data.Set(loginNameProp, parts[2]); err != nil {
		return nil, err
	}

	data.SetId(getLoginID(data))

	loginName := data.Get(loginNameProp).(string)

	connector, err := getLoginConnector(meta, data)
	if err != nil {
		return nil, err
	}

	login, err := connector.GetLogin(ctx, loginName)
	if err != nil {
		return nil, errors.Wrapf(err, "unable to read login [%s] for import", loginName)
	}

	if login == nil {
		return nil, errors.Errorf("no login [%s] found for import", loginName)
	}

	if withPassword {
		// The password cannot be read back from the server: it is taken from MSSQL_LOGIN_PASSWORD,
		// and checked against the login before it is saved in the state
		password := os.Getenv("MSSQL_LOGIN_PASSWORD")
		if password == "" {
			return nil, errors.New("set the password of the login in the MSSQL_LOGIN_PASSWORD environment variable")
		}
		valid, err := connector.CheckLoginPassword(ctx, loginName, password)
		if err != nil {
			return nil, errors.Wrapf(err, "unable to check the password of login [%s]", loginName)
		}
		if !valid {
			return nil, errors.Errorf("MSSQL_LOGIN_PASSWORD is not the password of login [%s]", loginName)
		}
		if err = data.Set(passwordProp, password); err != nil {
			return nil, err
		}
	}
	if woVersion > 0 {
		// password_wo is never stored in the state, only its version
		if err = data.Set(passwordWoVersionProp, woVersion); err != nil {
			return nil, err
		}
	}

	if err = data.Set(principalIdProp, login.PrincipalID); err != nil {
		return nil, err
	}
	if err = data.Set(sidStrProp, login.SIDStr); err != nil {
		return nil, err
	}
	if err = data.Set(defaultDatabaseProp, login.DefaultDatabase); err != nil {
		return nil, err
	}
	if err = data.Set(defaultLanguageProp, login.DefaultLanguage); err != nil {
		return nil, err
	}
	if err = data.Set(checkPolicyProp, login.CheckPolicy); err != nil {
		return nil, err
	}
	if err = data.Set(checkExpirationProp, login.CheckExpiration); err != nil {
		return nil, err
	}

	return []*schema.ResourceData{data}, nil
}

func getLoginConnector(meta interface{}, data *schema.ResourceData) (LoginConnector, error) {
	provider := meta.(model.Provider)
	connector, err := provider.GetConnector(serverProp, data)
	if err != nil {
		return nil, err
	}
	return connector.(LoginConnector), nil
}
