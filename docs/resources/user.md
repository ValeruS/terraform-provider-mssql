# mssql_user

The `mssql_user` resource creates and manages a user on a SQL Server database.

## Example Usage

### Basic usage

```hcl
resource "mssql_user" "example" {
  server {
    host = "example-sql-server.database.windows.net"
    azure_login {
      tenant_id     = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      client_id     = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      client_secret = "terriblySecretSecret"
    }
  }

  username = "user@example.com"
  roles    = ["db_owner"]
}
```

### Using managed identities

```hcl
resource "azurerm_resource_group" "example" {
  name     = "example-resources"
  location = "West Europe"
}

resource "azurerm_user_assigned_identity" "example" {
  resource_group_name = azurerm_resource_group.example.name
  location            = azurerm_resource_group.example.location

  name = "my-sql-identity"
}

resource "mssql_user" "example" {
  server {
    host = "example-sql-server.database.windows.net"
    azure_login {
    }
  }

  database  = "my-database"
  username  = azurerm_user_assigned_identity.example.name
  object_id = azurerm_user_assigned_identity.example.client_id
  roles     = ["db_datareader"]
}

resource "mssql_user" "example_group" {
  server {
    host = "example-sql-server.database.windows.net"
    azure_login {
    }
  }

  database  = "my-database"
  username  = "Microsoft Entra Group Name"
  object_id = "Microsoft Entra Group Object ID"
  type      = "X"
  roles     = ["db_datareader"]
}
```

### Contained database user with a write-only password

With Terraform 1.11 or later, `password_wo` keeps the password out of the plan and state. Increment
`password_wo_version` to apply a new password.

```hcl
resource "random_password" "password" {
  length = 24
}

resource "mssql_user" "example" {
  server {
    host = "example-sql-server.database.windows.net"
    azure_login {}
  }

  database            = "my-database"
  username            = "app_user"
  password_wo         = random_password.password.result
  password_wo_version = 1
  roles               = ["db_datareader"]
}
```

> Note that in order to create an external user referencing an Azure AD entity (user, application), the Azure SQL Server needs to be a member of an Azure AD group assigned the Azure AD role `Directory Readers`. If it is not possible to give the Azure SQL Server this role (through the group), you can use the `object_id` of the Azure AD entity instead.

## Argument Reference

The following arguments are supported:

* `server` - (Required) Server and login details for the SQL Server. The attributes supported in the `server` block are detailed below.
* `database` - (Optional) The user will be created in this database. Defaults to `master`. Changing this forces a new resource to be created.
* `username` - (Required) The name of the database user. Changing this forces a new resource to be created.
* `password` - (Optional) The password of the database user. The value is stored in the Terraform state. Conflicts with the `login_name`, `object_id` and `password_wo` arguments. Changing this resource property modifies the existing resource.
* `password_wo` - (Optional) The password of the database user, as a [write-only argument](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments): it is never stored in the plan or state, and can take an ephemeral value. Requires Terraform 1.11 or later. Conflicts with the `password`, `login_name` and `object_id` arguments. Must be used together with `password_wo_version`.
* `password_wo_version` - (Optional) Version of the `password_wo` value. Terraform cannot detect a change to `password_wo`, so change this value (for example, increment it) to apply a new password. Required with `password_wo`.
* `login_name` - (Optional) The login name of the database user. This must refer to an existing SQL Server login name. Conflicts with the `password`, `password_wo` and `object_id` arguments. Changing this forces a new resource to be created.
* `object_id` - (Optional) The Microsoft Entra ID of the principal the user is mapped to, used as the SID of the user: the Object ID of a user or group, or the Client ID of a service principal or managed identity. Must be a valid UUID. This can be used instead of looking up the Microsoft Entra identity by username, and `username` can then be any name. Changing this forces a new resource to be created.
* `type` - (Optional) Specifies the type of a Microsoft Entra principal. `E` indicates the principal is a user or a service principal (an application or a managed identity). `X` indicates the principal is a group. Requires `object_id`. Conflicts with the `login_name`, `password` and `password_wo` arguments. Changing this forces a new resource to be created.
* `default_schema` - (Optional) Specifies the first schema that will be searched by the server when it resolves the names of objects for this database user. Defaults to `dbo`.
* `default_language` - (Optional) Specifies the default language for the user. If no default language is specified, the default language for the user will be the default language of the database. This argument does not apply to Azure SQL Database or if the user is not a contained database user.
* `roles` - (Optional, **Deprecated**) Set of database roles the user has. Use `mssql_database_role_member` instead. When set, the user is added to these roles and removed from any other role. Set `roles = []` to remove the user from all roles. When not set, the role membership of the user is not managed. Do not use `roles` for a user whose role membership is managed with `mssql_database_role_member`.

-> If only `username` is specified, an external user is created. The username must be in a format appropriate to the external user created, and will vary between SQL Server types. If `password` or `password_wo` is specified, a user that authenticates at the database is created, and if `login_name` is specified, a user that authenticates at the server is created.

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

* `principal_id` - The principal ID of this database user.
* `sid` - The security identifier (SID) of this database user in string format.
* `authentication_type` - One of `DATABASE`, `INSTANCE`, or `EXTERNAL`.

## Import

Before importing `mssql_user`, you must configure the authentication to your SQL Server:

1. Using `login`, add `auth=login` to the import ID, and set the `MSSQL_USERNAME` and `MSSQL_PASSWORD` environment variables.
2. Using `azure_login`, add `auth=azure_login` to the import ID, and set the `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` environment variables.
3. Using `azuread_default_chain_auth`, add `auth=default_chain` to the import ID, together with `credential_type=<value>` or `use_oidc=true` when the configuration sets them. The `MSSQL_*` environment variables are not used.
4. Using `azuread_managed_identity_auth`, add `auth=managed_identity` to the import ID, together with `user_id=<id>` for a user-assigned identity. The `MSSQL_*` environment variables are not used.

Without `auth`, the environment variables choose the block: `azure_login` when `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` are set, otherwise `login`.

The authentication in the import ID must match the `server` block of the configuration, otherwise the next plan shows a change to the `server` block.

After that you can import the database user using the server URL, database name and user name, e.g.

```shell
terraform import mssql_user.example 'mssql://example-sql-server.database.windows.net/example-db/user/username'
```

Using `azuread_default_chain_auth` with `credential_type = "az_cli"`:

```shell
terraform import mssql_user.example 'mssql://example-sql-server.database.windows.net/example-db/user/username?auth=default_chain&credential_type=az_cli'
```

When the user was created with `object_id`, add it to the import ID after the user name. Without it the next plan replaces the user:

```shell
terraform import mssql_user.example 'mssql://example-sql-server.database.windows.net/example-db/user/username/00000000-0000-0000-0000-000000000000?auth=azure_login'
```
