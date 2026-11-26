# mssql_server_role_member

The `mssql_server_role_member` resource manages the membership of logins in a server-level role. It can add members to a role, update the list of members, and remove members on destroy.

## Example Usage

### Basic usage

```hcl
resource "mssql_server_role" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  role_name = "my_custom_role"
}

resource "mssql_login" "member" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  login_name = "member_login"
  password   = "P@ssW0rd"
}

resource "mssql_server_role_member" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  role_name = mssql_server_role.example.role_name
  members   = [mssql_login.member.login_name]
}
```

### Fixed server role

```hcl
resource "mssql_server_role_member" "sysadmin" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  role_name = "sysadmin"
  members   = ["my_login"]
}
```

## Argument Reference

The following arguments are supported:

* `server` - (Required) Server and login details for the SQL Server. The attributes supported in the `server` block are detailed below.
* `role_name` - (Required) The name of the server role. Changing this forces a new resource to be created.
* `members` - (Required) Set of login names that are members of the role. The resource will add or remove members to match this set.

The `server` block supports the following arguments:

* `host` - (Required) The host of the SQL Server. Changing this forces a new resource to be created.
* `port` - (Optional) The port of the SQL Server. Defaults to `1433`. Changing this forces a new resource to be created.
* `login` - (Optional) SQL Server login for managing the database resources. The attributes supported in the `login` block are detailed below.
* `azure_login` - (Optional) Azure AD login for managing the database resources. The attributes supported in the `azure_login` block are detailed below.
* `azuread_default_chain_auth` - (Optional) Use a chain of strategies for authenticating when managing the database resources. This auth strategy is very similar to how the Azure CLI authenticates. For more information, see [DefaultAzureCredential](https://github.com/Azure/azure-sdk-for-go/wiki/Set-up-Your-Environment-for-Authentication#configure-defaultazurecredential). The attributes supported in the `azuread_default_chain_auth` block are detailed below.
* `azuread_managed_identity_auth` - (Optional) Use a managed identity for authenticating when managing the database resources. This is mainly useful for specifying a user-assigned managed identity. The attributes supported in the `azuread_managed_identity_auth` block are detailed below.

The `login` block supports the following arguments:

* `username` - (Required) The username of the SQL Server login. Can also be sourced from the `MSSQL_USERNAME` environment variable.
* `password` - (Required) The password of the SQL Server login. Can also be sourced from the `MSSQL_PASSWORD` environment variable.

The `azure_login` block supports the following arguments:

* `tenant_id` - (Required) The tenant ID of the principal used to log in to the SQL Server. Can also be sourced from the `MSSQL_TENANT_ID` environment variable.
* `client_id` - (Required) The client ID of the principal used to log in to the SQL Server. Can also be sourced from the `MSSQL_CLIENT_ID` environment variable.
* `client_secret` - (Required) The client secret of the principal used to log in to the SQL Server. Can also be sourced from the `MSSQL_CLIENT_SECRET` environment variable.

The `azuread_default_chain_auth` block supports the following arguments:

* `use_oidc` - (Optional) Use a federated/OIDC credential (workload identity federation) instead of the default credential chain. Defaults to `false`. Conflicts with `credential_type`. See [OIDC environment variables](https://registry.terraform.io/providers/ValeruS/mssql/latest/docs#oidc-environment-variables) for the required environment variables.
* `credential_type` - (Optional) Use a single credential instead of the default credential chain. Conflicts with `use_oidc`. Valid values are `az_cli`, `azure_developer_cli`, `azure_pipelines`, `environment` and `workload_identity`. When omitted, the default credential chain is used. See [Credential types](https://registry.terraform.io/providers/ValeruS/mssql/latest/docs#credential-types) for details.

The `azuread_managed_identity_auth` block supports the following arguments:

* `user_id` - (Optional) ID of a user-assigned managed identity to assume. Omitting this property instructs the provider to assume a system-assigned managed identity.

-> Only one of `login`, `azure_login`, `azuread_default_chain_auth` and `azuread_managed_identity_auth` can be specified.

## Attribute Reference

The following attributes are exported:

* `id` - The ID of the resource
