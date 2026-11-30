package mssql

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

const DefaultPort = "1433"

// Values of the auth query parameter of an import ID.
const (
	importAuthLogin           = "login"
	importAuthAzureLogin      = "azure_login"
	importAuthDefaultChain    = "default_chain"
	importAuthManagedIdentity = "managed_identity"
)

// importAuthParams are the query parameters of an import ID that each auth value accepts.
var importAuthParams = map[string][]string{
	importAuthLogin:           {"username", "password"},
	importAuthAzureLogin:      {"tenant_id", "client_id", "client_secret"},
	importAuthDefaultChain:    {"credential_type", "use_oidc"},
	importAuthManagedIdentity: {"user_id"},
}

// defaultChainCredentialTypes are the valid values of azuread_default_chain_auth.credential_type.
var defaultChainCredentialTypes = []string{
	"az_cli",
	"azure_developer_cli",
	"azure_pipelines",
	"environment",
	"workload_identity",
}

func getServerSchema(prefix string) map[string]*schema.Schema {
	if len(prefix) > 0 {
		prefix = prefix + ".0."
	}
	var LoginMethods = []string{
		prefix + "login",
		prefix + "azure_login",
		prefix + "azuread_default_chain_auth",
		prefix + "azuread_managed_identity_auth",
	}
	return map[string]*schema.Schema{
		"host": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
			DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
				return strings.EqualFold(old, new)
			},
		},
		"port": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
			Default:  DefaultPort,
		},
		"login": {
			Type:         schema.TypeList,
			MaxItems:     1,
			Optional:     true,
			ExactlyOneOf: LoginMethods,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"username": {
						Type:        schema.TypeString,
						Required:    true,
						DefaultFunc: schema.EnvDefaultFunc("MSSQL_USERNAME", nil),
					},
					"password": {
						Type:        schema.TypeString,
						Required:    true,
						Sensitive:   true,
						DefaultFunc: schema.EnvDefaultFunc("MSSQL_PASSWORD", nil),
					},
				},
			},
		},
		"azure_login": {
			Type:         schema.TypeList,
			MaxItems:     1,
			Optional:     true,
			ExactlyOneOf: LoginMethods,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"tenant_id": {
						Type:        schema.TypeString,
						Required:    true,
						DefaultFunc: schema.EnvDefaultFunc("MSSQL_TENANT_ID", nil),
					},
					"client_id": {
						Type:        schema.TypeString,
						Required:    true,
						DefaultFunc: schema.EnvDefaultFunc("MSSQL_CLIENT_ID", nil),
					},
					"client_secret": {
						Type:        schema.TypeString,
						Required:    true,
						Sensitive:   true,
						DefaultFunc: schema.EnvDefaultFunc("MSSQL_CLIENT_SECRET", nil),
					},
				},
			},
		},
		"azuread_default_chain_auth": {
			Type:         schema.TypeList,
			MaxItems:     1,
			Optional:     true,
			ExactlyOneOf: LoginMethods,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"use_oidc": {
						Type:          schema.TypeBool,
						Optional:      true,
						Default:       false,
						ConflictsWith: []string{prefix + "azuread_default_chain_auth.0.credential_type"},
					},
					"credential_type": {
						Type:          schema.TypeString,
						Optional:      true,
						ConflictsWith: []string{prefix + "azuread_default_chain_auth.0.use_oidc"},
						ValidateFunc:  validation.StringInSlice(defaultChainCredentialTypes, false),
					},
				},
			},
		},
		"azuread_managed_identity_auth": {
			Type:         schema.TypeList,
			MaxItems:     1,
			Optional:     true,
			ExactlyOneOf: LoginMethods,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"user_id": {
						Type:     schema.TypeString,
						Optional: true,
					},
				},
			},
		},
	}
}

func serverFromId(id string) ([]map[string]interface{}, *url.URL, error) {
	u, err := url.Parse(id)
	if err != nil {
		return nil, nil, err
	}

	if u.Scheme != "sqlserver" && u.Scheme != "mssql" {
		return nil, nil, errors.New("invalid schema in ID")
	}

	host := u.Host
	port := DefaultPort

	if strings.ContainsRune(host, ':') {
		var err error
		if host, port, err = net.SplitHostPort(u.Host); err != nil {
			return nil, nil, err
		}
	}

	values := u.Query()

	if values.Has("azure") {
		return nil, nil, errors.New("azure in the import ID is replaced by auth=login or auth=azure_login")
	}

	if values.Has("auth") {
		server, err := serverFromAuth(values)
		if err != nil {
			return nil, nil, err
		}
		server["host"] = host
		server["port"] = port
		return []map[string]interface{}{server}, u, nil
	}
	for _, key := range []string{"credential_type", "use_oidc", "user_id"} {
		if values.Has(key) {
			return nil, nil, fmt.Errorf("%s in the import ID requires the auth parameter", key)
		}
	}

	// Without auth, the credentials in the import ID choose the block. Otherwise the environment
	// variables do, with azure_login first.
	login, loginInValues := getLogin(values)
	azureLogin, azureInValues := getAzureLogin(values)
	switch {
	case loginInValues && azureInValues:
		return nil, nil, errors.New("both login and azure login specified in the import ID, use auth=login or auth=azure_login")
	case loginInValues:
		azureLogin = nil
	case azureInValues, azureLogin != nil:
		login = nil
	}
	if login == nil && azureLogin == nil {
		return nil, nil, errors.New("neither login nor azure login specified: set MSSQL_USERNAME and MSSQL_PASSWORD, or MSSQL_TENANT_ID, MSSQL_CLIENT_ID and MSSQL_CLIENT_SECRET, or use the auth parameter in the import ID")
	}

	return []map[string]interface{}{{
		"host":        host,
		"port":        port,
		"login":       login,
		"azure_login": azureLogin,
	}}, u, nil
}

