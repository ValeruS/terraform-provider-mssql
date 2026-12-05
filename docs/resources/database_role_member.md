# mssql_database_role_member

The `mssql_database_role_member` resource manages the membership of database users and roles in a database role. It adds the listed members to the role, updates them when the list changes, and removes them on destroy. Members of the role that are not listed in `members` are left untouched.

## Example Usage

### Basic usage

```hcl
resource "mssql_database_role" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  database  = "my-database"
  role_name = "my_custom_role"
}

resource "mssql_user" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  database   = "my-database"
  username   = "app_user"
  login_name = "app_login"
}

resource "mssql_database_role_member" "example" {
  server {
    host = "localhost"
    login {
      username = "sa"
      password = "MySuperSecr3t!"
    }
  }

  database  = "my-database"
  role_name = mssql_database_role.example.role_name
  members   = [mssql_user.example.username]
}
```

### Fixed database role

```hcl
resource "mssql_database_role_member" "readers" {
  server {
    host = "example-sql-server.database.windows.net"
    azure_login {}
  }

  database  = "my-database"
  role_name = "db_datareader"
  members   = ["app_user", "report_user"]
}
```

~> **Note:** Do not manage the role membership of a user with both the `roles` argument of `mssql_user` and `mssql_database_role_member`. Leave `roles` unset on `mssql_user` for the users that `mssql_database_role_member` manages, otherwise the two resources undo each other's changes on every apply.

## Argument Reference

The following arguments are supported:

* `server` - (Required) Server and login details for the SQL Server. The attributes supported in the `server` block are detailed below.
* `database` - (Optional) The database that holds the role. Defaults to `master`. Changing this forces a new resource to be created.
* `role_name` - (Required) The name of the database role. Changing this forces a new resource to be created.
* `members` - (Required) Set of database user or role names to add to the role. The resource adds or removes members to match this set.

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

* `id` - The ID of the resource.

## Import

Before importing `mssql_database_role_member`, you must configure the authentication to your SQL Server:

1. Using `login`, add `auth=login` to the import ID, and set the `MSSQL_USERNAME` and `MSSQL_PASSWORD` environment variables.
2. Using `azure_login`, add `auth=azure_login` to the import ID, and set the `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` environment variables.
3. Using `azuread_default_chain_auth`, add `auth=default_chain` to the import ID, together with `credential_type=<value>` or `use_oidc=true` when the configuration sets them. The `MSSQL_*` environment variables are not used.
4. Using `azuread_managed_identity_auth`, add `auth=managed_identity` to the import ID, together with `user_id=<id>` for a user-assigned identity. The `MSSQL_*` environment variables are not used.

Without `auth`, the environment variables choose the block: `azure_login` when `MSSQL_TENANT_ID`, `MSSQL_CLIENT_ID` and `MSSQL_CLIENT_SECRET` are set, otherwise `login`.

The authentication in the import ID must match the `server` block of the configuration, otherwise the next plan shows a change to the `server` block.

After that you can import the role members using the server URL, database name and role name. Every member of the role is imported, e.g.

```shell
terraform import mssql_database_role_member.example 'mssql://localhost:1433/my-database/role_member/role_name'
```

Using `login`:

```shell
terraform import mssql_database_role_member.example 'mssql://localhost:1433/my-database/role_member/role_name?auth=login'
```