// serverFromAuth builds the authentication block of the server block from the auth
// parameter of an import ID. The import ID is the only input of an importer, so it
// must describe the same block as the configuration, or the next plan shows a diff.
func serverFromAuth(values url.Values) (map[string]interface{}, error) {
	auth := values.Get("auth")
	accepted, ok := importAuthParams[auth]
	if !ok {
		return nil, fmt.Errorf("invalid auth %q in the import ID, expected %s, %s, %s or %s", auth, importAuthLogin, importAuthAzureLogin, importAuthDefaultChain, importAuthManagedIdentity)
	}
	for _, params := range importAuthParams {
		for _, key := range params {
			if values.Has(key) && !slices.Contains(accepted, key) {
				return nil, fmt.Errorf("%s cannot be used with auth=%s in the import ID", key, auth)
			}
		}
	}

	switch auth {
	case importAuthLogin:
		login, _ := getLogin(values)
		if login == nil {
			return nil, errors.New("auth=login requires MSSQL_USERNAME and MSSQL_PASSWORD, or username and password in the import ID")
		}
		return map[string]interface{}{"login": login}, nil
	case importAuthAzureLogin:
		azureLogin, _ := getAzureLogin(values)
		if azureLogin == nil {
			return nil, errors.New("auth=azure_login requires MSSQL_TENANT_ID, MSSQL_CLIENT_ID and MSSQL_CLIENT_SECRET, or tenant_id, client_id and client_secret in the import ID")
		}
		return map[string]interface{}{"azure_login": azureLogin}, nil
	case importAuthDefaultChain:
		credentialType := values.Get("credential_type")
		if values.Has("credential_type") && !slices.Contains(defaultChainCredentialTypes, credentialType) {
			return nil, fmt.Errorf("invalid credential_type %q in the import ID, expected one of %s", credentialType, strings.Join(defaultChainCredentialTypes, ", "))
		}
		useOidc := false
		if values.Has("use_oidc") {
			var err error
			if useOidc, err = strconv.ParseBool(values.Get("use_oidc")); err != nil {
				return nil, fmt.Errorf("invalid use_oidc %q in the import ID", values.Get("use_oidc"))
			}
		}
		if useOidc && credentialType != "" {
			return nil, errors.New("use_oidc and credential_type cannot be used together in the import ID")
		}
		return map[string]interface{}{
			"azuread_default_chain_auth": []map[string]interface{}{{
				"use_oidc":        useOidc,
				"credential_type": credentialType,
			}},
		}, nil
	}

	// importAuthManagedIdentity
	return map[string]interface{}{
		"azuread_managed_identity_auth": []map[string]interface{}{{
			"user_id": values.Get("user_id"),
		}},
	}, nil
}

func getLogin(values url.Values) ([]map[string]interface{}, bool) {
	var inValues bool

	username := values.Get("username")
	if username == "" {
		username = os.Getenv("MSSQL_USERNAME")
	} else {
		inValues = true
	}

	password := values.Get("password")
	if password == "" {
		password = os.Getenv("MSSQL_PASSWORD")
	} else {
		inValues = true
	}

	if username == "" || password == "" {
		return nil, false
	}

	return []map[string]interface{}{{
		"username": username,
		"password": password,
	}}, inValues
}

func getAzureLogin(values url.Values) ([]map[string]interface{}, bool) {
	var inValues bool

	tenantId := values.Get("tenant_id")
	if tenantId == "" {
		tenantId = os.Getenv("MSSQL_TENANT_ID")
	} else {
		inValues = true
	}

	clientId := values.Get("client_id")
	if clientId == "" {
		clientId = os.Getenv("MSSQL_CLIENT_ID")
	} else {
		inValues = true
	}

	clientSecret := values.Get("client_secret")
	if clientSecret == "" {
		clientSecret = os.Getenv("MSSQL_CLIENT_SECRET")
	} else {
		inValues = true
	}

	if tenantId == "" || clientId == "" || clientSecret == "" {
		return nil, false
	}

	return []map[string]interface{}{{
		"tenant_id":     tenantId,
		"client_id":     clientId,
		"client_secret": clientSecret,
	}}, inValues
}
